package native

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"rolive/internal/actions"
	"rolive/internal/native/giftart"
	"rolive/internal/native/kit"
	"rolive/locales"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type actionsPage struct {
	run                          actionRunner
	editAction, editEvent        *ui.Signal[bool]
	actionID, eventID            string
	name, file, text             *ui.Signal[string]
	sound, speak                 *ui.Signal[bool]
	kind, gift, keyword, simGift *ui.Signal[string]
	diamonds, likes, cooldown    *ui.Signal[string]
	diamondsSim                  *ui.Signal[string]
	picked                       map[string]*ui.Signal[bool]
}

func newActionsPage() *actionsPage {
	text := func(v string) *ui.Signal[string] { return ui.NewSignal(v) }
	return &actionsPage{editAction: ui.NewSignal(false), editEvent: ui.NewSignal(false),
		name: text(""), file: text(""), text: text(""), sound: ui.NewSignal(false), speak: ui.NewSignal(true),
		kind: text("gift"), gift: text(""), keyword: text(""), simGift: text("Rose"),
		diamonds: text("0"), likes: text("100"), cooldown: text("5"), diamondsSim: text("1"), picked: map[string]*ui.Signal[bool]{}}
}

func (d *dashboard) profile() actions.Profile {
	p := d.state.Peek().Settings.Actions.Current()
	p.Actions, p.Events = slices.Clone(p.Actions), slices.Clone(p.Events)
	return p
}

func (d *dashboard) saveProfile(p actions.Profile, done func()) {
	d.putSettings(map[string]any{"actions": actions.Config{Profiles: []actions.Profile{p}}}, done)
}

func newID() string { return strconv.FormatInt(time.Now().UnixNano(), 36) }

func number(v *ui.Signal[string]) int {
	n, _ := strconv.Atoi(strings.TrimSpace(v.Peek()))
	return n
}

func (d *dashboard) openAction(a actions.Action) {
	f := d.actions
	f.actionID = a.ID
	f.name.Set(a.Name)
	f.sound.Set(a.Sound)
	f.file.Set(a.File)
	f.speak.Set(a.Speak)
	f.text.Set(a.Text)
	f.editAction.Set(true)
}

func (d *dashboard) openEvent(t actions.Trigger) {
	f := d.actions
	f.eventID = t.ID
	f.kind.Set(t.Type)
	f.gift.Set(t.Gift)
	f.keyword.Set(t.Keyword)
	f.diamonds.Set(strconv.Itoa(t.MinDiamonds))
	f.likes.Set(strconv.Itoa(t.Likes))
	f.cooldown.Set(strconv.Itoa(t.Cooldown))
	f.picked = map[string]*ui.Signal[bool]{}
	for _, a := range d.profile().Actions {
		f.picked[a.ID] = ui.NewSignal(slices.Contains(t.Actions, a.ID))
	}
	f.editEvent.Set(true)
}

func (d *dashboard) formAction() actions.Action {
	f := d.actions
	return actions.Action{ID: f.actionID, Name: strings.TrimSpace(f.name.Peek()), Sound: f.sound.Peek(), File: f.file.Peek(),
		Speak: f.speak.Peek(), Text: f.text.Peek()}
}

func (d *dashboard) formEvent() actions.Trigger {
	f := d.actions
	t := actions.Trigger{ID: f.eventID, Type: f.kind.Peek(), Gift: strings.TrimSpace(f.gift.Peek()), Keyword: strings.TrimSpace(f.keyword.Peek()),
		MinDiamonds: number(f.diamonds), Likes: number(f.likes), Cooldown: number(f.cooldown)}
	for _, a := range d.profile().Actions {
		if on := f.picked[a.ID]; on != nil && on.Peek() {
			t.Actions = append(t.Actions, a.ID)
		}
	}
	return t
}

func (d *dashboard) testActions(list ...actions.Action) {
	gift := d.actions.gift.Peek()
	if gift == "" {
		gift = d.actions.simGift.Peek()
	}
	for _, a := range list {
		d.enqueue(actionJob{a, "Penonton", gift})
	}
}

