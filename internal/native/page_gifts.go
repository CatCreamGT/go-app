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

// giftSorts: pilihan urutan, indeksnya disimpan di giftState.sort.
var giftSorts = []string{"Termurah", "Termahal", "Nama A–Z", "Nama Z–A"}

var giftState = struct {
	list    *ui.Signal[*[]gifts.Entry] // pointer: Signal butuh tipe comparable
	search  *ui.Signal[string]
	filter  *ui.Signal[int]
	sort    *ui.Signal[int]
	sorting *ui.Signal[bool] // dropdown urutan terbuka
	limit   *ui.Signal[int]
	failed  *ui.Signal[bool]
	loading bool
}{
	list:    ui.NewSignal((*[]gifts.Entry)(nil)),
	search:  ui.NewSignal(""),
	filter:  ui.NewSignal(0),
	sort:    ui.NewSignal(0),
	sorting: ui.NewSignal(false),
	limit:   ui.NewSignal(giftPageSize),
	failed:  ui.NewSignal(false),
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
func filterGifts(all []gifts.Entry, query string, filter, sort int) []gifts.Entry {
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
		name := cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
		switch sort {
		case 1:
			return cmp.Or(cmp.Compare(b.Coins, a.Coins), name)
		case 2:
			return name
		case 3:
			return -name
		}
		return cmp.Or(cmp.Compare(a.Coins, b.Coins), name)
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
	ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Padding(24, 28), s.Gap(16), s.Align(s.Stretch)).Children(func() {
		ui.Dynamic(func() {
			d.state.Get() // ikut ganti bahasa
			kit.PageHead(d.translate("Hadiah"), d.translate("Cari dan lihat hadiah TikTok."))
		})
		ui.Row().Style(s.Gap(10), s.Align(s.Center), s.Shrink(0)).Children(func() {
			ui.TextInput(giftState.search).Placeholder(d.translate("Cari hadiah atau harga")).Style(s.Grow(1), s.Height(38))
			d.sortMenu()
			ui.Dynamic(func() {
				if list := giftState.list.Get(); list != nil {
					shown := filterGifts(*list, giftState.search.Get(), giftState.filter.Get(), 0)
					ui.Text(strconv.Itoa(len(shown))+" "+d.translate("hadiah")).Style(s.FontSize(12), kit.Muted())
				}
			})
		})
		ui.Row().Style(s.Gap(8), s.Wrap(true), s.Shrink(0)).Children(func() {
			for i := range coinRanges {
				d.coinChip(i)
			}
		})
		// hanya kotak ini yang di-scroll, header tetap di tempat
		box := ui.ScrollView().Style(kit.Card, s.Grow(1), s.MinHeight(0), s.Padding(10), s.Gap(10), s.Align(s.Stretch))
		size := box.Size()
		box.Children(func() {
			ui.Dynamic(func() { d.giftGrid(size.Get().Width) })
		})
	})
}

// sortMenu: dropdown urutan daftar hadiah.
func (d *dashboard) sortMenu() {
	ui.Dynamic(func() {
		d.state.Get() // ikut ganti bahasa
		current := giftState.sort.Get()
		button := d.iconed(ui.Button(""), "sliders", d.translate(giftSorts[current])).Style(s.Height(38)).OnClick(func() {
			giftState.sorting.Set(!giftState.sorting.Peek())
		})
		ui.Popover(button, giftState.sorting, func(panel ui.Element) {
			panel.Style(s.Gap(2), s.Padding(6), s.MinWidth(150), s.Align(s.Stretch))
			for i, name := range giftSorts {
				mark := ""
				if i == current {
					mark = "check"
				}
				d.iconed(ui.Button(""), mark, d.translate(name)).Style(kit.Ghost, s.Justify(s.Start)).OnClick(func() {
					giftState.sort.Set(i)
					giftState.limit.Set(giftPageSize)
					giftState.sorting.Set(false)
				})
			}
		})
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
		ui.Text(d.translate(r.label)).Style(s.FontSize(12), s.FontWeight(s.Bold))
	})
}

func (d *dashboard) giftGrid(width float32) {
	list := giftState.list.Get()
	if giftState.failed.Get() {
		ui.Text(d.translate("Daftar hadiah gagal dimuat.")).Style(kit.Muted())
		d.iconed(ui.Button(""), "sync", d.translate("Coba lagi")).OnClick(func() {
			giftState.failed.Set(false)
			d.loadGifts()
		})
		return
	}
	if list == nil {
		ui.Text(d.translate("Memuat hadiah...")).Style(kit.Muted())
		return
	}
	shown := filterGifts(*list, giftState.search.Get(), giftState.filter.Get(), giftState.sort.Get())
	limit := min(giftState.limit.Get(), len(shown))
	// kartu melebar mengisi baris supaya tidak ada ruang kosong di kanan
	inner := width - 22 // padding dan garis kotak
	cols := max(1, int((inner+10)/(giftCardWidth+10)))
	card := float32(giftCardWidth)
	if inner > 0 {
		card = float32(int((inner - float32(10*(cols-1))) / float32(cols)))
	}
	ui.Row().Style(s.Gap(10), s.Wrap(true), s.Shrink(0)).Children(func() {
		for _, g := range shown[:limit] {
			d.giftCard(g, card)
		}
	})
	if limit < len(shown) {
		d.iconed(ui.Button(""), "chev", d.translate("Muat lebih banyak")).OnClick(func() {
			giftState.limit.Set(giftState.limit.Peek() + giftPageSize)
		})
	}
}

func (d *dashboard) giftCard(g gifts.Entry, width float32) {
	ui.Column().Style(s.Width(width), s.Height(giftCardHigh), s.Shrink(0), s.Gap(6), s.Radius(10),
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
