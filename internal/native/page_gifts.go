// Location: internal/native/page_gifts.go
package native

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"rolive/internal/gifts"
	"rolive/internal/native/giftart"
	"rolive/internal/native/icons"
	"rolive/internal/native/kit"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	giftPageSize  = 60
	giftCardWidth = 140
	giftCardHigh  = 156
	giftArtSize   = 72
	giftNameMax   = 18
)

// coinRanges: filter harga. max 0 berarti tanpa batas atas.
var coinRanges = []struct {
	label    string
	min, max int
}{
	{"Semua", 0, 0}, {"1", 1, 1}, {"2–99", 2, 99}, {"100–999", 100, 999},
	{"1K–9.9K", 1000, 9999}, {"10K+", 10000, 0},
}

var giftState = struct {
	list    *ui.Signal[*[]gifts.Entry] // pointer: Signal butuh tipe comparable
	search  *ui.Signal[string]
	filter  *ui.Signal[int]
	desc    *ui.Signal[bool]
	limit   *ui.Signal[int]
	failed  *ui.Signal[bool]
	loading bool
}{
	list:   ui.NewSignal((*[]gifts.Entry)(nil)),
	search: ui.NewSignal(""),
	filter: ui.NewSignal(0),
	desc:   ui.NewSignal(false),
	limit:  ui.NewSignal(giftPageSize),
	failed: ui.NewSignal(false),
}

func (d *dashboard) loadGifts() {
	if giftState.loading {
		return
	}
	giftState.loading = true
	var list []gifts.Entry
	d.async(func() (err error) {
		list, err = gifts.List()
		return err
	}, func(err error) {
		giftState.loading = false
		giftState.failed.Set(err != nil)
		if err == nil {
			list = uniqueGifts(list)
			giftState.list.Set(&list)
		}
	})
}

// filterGifts menyaring berdasarkan nama atau harga, lalu mengurutkan coin.
func filterGifts(all []gifts.Entry, query string, filter int, desc bool) []gifts.Entry {
	query = strings.ToLower(strings.TrimSpace(query))
	r := coinRanges[filter]
	out := make([]gifts.Entry, 0, len(all))
	for _, g := range all {
		if g.Coins < r.min || (r.max > 0 && g.Coins > r.max) {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(g.Name), query) && strconv.Itoa(g.Coins) != query {
			continue
		}
		out = append(out, g)
	}
	slices.SortStableFunc(out, func(a, b gifts.Entry) int {
		order := cmp.Compare(a.Coins, b.Coins)
		if desc {
			order = -order
		}
		return cmp.Or(order, cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)))
	})
	return out
}

// uniqueGifts membuang gift kembar (nama dan harga sama, beda ID).
func uniqueGifts(all []gifts.Entry) []gifts.Entry {
	seen := map[string]bool{}
	out := make([]gifts.Entry, 0, len(all))
	for _, g := range all {
		key := strings.ToLower(strings.TrimSpace(g.Name)) + "|" + strconv.Itoa(g.Coins)
		if !seen[key] {
			seen[key] = true
			out = append(out, g)
		}
	}
	return out
}

// shortName menjaga nama tetap satu baris supaya tinggi kartu seragam.
func shortName(name string) string {
	r := []rune(name)
	if len(r) <= giftNameMax {
		return name
	}
	return string(r[:giftNameMax-1]) + "…"
}