func (d *dashboard) testEvent(t actions.Trigger) {
	p := d.profile()
	for _, id := range t.Actions {
		if a, ok := p.Find(id); ok {
			d.testActions(a)
		}
	}
}

func (d *dashboard) storeAction() {
	a, p := d.formAction(), d.profile()
	if a.Name == "" {
		d.fail("Nama wajib diisi")
		return
	}
	if a.ID == "" {
		a.ID = newID()
		p.Actions = append(p.Actions, a)
	} else if i := slices.IndexFunc(p.Actions, func(x actions.Action) bool { return x.ID == a.ID }); i >= 0 {
		p.Actions[i] = a
	}
	d.saveProfile(p, func() { d.actions.editAction.Set(false) })
}

func (d *dashboard) storeEvent() {
	t, p := d.formEvent(), d.profile()
	if len(t.Actions) == 0 {
		d.fail("Pilih minimal satu action")
		return
	}
	if t.Type == "gift" && t.Gift == "" && t.MinDiamonds <= 0 {
		d.fail("Isi nama gift atau minimal diamond")
		return
	}
	if t.ID == "" {
		t.ID = newID()
		p.Events = append(p.Events, t)
	} else if i := slices.IndexFunc(p.Events, func(x actions.Trigger) bool { return x.ID == t.ID }); i >= 0 {
		p.Events[i] = t
	}
	d.saveProfile(p, func() { d.actions.editEvent.Set(false) })
}

func (d *dashboard) pickSound() {
	name := ""
	d.async(func() error {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Filters: []mygo.FileFilter{{Name: "MP3", Extensions: []string{"mp3"}, MIMETypes: []string{"audio/mpeg"}}}})
		if err != nil || len(paths) == 0 {
			return err
		}
		name, err = importSound(paths[0])
		return err
	}, func(err error) {
		if err != nil {
			d.fail(err.Error())
		} else if name != "" {
			d.actions.file.Set(name)
		}
	})
}

func (d *dashboard) section(icon, title, hint, button string, add func(), body func()) {
	ui.Column().Style(kit.Card, s.Shrink(0), s.Gap(10), s.Align(s.Stretch)).Children(func() {
		ui.Row().Style(s.Gap(10), s.Align(s.Center), s.Wrap(true), s.Shrink(0)).Children(func() {
			sectionHead(icon, d.translate(title), d.translate(hint))
			if add != nil {
				kit.Button(d.translate(button), true, d.gated(add))
			}
		})
		body()
	})
}

func (d *dashboard) itemRow(art func(), title, note string, test, edit, remove func()) {
	ui.Row().Style(tile(), s.Gap(10), s.Align(s.Center), s.Wrap(true), s.Shrink(0)).Children(func() {
		art()
		ui.Column().Style(s.Grow(1), s.Basis(180), s.Gap(2)).Children(func() {
			ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Bold))
			ui.Text(note).Style(s.FontSize(12), kit.Muted())
		})
		kit.Button(d.translate("Tes"), false, d.gated(test))
		kit.Button("Edit", false, d.gated(edit))
		kit.Button(d.translate("Hapus"), false, d.gated(remove))
	})
}

func (d *dashboard) eventArt(t actions.Trigger) {
	if t.Type == "gift" {
		giftart.Show(t.Gift, 32)
		return
	}
	icon := map[string]string{"follow": "users", "like": "heart", "chat": "chat"}[t.Type]
	d.badge(icon, 32, kit.Paint(func(p kit.Palette) s.Attr { return s.Background(p.AccentBG) }))
}

func (d *dashboard) empty(text string) {
	ui.Text(d.translate(text)).Style(kit.Muted(), s.FontSize(13), s.AlignSelf(s.Center), s.Margin(20, 0))
}

