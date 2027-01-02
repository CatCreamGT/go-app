// Location: internal/native/view_event_form.go
package native

import (
	"strconv"
	"strings"

	"rolive/internal/gifts"
	"rolive/internal/native/giftart"
	"rolive/internal/native/icons"
	"rolive/internal/native/kit"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// dropButton: tombol dropdown bergaya kolom isian.
func dropButton(name string, open *ui.Signal[bool], body func()) ui.Element {
	b := ui.ButtonBase().Label(name).OnClick(func() { open.Set(!open.Peek()) })
	b.Style(s.Height(44), s.Padding(0, 12), s.Gap(10), s.Radius(10), s.BorderWidth(1), s.Align(s.Center), s.Shrink(0),
		kit.Paint(func(p kit.Palette) s.Attr { return s.Of(s.Background(p.BG), s.BorderColor(p.Line)) }))
	b.Children(body)
	return b
}

func popupStyle(panel ui.Element, width float32) {
	panel.Style(s.Width(width), s.Gap(4), s.Padding(6), s.Align(s.Stretch))
}

// giftMatches: gift yang cocok dengan nama atau harga, termurah dulu. Sumbernya
// sama dengan halaman Hadiah; daftar bawaan dipakai selama belum termuat.
func giftMatches(query string) []gifts.Entry {
	var all []gifts.Entry
	if list := giftState.list.Get(); list != nil {
		all = *list
	} else {
		for _, g := range gifts.Known {
			all = append(all, gifts.Entry{Name: g.Name, Coins: g.Coins})
		}
	}
	return filterGifts(all, query, 0, 0)
}

func giftImage(g gifts.Entry, size float32) {
	if g.Icon == "" {
		giftart.Show(g.Name, size)
		return
	}
	giftart.Remote(g.Name, g.Icon, size)
}

// giftFace: gambar, nama tebal, dan harga satu gift.
func (d *dashboard) giftFace(g gifts.Entry) {
	giftImage(g, 28)
	ui.Text(g.Name).Style(s.Grow(1), s.FontSize(14), s.FontWeight(s.Bold))
	if g.Coins > 0 {
		d.icons.Sized("coin", 14, icons.White)
		ui.Text(strconv.Itoa(g.Coins)).Style(s.FontSize(13), s.FontWeight(s.Bold))
	}
}

// giftPicker menampilkan gift terpilih; diklik untuk mencari gift lain.
func (d *dashboard) giftPicker(selected, query *ui.Signal[string], open *ui.Signal[bool], pick func(gifts.Entry)) {
	if giftState.list.Peek() == nil && !giftState.failed.Peek() {
		d.loadGifts()
	}
	ui.Dynamic(func() {
		name := selected.Get()
		current := gifts.Entry{Name: name}
		for _, g := range giftMatches("") {
			if strings.EqualFold(g.Name, name) {
				current = g
				break
			}
		}
		button := dropButton(d.translate("Pilih gift"), open, func() {
			if name == "" {
				ui.Text(d.translate("Pilih gift")).Style(s.Grow(1), s.FontSize(13), kit.Muted())
			} else {
				d.giftFace(current)
			}
			d.icons.Sized("chev", 14, icons.Muted)
		})
		ui.Popover(button, open, func(panel ui.Element) {
			popupStyle(panel, 420)
			field(query, d.translate("Cari nama atau koin..."))
			ui.ScrollView().Style(s.Height(220), s.Gap(2), s.Align(s.Stretch)).Children(func() {
				ui.Dynamic(func() {
					found := giftMatches(query.Get())
					// dibatasi supaya ikon tidak diunduh sekaligus
					chosen := selected.Peek()
					for _, g := range found[:min(len(found), giftPageSize)] {
						row := ui.ButtonBase().Label(g.Name).OnClick(func() {
							pick(g)
							query.Set("")
							open.Set(false)
						})
						row.Style(s.Padding(6, 8), s.Gap(10), s.Radius(8), s.Align(s.Center), s.Shrink(0),
							kit.Paint(func(p kit.Palette) s.Attr { return s.Hover(s.Background(p.AccentBG)) }))
						row.Children(func() {
							d.giftFace(g)
							if g.Name == chosen {
								d.icons.Sized("check", 16, icons.Accent)
							}
						})
					}
					if len(found) > giftPageSize {
						ui.Text(d.translate("Ketik untuk mencari gift lainnya")).Style(s.FontSize(11), s.Padding(6), kit.Muted())
					}
				})
			})
		})
	})
}

var triggerKinds = []struct{ id, name, icon string }{
	{"gift", "Gift", "gift"}, {"follow", "Follow", "users"}, {"share", "Share", "link"},
	{"join", "Join", "next"}, {"like", "Like", "heart"}, {"chat", "Komentar", "chat"},
}

// triggerPicker: dropdown jenis pemicu.
func (d *dashboard) triggerPicker() {
	f := d.actions
	ui.Dynamic(func() {
		kind := f.kind.Get()
		face := func(name, icon string) {
			d.icons.Sized(icon, 18, icons.Accent)
			ui.Text(d.translate(name)).Style(s.Grow(1), s.FontSize(14), s.FontWeight(s.Bold))
		}
		button := dropButton(d.translate("Pemicu"), f.kindOpen, func() {
			for _, k := range triggerKinds {
				if k.id == kind {
					face(k.name, k.icon)
				}
			}
			d.icons.Sized("chev", 14, icons.Muted)
		})
		ui.Popover(button, f.kindOpen, func(panel ui.Element) {
			popupStyle(panel, 420)
			for _, k := range triggerKinds {
				row := ui.ButtonBase().Label(k.name).OnClick(func() {
					f.kind.Set(k.id)
					f.kindOpen.Set(false)
				})
				row.Style(s.Padding(9, 10), s.Gap(10), s.Radius(8), s.Align(s.Center),
					kit.Paint(func(p kit.Palette) s.Attr {
						if k.id == kind {
							return s.Background(p.AccentBG)
						}
						return s.Hover(s.Background(p.AccentBG))
					}))
				row.Children(func() { face(k.name, k.icon) })
			}
		})
	})
}

// numberBox: kolom angka berlabel, mengisi setengah baris.
func numberBox(title string, value *ui.Signal[string], hint string) {
	ui.Column().Style(s.Grow(1), s.Width(0), s.Gap(4), s.Align(s.Stretch)).Children(func() {
		label(title)
		field(value, hint)
	})
}

func (d *dashboard) giftFields() {
	f := d.actions
	specific := f.specific.Get()
	ui.Row().Style(s.Gap(6), s.Shrink(0)).Children(func() {
		for _, tab := range []struct {
			name, icon string
			on         bool
		}{{"Hadiah apa saja", "gift", false}, {"Hadiah tertentu", "star", true}} {
			text := d.translate(tab.name)
			b := kit.Button("", specific == tab.on, func() {
				f.specific.Set(tab.on)
				if tab.on && f.gift.Peek() == "" {
					d.openGiftDialog("", d.pickEventGift)
				}
			}).Label(text)
			b.Style(s.Grow(1), s.Gap(8), s.Align(s.Center), s.Justify(s.Center))
			b.Children(func() {
				color := icons.Text
				if specific == tab.on {
					color = icons.White
				}
				d.icons.Sized(tab.icon, 16, color)
				ui.Text(text)
			})
		}
	})
	if specific {
		ui.Dynamic(func() { d.giftCardPicked(f.gift.Get(), d.pickEventGift) })
		return
	}
	ui.Column().Style(s.Gap(4), s.Padding(12), s.Radius(10), s.BorderWidth(1), s.Align(s.Stretch), s.Shrink(0),
		kit.Paint(func(p kit.Palette) s.Attr { return s.BorderColor(p.Accent) })).Children(func() {
		ui.Text(d.translate("Rentang koin hadiah")).Style(s.FontSize(13), s.FontWeight(s.Bold))
		ui.Row().Style(s.Gap(8), s.Shrink(0)).Children(func() {
			d.coinBox(d.translate("Dari"), f.diamonds, "1")
			d.coinBox(d.translate("Sampai (0 = tanpa batas)"), f.maxDiamonds, "0")
		})
	})
}

func (d *dashboard) pickEventGift(g gifts.Entry) { d.actions.gift.Set(g.Name) }

// coinBox: kolom angka dengan ikon koin TikTok.
func (d *dashboard) coinBox(title string, value *ui.Signal[string], hint string) {
	ui.Column().Style(s.Grow(1), s.Width(0), s.Gap(4), s.Align(s.Stretch)).Children(func() {
		label(title)
		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Shrink(0)).Children(func() {
			d.icons.Sized("coin", 18, icons.White)
			field(value, hint).Style(s.Grow(1), s.Width(0))
		})
	})
}