func (d *dashboard) giftsPage() {
	if giftState.list.Peek() == nil && !giftState.failed.Peek() {
		d.loadGifts()
	}
	ui.ScrollView().Style(s.Grow(1), s.Padding(24, 28, 40), s.Gap(16), s.Align(s.Stretch)).Children(func() {
		ui.Dynamic(func() {
			d.state.Get() // ikut ganti bahasa
			kit.PageHead(d.translate("Hadiah"), d.translate("Cari dan lihat hadiah TikTok."))
		})
		ui.Row().Style(s.Gap(10), s.Align(s.Center), s.Shrink(0)).Children(func() {
			ui.TextInput(giftState.search).Placeholder(d.translate("Cari hadiah atau harga")).Style(s.Grow(1), s.Height(38))
			ui.Dynamic(func() {
				label := "Termurah"
				if giftState.desc.Get() {
					label = "Termahal"
				}
				ui.Button("⇅ " + d.translate(label)).OnClick(func() { giftState.desc.Set(!giftState.desc.Peek()) }).Style(s.Height(38))
			})
			ui.Dynamic(func() {
				if list := giftState.list.Get(); list != nil {
					shown := filterGifts(*list, giftState.search.Get(), giftState.filter.Get(), false)
					ui.Text(strconv.Itoa(len(shown))+" "+d.translate("hadiah")).Style(s.FontSize(12), kit.Muted())
				}
			})
		})
		ui.Row().Style(s.Gap(8), s.Wrap(true), s.Shrink(0)).Children(func() {
			for i := range coinRanges {
				d.coinChip(i)
			}
		})
		ui.Dynamic(d.giftGrid)
	})
}

// coinChip adalah tombol filter harga berbentuk pil.
func (d *dashboard) coinChip(i int) {
	r := coinRanges[i]
	b := ui.Button("").Label(r.label).OnClick(func() {
		giftState.filter.Set(i)
		giftState.limit.Set(giftPageSize)
	})
	b.Style(kit.Ghost, s.Height(30), s.Padding(0, 12), s.Gap(6), s.Radius(99), s.BorderWidth(1), s.Align(s.Center),
		kit.Paint(func(p kit.Palette) s.Attr {
			if giftState.filter.Get() == i {
				return s.Of(s.Background(p.AccentBG), s.BorderColor(p.Accent))
			}
			return s.BorderColor(p.Line)
		}))
	b.Children(func() {
		if r.min > 0 {
			d.icons.Sized("coin", 14, icons.White)
		}
		ui.Text(r.label).Style(s.FontSize(12), s.FontWeight(s.Bold))
	})
}

func (d *dashboard) giftGrid() {
	list := giftState.list.Get()
	if giftState.failed.Get() {
		ui.Text(d.translate("Daftar hadiah gagal dimuat.")).Style(kit.Muted())
		ui.Button(d.translate("Coba lagi")).OnClick(func() {
			giftState.failed.Set(false)
			d.loadGifts()
		})
		return
	}
	if list == nil {
		ui.Text(d.translate("Memuat hadiah...")).Style(kit.Muted())
		return
	}
	shown := filterGifts(*list, giftState.search.Get(), giftState.filter.Get(), giftState.desc.Get())
	limit := min(giftState.limit.Get(), len(shown))
	ui.Row().Style(kit.Card, s.Padding(10), s.Gap(10), s.Wrap(true), s.Shrink(0)).Children(func() {
		for _, g := range shown[:limit] {
			d.giftCard(g)
		}
	})
	if limit < len(shown) {
		ui.Button(d.translate("Muat lebih banyak")).OnClick(func() {
			giftState.limit.Set(giftState.limit.Peek() + giftPageSize)
		})
	}
}

func (d *dashboard) giftCard(g gifts.Entry) {
	ui.Column().Style(s.Width(giftCardWidth), s.Height(giftCardHigh), s.Shrink(0), s.Gap(6), s.Radius(10),
		s.Align(s.Center), s.Justify(s.Center),
		kit.Paint(func(p kit.Palette) s.Attr { return s.Of(s.Background(p.BG), s.Hover(s.Background(p.AccentBG))) })).Children(func() {
		giftart.Remote(g.Name, g.Icon, giftArtSize)
		ui.Text(shortName(g.Name)).Style(s.FontSize(12), s.FontWeight(s.Bold))
		ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
			d.icons.Sized("coin", 13, icons.White)
			ui.Text(strconv.Itoa(g.Coins)).Style(s.FontSize(11), kit.Muted())
		})
	})
}