func (d *dashboard) actionsView() {
	f := d.actions
	d.gamePage(func() {
		ui.Dynamic(func() {
			p := d.state.Get().Settings.Actions.Current()
			ui.Column().Style(s.Shrink(0), s.Gap(16), s.Align(s.Stretch)).Children(func() {
				var addAction func()
				if len(p.Actions) < actions.MaxActions {
					addAction = func() { d.openAction(actions.Action{Speak: true}) }
				}
				d.section("zap", "Actions", "Putar suara atau ucapkan teks", "+ Action baru", addAction, func() {
					if len(p.Actions) == 0 {
						d.empty("Belum ada actions. Buat satu untuk mulai.")
					}
					for _, a := range p.Actions {
						parts := []string{}
						if a.Sound && a.File != "" {
							parts = append(parts, soundLabel(a.File))
						}
						if a.Speak {
							parts = append(parts, "“"+a.Text+"”")
						}
						d.itemRow(func() {}, a.Name, strings.Join(parts, " · "), func() { d.testActions(a) }, func() { d.openAction(a) }, func() {
							next := d.profile()
							next.Actions = slices.DeleteFunc(next.Actions, func(x actions.Action) bool { return x.ID == a.ID })
							d.saveProfile(next, nil)
						})
					}
				})
				var addEvent func()
				if len(p.Events) < actions.MaxEvents {
					addEvent = func() { d.openEvent(actions.Trigger{Type: "gift", Likes: 100, Cooldown: 5}) }
				}
				d.section("spark", "Events", "Pemicu untuk actions", "+ Event baru", addEvent, func() {
					if len(p.Events) == 0 {
						d.empty("Belum ada events. Buat satu untuk memicu actions.")
					}
					for _, t := range p.Events {
						names := []string{}
						for _, id := range t.Actions {
							if a, ok := p.Find(id); ok {
								names = append(names, a.Name)
							}
						}
						d.itemRow(func() { d.eventArt(t) }, t.Summary(), "→ "+strings.Join(names, ", ")+" · cooldown "+strconv.Itoa(t.Cooldown)+"s",
							func() { d.testEvent(t) }, func() { d.openEvent(t) }, func() {
								next := d.profile()
								next.Events = slices.DeleteFunc(next.Events, func(x actions.Trigger) bool { return x.ID == t.ID })
								d.saveProfile(next, nil)
							})
					}
				})
				d.section("mon", "Layar", "Gambar atau video di OBS", "", nil, func() { ui.Text(locales.ComingSoon()).Style(kit.Muted()) })
				d.section("sync", "Timer", "Jalankan actions berkala", "", nil, func() { ui.Text(locales.ComingSoon()).Style(kit.Muted()) })
			})
		})
		d.simulatorCard()
	})
	d.modal(f.editAction, "Action", d.actionForm)
	d.modal(f.editEvent, "Event", d.eventForm)
}

func (d *dashboard) simulatorCard() {
	f := d.actions
	d.section("live", "Simulator event", "Coba actions tanpa menunggu event asli", "", nil, func() {
		ui.Row().Style(s.Gap(8), s.Wrap(true), s.Shrink(0)).Children(func() {
			send := func(label string, event map[string]any) {
				kit.Button(d.translate(label), false, d.gated(func() { d.simulate(event) }))
			}
			send("Simulasikan follow", map[string]any{"type": "follow"})
			send("Simulasikan 10 likes", map[string]any{"type": "like", "count": 10})
			kit.Button(d.translate("Simulasikan komentar"), false, d.gated(func() {
				message := "halo"
				for _, t := range d.profile().Events {
					if t.Type == "chat" && t.Keyword != "" {
						message = t.Keyword
						break
					}
				}
				d.simulate(map[string]any{"type": "chat", "message": message})
			}))
		})
		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Shrink(0)).Children(func() {
			ui.Dynamic(func() { giftart.Show(f.simGift.Get(), 36) })
			field(f.simGift, "Gift").Style(s.Grow(1))
			field(f.diamondsSim, "Diamond").Style(s.Width(100))
			kit.Button(d.translate("Simulasikan gift"), true, d.gated(func() {
				d.simulate(map[string]any{"type": "gift", "giftName": f.simGift.Peek(), "diamonds": max(number(f.diamondsSim), 1), "count": 1, "isFinal": true})
			}))
		})
	})
}