var whoIcons = map[string]string{"": "users", "followers": "heart", "mods": "lock", "subscribers": "star", "gifters": "gift", "user": "chat"}

// whoPicker: dropdown "siapa yang memicu" dengan ikon.
func (d *dashboard) whoPicker() {
	f := d.actions
	ui.Dynamic(func() {
		current := f.who.Get()
		face := func(id, name string) {
			d.icons.Sized(whoIcons[id], 18, icons.Accent)
			ui.Text(name).Style(s.Grow(1), s.FontSize(14), s.FontWeight(s.Bold))
		}
		button := dropButton(d.translate("Siapa yang memicu event"), f.whoOpen, func() {
			id := ""
			for _, w := range whoList {
				if d.translate(w[1]) == current {
					id = w[0]
				}
			}
			face(id, current)
			d.icons.Sized("chev", 14, icons.Muted)
		})
		ui.Popover(button, f.whoOpen, func(panel ui.Element) {
			popupStyle(panel, 420)
			for _, w := range whoList {
				name := d.translate(w[1])
				row := ui.ButtonBase().Label(name).OnClick(func() {
					f.who.Set(name)
					f.whoOpen.Set(false)
				})
				row.Style(s.Padding(9, 10), s.Gap(10), s.Radius(8), s.Align(s.Center),
					kit.Paint(func(p kit.Palette) s.Attr {
						if name == current {
							return s.Background(p.AccentBG)
						}
						return s.Hover(s.Background(p.AccentBG))
					}))
				row.Children(func() { face(w[0], name) })
			}
		})
	})
}

