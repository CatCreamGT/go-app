// Location: internal/native/view_gift_dialog.go
package native

import (
	"strconv"
	"strings"

	"rolive/internal/gifts"
	"rolive/internal/native/icons"
	"rolive/internal/native/kit"
	"rolive/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// dialogRanges: filter harga di popup pilih hadiah. max 0 = tanpa batas.
var dialogRanges = []struct {
	label    string
	min, max int
}{
	{"Semua", 0, 0}, {"1", 1, 1}, {"2–9", 2, 9}, {"10–29", 10, 29},
	{"30–99", 30, 99}, {"100–499", 100, 499}, {"500+", 500, 0},
}

// giftPopup: satu popup untuk seluruh app, dibuka lewat openGiftDialog.
var giftPopup = struct {
	open     *ui.Signal[bool]
	query    *ui.Signal[string]
	span     *ui.Signal[int]
	limit    *ui.Signal[int]
	selected string
	pick     func(gifts.Entry)
}{open: ui.NewSignal(false), query: ui.NewSignal(""), span: ui.NewSignal(0), limit: ui.NewSignal(giftPageSize)}

// openGiftDialog membuka popup daftar hadiah. selected disorot, dan pick
// dipanggil dengan hadiah yang diklik. Bisa dipakai dari halaman mana pun.
func (d *dashboard) openGiftDialog(selected string, pick func(gifts.Entry)) {
	if giftState.list.Peek() == nil && !giftState.failed.Peek() {
		d.loadGifts()
	}
	giftPopup.selected, giftPopup.pick = selected, pick
	giftPopup.query.Set("")
	giftPopup.span.Set(0)
	giftPopup.limit.Set(giftPageSize)
	giftPopup.open.Set(true)
}

// giftDialog dipasang sekali di akar tampilan.
func (d *dashboard) giftDialog() {
	ui.Dialog(giftPopup.open, func(panel ui.Element) {
		panel.Style(s.Width(660), s.MaxWidth(s.Fill), s.Padding(20), s.Gap(12), s.Radius(14), s.Align(s.Stretch),
			kit.Paint(func(p kit.Palette) s.Attr {
				return s.Of(s.Background(p.Card), s.BorderColor(p.Line), s.TextColor(p.Text))
			}))
		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Shrink(0)).Children(func() {
			ui.Text(d.translate("Pilih hadiah")).Style(kit.Title, s.Grow(1))
			d.glyphButton("close", 16).Label(locales.Close()).OnClick(func() { giftPopup.open.Set(false) }).Style(kit.Ghost, s.Padding(4, 10))
		})
		field(giftPopup.query, d.translate("Cari nama atau koin..."))
		ui.Row().Style(s.Gap(8), s.Wrap(true), s.Shrink(0)).Children(func() {
			for i, r := range dialogRanges {
				b := ui.ButtonBase().Label(r.label).OnClick(func() {
					giftPopup.span.Set(i)
					giftPopup.limit.Set(giftPageSize)
				})
				b.Style(s.Height(30), s.Padding(0, 12), s.Gap(6), s.Radius(99), s.BorderWidth(1), s.Align(s.Center),
					kit.Paint(func(p kit.Palette) s.Attr {
						if giftPopup.span.Get() == i {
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
		})
		box := ui.ScrollView().Style(s.Height(320), s.Shrink(1), s.MinHeight(0), s.Padding(8), s.Gap(8), s.Radius(10),
			s.BorderWidth(1), s.Align(s.Stretch), kit.Paint(func(p kit.Palette) s.Attr { return s.BorderColor(p.Line) }))
		size := box.Size()
		box.Children(func() {
			ui.Dynamic(func() { d.giftDialogGrid(size.Get().Width) })
		})
	})
}

func (d *dashboard) giftDialogGrid(width float32) {
	r := dialogRanges[giftPopup.span.Get()]
	var found []gifts.Entry
	for _, g := range giftMatches(giftPopup.query.Get()) {
		if g.Coins >= r.min && (r.max == 0 || g.Coins <= r.max) {
			found = append(found, g)
		}
	}
	if len(found) == 0 {
		d.empty("Hadiah tidak ditemukan")
		return
	}
	const gap, ideal = 6, 96
	inner := max(width-18, ideal)
	cols := int((inner + gap) / (ideal + gap))
	card := float32(int((inner - float32(gap*(cols-1))) / float32(cols)))
	limit := min(giftPopup.limit.Get(), len(found))
	ui.Row().Style(s.Gap(gap), s.Wrap(true), s.Shrink(0)).Children(func() {
		for _, g := range found[:limit] {
			chosen := strings.EqualFold(g.Name, giftPopup.selected)
			b := ui.ButtonBase().Label(g.Name).OnClick(func() {
				giftPopup.open.Set(false)
				if giftPopup.pick != nil {
					giftPopup.pick(g)
				}
			})
			b.Style(s.Width(card), s.Height(94), s.Shrink(0), s.Radius(10),
				s.BorderWidth(1), s.Align(s.Center), s.Justify(s.Center),
				kit.Paint(func(p kit.Palette) s.Attr {
					if chosen {
						return s.Of(s.Background(p.AccentBG), s.BorderColor(p.Accent))
					}
					return s.Of(s.BorderColor(p.Card), s.Hover(s.Background(p.AccentBG)))
				}))
			b.Children(func() {
				ui.Column().Style(s.Gap(3), s.Align(s.Center)).Children(func() {
					giftImage(g, 40)
					ui.Text(shortGift(g.Name)).Style(s.FontSize(11), s.FontWeight(s.Bold))
					d.coinPrice(g.Coins)
				})
			})
		}
	})
	if limit < len(found) {
		d.iconed(ui.Button(""), "chev", d.translate("Muat lebih banyak")).OnClick(func() {
			giftPopup.limit.Set(giftPopup.limit.Peek() + giftPageSize)
		})
	}
}

// shortGift menjaga nama tetap satu baris di kartu kecil.
func shortGift(name string) string {
	r := []rune(name)
	if len(r) <= 13 {
		return name
	}
	return string(r[:12]) + "…"
}

func (d *dashboard) coinPrice(coins int) {
	ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
		d.icons.Sized("coin", 13, icons.White)
		ui.Text(strconv.Itoa(coins)).Style(s.FontSize(12), s.FontWeight(s.Bold))
	})
}

// giftCardPicked: kartu hadiah terpilih; diklik untuk membuka popup lagi.
func (d *dashboard) giftCardPicked(name string, pick func(gifts.Entry)) {
	current := gifts.Entry{Name: name}
	for _, g := range giftMatches("") {
		if strings.EqualFold(g.Name, name) {
			current = g
			break
		}
	}
	b := ui.ButtonBase().Label(d.translate("Pilih hadiah")).OnClick(func() { d.openGiftDialog(name, pick) })
	b.Style(s.Padding(12), s.Gap(12), s.Radius(10), s.BorderWidth(1), s.Align(s.Center), s.Shrink(0),
		kit.Paint(func(p kit.Palette) s.Attr { return s.Of(s.Background(p.AccentBG), s.BorderColor(p.Accent)) }))
	b.Children(func() {
		if name == "" {
			d.icons.Sized("gift", 22, icons.Accent)
			ui.Text(d.translate("Pilih hadiah")).Style(s.Grow(1), s.FontSize(14), s.FontWeight(s.Bold))
			return
		}
		giftImage(current, 48)
		ui.Column().Style(s.Grow(1), s.Width(0), s.Gap(4)).Children(func() {
			ui.Text(current.Name).Style(s.FontSize(15), s.FontWeight(s.Bold))
			if current.Coins > 0 {
				d.coinPrice(current.Coins)
			}
		})
		ui.Text(d.translate("Ubah")).Style(s.FontSize(13), s.FontWeight(s.Bold))
		d.icons.Sized("edit", 16, icons.Accent)
	})
}