func (d *dashboard) modal(open *ui.Signal[bool], title string, body func()) {
	ui.Dialog(open, func(panel ui.Element) {
		panel.Style(s.Width(520), s.MaxWidth(s.Fill), s.Padding(20), s.Gap(10), s.Radius(14), s.Align(s.Stretch),
			kit.Paint(func(p kit.Palette) s.Attr {
				return s.Of(s.Background(p.Card), s.BorderColor(p.Line), s.TextColor(p.Text))
			}))
		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Shrink(0)).Children(func() {
			ui.Text(title).Style(kit.Title, s.Grow(1))
			ui.Button("✕").Label(locales.Close()).OnClick(func() { open.Set(false) }).Style(kit.Ghost, s.Padding(4, 10))
		})
		body()
	})
}

func (d *dashboard) formButtons(test, save func()) {
	ui.Row().Style(s.Gap(8), s.Justify(s.End), s.Shrink(0), s.Margin(8, 0, 0, 0)).Children(func() {
		kit.Button(d.translate("Tes"), false, d.gated(test))
		kit.Button(d.translate("Simpan"), true, d.gated(save))
	})
}

func (d *dashboard) actionForm() {
	f := d.actions
	label(d.translate("Nama"))
	field(f.name, d.translate("Sambut gift"))
	toggleRow(f.sound, d.translate("Putar suara"), "")
	ui.Dynamic(func() {
		if !f.sound.Get() {
			return
		}
		ui.Row().Style(s.Gap(10), s.Align(s.Center), s.Shrink(0)).Children(func() {
			name := soundLabel(f.file.Get())
			if name == "" {
				name = d.translate("Belum ada file")
			}
			ui.Text(name).Style(s.Grow(1), s.Width(0), s.FontSize(13), kit.Muted())
			kit.Button(d.translate("Pilih MP3"), false, d.pickSound)
		})
	})
	toggleRow(f.speak, d.translate("Ucapkan teks"), "")
	ui.Dynamic(func() {
		if !f.speak.Get() {
			return
		}
		field(f.text, d.translate("Makasih {nama}!"))
		label(d.translate("{nama} diganti nama pengirim, {gift} diganti nama gift"))
	})
	d.formButtons(func() { d.testActions(d.formAction()) }, d.storeAction)
}

func (d *dashboard) eventForm() {
	f := d.actions
	label(d.translate("Pemicu"))
	ui.Dynamic(func() {
		ui.Row().Style(s.Gap(8), s.Wrap(true), s.Shrink(0)).Children(func() {
			for _, k := range []struct{ id, name string }{{"gift", "Gift"}, {"follow", "Follow"}, {"like", "Like"}, {"chat", "Komentar"}} {
				chip(d.translate(k.name), func() bool { return f.kind.Get() == k.id }, func() { f.kind.Set(k.id) })
			}
		})
	})
	ui.Dynamic(func() {
		ui.Column().Style(s.Gap(6), s.Align(s.Stretch), s.Shrink(0)).Children(func() {
			switch f.kind.Get() {
			case "gift":
				label(d.translate("Nama gift"))
				ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Shrink(0)).Children(func() {
					ui.Dynamic(func() { giftart.Show(f.gift.Get(), 36) })
					field(f.gift, "Lion").Style(s.Grow(1))
				})
				label(d.translate("Atau minimal diamond"))
				field(f.diamonds, "0")
			case "like":
				label(d.translate("Setiap sekian like"))
				field(f.likes, "100")
			case "chat":
				label(d.translate("Kata atau command (kosong = semua komentar)"))
				field(f.keyword, "!boss")
			}
		})
	})
	label(d.translate("Cooldown (detik)"))
	field(f.cooldown, "5")
	label(d.translate("Jalankan actions"))
	list := d.profile().Actions
	if len(list) == 0 {
		d.empty("Belum ada actions. Buat satu untuk mulai.")
	}
	ui.ScrollView().Style(s.MaxHeight(180), s.Gap(6), s.Align(s.Stretch)).Children(func() {
		for _, a := range list {
			if on := f.picked[a.ID]; on != nil {
				toggleRow(on, a.Name, "")
			}
		}
	})
	d.formButtons(func() { d.testEvent(d.formEvent()) }, d.storeEvent)
}