func (d *dashboard) eventForm() {
	f := d.actions
	ui.ScrollView().Style(s.MaxHeight(420), s.Gap(10), s.Align(s.Stretch), s.Margin(0, -20, 0, 0), s.Padding(0, 20, 0, 0)).Children(func() {
		label(d.translate("Siapa yang memicu event"))
		d.whoPicker()
		ui.Dynamic(func() {
			if f.who.Get() == d.translate("Pengguna tertentu") {
				field(f.users, "budi, ani")
			}
		})
		label(d.translate("Kenapa event ini jalan"))
		d.triggerPicker()
		ui.Dynamic(func() {
			ui.Column().Style(s.Gap(8), s.Align(s.Stretch), s.Shrink(0)).Children(func() {
				switch f.kind.Get() {
				case "gift":
					d.giftFields()
				case "like":
					label(d.translate("Setiap sekian like"))
					field(f.likes, "100")
				case "chat":
					label(d.translate("Kata atau command (kosong = semua komentar)"))
					field(f.keyword, "!boss")
				}
			})
		})
		ui.Dynamic(func() {
			if f.kind.Get() != "gift" {
				return
			}
			ui.Row().Style(s.Gap(10), s.Padding(10, 12), s.Radius(10), s.BorderWidth(1), s.Align(s.Center), s.Shrink(0),
				kit.Paint(func(p kit.Palette) s.Attr { return s.BorderColor(p.Line) })).Children(func() {
				ui.Column().Style(s.Grow(1), s.Width(0), s.Gap(2)).Children(func() {
					ui.Text(d.translate("Tunggu combo selesai")).Style(s.FontSize(13), s.FontWeight(s.Bold))
					ui.Text(d.translate("Aktif: bereaksi sekali. Mati: setiap gift masuk.")).Style(s.FontSize(11), kit.Muted())
				})
				ui.Switch(f.waitCombo, "")
			})
		})
		ui.Row().Style(s.Gap(8), s.Shrink(0)).Children(func() {
			numberBox(d.translate("Jeda untuk semua (detik)"), f.cooldown, "5")
			numberBox(d.translate("Jeda per orang (detik)"), f.userCooldown, "0")
		})
		label(d.translate("Actions yang dijalankan"))
		list := d.profile().Actions
		if len(list) == 0 {
			d.empty("Belum ada actions. Buat satu untuk mulai.")
		}
		for _, a := range list {
			on := f.picked[a.ID]
			if on == nil {
				continue
			}
			info := []string{}
			if a.Sound && a.File != "" {
				info = append(info, soundLabel(a.File))
			}
			if a.Speak {
				info = append(info, "“"+a.Text+"”")
			}
			ui.Row().Style(tile(), s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.Checkbox(on, "").Label(a.Name)
				d.icons.Sized("tts", 18, icons.Accent)
				ui.Column().Style(s.Grow(1), s.Width(0), s.Gap(1)).Children(func() {
					ui.Text(a.Name).Style(s.FontSize(14), s.FontWeight(s.Bold))
					ui.Text(strings.Join(info, " · ")).Style(s.FontSize(11), kit.Muted())
				})
			})
		}
	})
	d.formButtons(func() { d.testEvent(d.formEvent()) }, d.storeEvent)
}
