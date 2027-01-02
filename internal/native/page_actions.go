package native

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"rolive/internal/actions"
	"rolive/internal/gifts"
	"rolive/internal/native/giftart"
	"rolive/internal/native/icons"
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
	voice, who, users            *ui.Signal[string]
	maxDiamonds, userCooldown    *ui.Signal[string]
	picking                      *ui.Signal[bool]
}

func newActionsPage() *actionsPage {
	text := func(v string) *ui.Signal[string] { return ui.NewSignal(v) }
	return &actionsPage{editAction: ui.NewSignal(false), editEvent: ui.NewSignal(false),
		name: text(""), file: text(""), text: text(""), sound: ui.NewSignal(false), speak: ui.NewSignal(true),
		kind: text("gift"), gift: text(""), keyword: text(""), simGift: text("Rose"),
		diamonds: text("0"), likes: text("100"), cooldown: text("5"), diamondsSim: text("1"), picked: map[string]*ui.Signal[bool]{},
		voice: text(""), who: text(""), users: text(""), maxDiamonds: text("0"), userCooldown: text("0"), picking: ui.NewSignal(false)}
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
	f.voice.Set(a.Voice)
	f.picking.Set(false)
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
	f.userCooldown.Set(strconv.Itoa(t.UserCooldown))
	f.maxDiamonds.Set(strconv.Itoa(t.MaxDiamonds))
	f.users.Set(t.Users)
	f.kind.Set(t.Type)
	for _, w := range whoList {
		if w[0] == t.Who {
			f.who.Set(d.translate(w[1]))
		}
	}
	f.picked = map[string]*ui.Signal[bool]{}
	for _, a := range d.profile().Actions {
		f.picked[a.ID] = ui.NewSignal(slices.Contains(t.Actions, a.ID))
	}
	f.editEvent.Set(true)
}

func (d *dashboard) formAction() actions.Action {
	f := d.actions
	return actions.Action{ID: f.actionID, Name: strings.TrimSpace(f.name.Peek()), Sound: f.sound.Peek(), File: f.file.Peek(),
		Speak: f.speak.Peek(), Text: f.text.Peek(), Voice: f.voice.Peek()}
}

func (d *dashboard) formEvent() actions.Trigger {
	f := d.actions
	t := actions.Trigger{ID: f.eventID, Type: f.kind.Peek(), Gift: strings.TrimSpace(f.gift.Peek()), Keyword: strings.TrimSpace(f.keyword.Peek()),
		MinDiamonds: number(f.diamonds), Likes: number(f.likes), Cooldown: number(f.cooldown)}
	t.MaxDiamonds, t.UserCooldown, t.Users = number(f.maxDiamonds), number(f.userCooldown), f.users.Peek()
	for _, w := range whoList {
		if d.translate(w[1]) == f.who.Peek() {
			t.Who = w[0]
		}
	}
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
		t.Disabled = p.Events[i].Disabled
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

func (d *dashboard) section(icon, title, hint, count, button string, add func(), body func()) {
	ui.Column().Style(kit.Card, s.Shrink(0), s.Gap(10), s.Align(s.Stretch)).Children(func() {
		ui.Row().Style(s.Gap(10), s.Align(s.Center), s.Wrap(true), s.Shrink(0)).Children(func() {
			sectionHead(icon, d.translate(title), d.translate(hint))
			if count != "" {
				ui.Text(count).Style(s.Padding(3, 10), s.Radius(99), s.FontSize(12), kit.Muted(), kit.Paint(func(p kit.Palette) s.Attr { return s.Background(p.BG) }))
			}
			if add != nil {
				kit.Button(d.translate(button), true, d.gated(add)).Style(s.Padding(5, 12), s.FontSize(13))
			}
		})
		body()
	})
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
				ui.Text(d.translate("Yang terjadi di live kamu saat sesuatu muncul: suara dan ucapan.")).Style(kit.Muted(), s.Shrink(0))
				var addAction, addEvent func()
				if len(p.Actions) < actions.MaxActions {
					addAction = func() { d.openAction(actions.Action{Speak: true}) }
				}
				if len(p.Events) < actions.MaxEvents {
					addEvent = func() { d.openEvent(actions.Trigger{Type: "gift", Likes: 100, Cooldown: 5}) }
				}
				d.section("zap", "Actions", "Putar suara atau ucapkan teks", count(len(p.Actions), actions.MaxActions), "+ Action baru", addAction, func() {
					if len(p.Actions) == 0 {
						d.empty("Belum ada actions. Buat satu untuk mulai.")
						return
					}
					ui.List(p.Actions, func(a actions.Action) string { return a.ID }, func(a actions.Action, _ ui.ListRow) {
						d.actionRow(a)
					}).Reorder(func(rows []int, to int) {
						next := d.profile()
						next.Actions = ui.MoveItems(next.Actions, rows, to)
						d.saveProfile(next, nil)
					}).Style(s.Shrink(0))
				})
				d.section("spark", "Events", "Pemicu untuk actions", count(len(p.Events), actions.MaxEvents), "+ Event baru", addEvent, func() {
					if len(p.Events) == 0 {
						d.empty("Belum ada events. Buat satu untuk memicu actions.")
						return
					}
					ui.List(p.Events, func(t actions.Trigger) string { return t.ID }, func(t actions.Trigger, _ ui.ListRow) {
						d.eventRow(p, t)
					}).Reorder(func(rows []int, to int) {
						next := d.profile()
						next.Events = ui.MoveItems(next.Events, rows, to)
						d.saveProfile(next, nil)
					}).Style(s.Shrink(0))
				})
				d.soonCard("mon", "Layar", "Gambar atau video di OBS")
				d.soonCard("sync", "Timer", "Jalankan actions berkala")
			})
		})
		d.simulatorCard()
	})
	d.modal(f.editAction, "Action", d.actionForm)
	d.modal(f.editEvent, "Event", d.eventForm)
}

func (d *dashboard) simulatorCard() {
	f := d.actions
	d.section("live", "Simulator event", "Coba actions tanpa menunggu event asli", "", "", nil, func() {
		ui.Row().Style(s.Gap(8), s.Wrap(true), s.Shrink(0)).Children(func() {
			send := func(label string, event map[string]any) {
				kit.Button(d.translate(label), false, d.gated(func() { d.simulate(event) }))
			}
			send("Simulasikan follow", map[string]any{"type": "follow"})
			send("Simulasikan share", map[string]any{"type": "share"})
			send("Simulasikan join", map[string]any{"type": "join"})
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
		d.giftSelect(func(name string, coins int) {
			f.simGift.Set(name)
			f.diamondsSim.Set(strconv.Itoa(coins))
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
		label(d.translate("Suara"))
		d.actionVoice()
	})
	d.formButtons(func() { d.testActions(d.formAction()) }, d.storeAction)
}

func (d *dashboard) eventForm() {
	f := d.actions
	ui.ScrollView().Style(s.MaxHeight(420), s.Gap(8), s.Align(s.Stretch)).Children(func() {
		label(d.translate("Siapa yang memicu event"))
		who := []string{}
		for _, w := range whoList {
			who = append(who, d.translate(w[1]))
		}
		ui.Select(f.who, who).Label(d.translate("Siapa yang memicu event"))
		ui.Dynamic(func() {
			if f.who.Get() == d.translate("Pengguna tertentu") {
				field(f.users, "budi, ani")
			}
		})
		label(d.translate("Pemicu"))
		ui.Dynamic(func() {
			ui.Row().Style(s.Gap(8), s.Wrap(true), s.Shrink(0)).Children(func() {
				for _, k := range []struct{ id, name string }{{"gift", "Gift"}, {"follow", "Follow"}, {"share", "Share"}, {"join", "Join"}, {"like", "Like"}, {"chat", "Komentar"}} {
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
					d.giftSelect(func(name string, _ int) { f.gift.Set(name) })
					label(d.translate("Atau rentang diamond: dari, sampai (0 = tanpa batas)"))
					ui.Row().Style(s.Gap(8), s.Shrink(0)).Children(func() {
						field(f.diamonds, "1").Style(s.Grow(1), s.Width(0))
						field(f.maxDiamonds, "0").Style(s.Grow(1), s.Width(0))
					})
				case "like":
					label(d.translate("Setiap sekian like"))
					field(f.likes, "100")
				case "chat":
					label(d.translate("Kata atau command (kosong = semua komentar)"))
					field(f.keyword, "!boss")
				}
			})
		})
		ui.Row().Style(s.Gap(8), s.Shrink(0)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Width(0), s.Gap(4), s.Align(s.Stretch)).Children(func() {
				label(d.translate("Jeda untuk semua (detik)"))
				field(f.cooldown, "5")
			})
			ui.Column().Style(s.Grow(1), s.Width(0), s.Gap(4), s.Align(s.Stretch)).Children(func() {
				label(d.translate("Jeda per orang (detik)"))
				field(f.userCooldown, "0")
			})
		})
		label(d.translate("Jalankan actions"))
		list := d.profile().Actions
		if len(list) == 0 {
			d.empty("Belum ada actions. Buat satu untuk mulai.")
		}
		for _, a := range list {
			if on := f.picked[a.ID]; on != nil {
				toggleRow(on, a.Name, "")
			}
		}
	})
	d.formButtons(func() { d.testEvent(d.formEvent()) }, d.storeEvent)
}

func count(used, limit int) string { return strconv.Itoa(used) + "/" + strconv.Itoa(limit) }

func (d *dashboard) soonCard(icon, title, hint string) {
	ui.Row().Style(kit.Card, s.Shrink(0), s.Gap(10), s.Align(s.Center)).Children(func() {
		sectionHead(icon, d.translate(title), d.translate(hint))
		ui.Text(locales.ComingSoon()).Style(s.FontSize(12), kit.Muted())
	})
}

func (d *dashboard) eventSwitch(t actions.Trigger) {
	on := ui.NewSignal(!t.Disabled)
	ui.Switch(on, "").Label(t.Summary()).OnChange(func() {
		next := d.profile()
		if i := slices.IndexFunc(next.Events, func(x actions.Trigger) bool { return x.ID == t.ID }); i >= 0 {
			next.Events[i].Disabled = !on.Peek()
			d.saveProfile(next, nil)
		}
	})
}

func (d *dashboard) giftSelect(pick func(name string, coins int)) {
	first := d.translate("Pilih dari daftar gift")
	labels := []string{first}
	for _, g := range gifts.Known {
		labels = append(labels, g.Name+" ("+strconv.Itoa(g.Coins)+" coin)")
	}
	chosen := ui.NewSignal(first)
	ui.Select(chosen, labels).Label(first).OnChange(func() {
		if i := slices.Index(labels, chosen.Peek()); i > 0 {
			pick(gifts.Known[i-1].Name, gifts.Known[i-1].Coins)
		}
	})
}

func (d *dashboard) iconButton(icon, name string, action func()) {
	b := ui.ButtonBase().Label(name).OnClick(action)
	b.Style(s.Width(30), s.Height(30), s.Shrink(0), s.Radius(8), s.BorderWidth(1), s.Align(s.Center), s.Justify(s.Center),
		kit.Paint(func(p kit.Palette) s.Attr { return s.Of(s.Background(p.Card), s.BorderColor(p.Line)) }))
	b.Children(func() { d.icons.Sized(icon, 16, icons.Text) })
}

var whoList = [][2]string{{"", "Semua orang"}, {"followers", "Followers"}, {"mods", "Moderator"},
	{"subscribers", "Subscribers"}, {"gifters", "Pemberi hadiah"}, {"user", "Pengguna tertentu"}}

func (d *dashboard) rowBox(body func()) {
	ui.Column().Style(s.Padding(0, 0, 8, 0), s.Align(s.Stretch)).Children(func() {
		ui.Row().Style(tile(), s.Gap(10), s.Align(s.Center), s.Wrap(true)).Children(func() {
			d.icons.Sized("grip", 16, icons.Muted)
			body()
		})
	})
}

func pill(icon string, art func(), title string) {
	ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Padding(6, 10), s.Radius(10), s.BorderWidth(1),
		kit.Paint(func(p kit.Palette) s.Attr { return s.BorderColor(p.Line) })).Children(func() {
		art()
		ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Bold))
	})
}

func (d *dashboard) actionRow(a actions.Action) {
	parts := []string{}
	if a.Sound && a.File != "" {
		parts = append(parts, soundLabel(a.File))
	}
	if a.Speak {
		parts = append(parts, "“"+a.Text+"”")
	}
	d.rowBox(func() {
		d.icons.Sized("tts", 20, icons.Accent)
		ui.Column().Style(s.Grow(1), s.Basis(180), s.Gap(2)).Children(func() {
			ui.Text(a.Name).Style(s.FontSize(13), s.FontWeight(s.Bold))
			ui.Text(strings.Join(parts, " · ")).Style(s.FontSize(12), kit.Muted())
		})
		d.iconButton("play", d.translate("Tes"), d.gated(func() { d.testActions(a) }))
		d.iconButton("edit", "Edit", d.gated(func() { d.openAction(a) }))
		d.iconButton("copy", d.translate("Salin"), d.gated(func() {
			next := d.profile()
			if len(next.Actions) >= actions.MaxActions {
				return
			}
			copied := a
			copied.ID, copied.Name = newID(), a.Name+" 2"
			next.Actions = append(next.Actions, copied)
			d.saveProfile(next, nil)
		}))
		d.iconButton("trash", d.translate("Hapus"), d.gated(func() {
			next := d.profile()
			next.Actions = slices.DeleteFunc(next.Actions, func(x actions.Action) bool { return x.ID == a.ID })
			d.saveProfile(next, nil)
		}))
	})
}

func (d *dashboard) eventRow(p actions.Profile, t actions.Trigger) {
	who := d.translate("Semua orang")
	for _, w := range whoList {
		if w[0] == t.Who {
			who = d.translate(w[1])
		}
	}
	arrow := func() { d.icons.Sized("next", 14, icons.Muted) }
	d.rowBox(func() {
		pill("users", func() { d.icons.Sized("users", 16, icons.Accent) }, who)
		arrow()
		pill("", func() { d.eventArt(t) }, t.Summary())
		arrow()
		ui.Row().Style(s.Grow(1), s.Basis(120), s.Gap(6), s.Wrap(true)).Children(func() {
			for _, id := range t.Actions {
				if a, ok := p.Find(id); ok {
					pill("tts", func() { d.icons.Sized("tts", 16, icons.Muted) }, a.Name)
				}
			}
		})
		d.eventSwitch(t)
		d.iconButton("play", d.translate("Tes"), d.gated(func() { d.testEvent(t) }))
		d.iconButton("edit", "Edit", d.gated(func() { d.openEvent(t) }))
		d.iconButton("trash", d.translate("Hapus"), d.gated(func() {
			next := d.profile()
			next.Events = slices.DeleteFunc(next.Events, func(x actions.Trigger) bool { return x.ID == t.ID })
			d.saveProfile(next, nil)
		}))
	})
}

func (d *dashboard) actionVoice() {
	f := d.actions
	presets := d.state.Peek().VoiceCatalog.Presets
	row := func(id, name, lang string, click func()) {
		b := ui.Button("").Label(name).OnClick(click)
		b.Style(kit.Ghost, s.Padding(8, 10), s.Gap(8), s.Radius(8), s.Justify(s.Start), s.Shrink(0))
		b.Children(func() {
			if lang != "" {
				icons.Flag(lang)
			}
			ui.Text(name).Style(s.Grow(1))
		})
	}
	ui.Dynamic(func() {
		name, lang := d.translate("Ikuti Text To Speech"), ""
		for _, p := range presets {
			if p.ID == f.voice.Get() {
				name, lang = p.Label, p.Lang
			}
		}
		row("", name+"  ▾", lang, func() { f.picking.Set(!f.picking.Peek()) })
		if !f.picking.Get() {
			return
		}
		ui.ScrollView().Style(s.Height(160), s.Shrink(0), s.Gap(2), s.Align(s.Stretch)).Children(func() {
			choose := func(id string) func() {
				return func() {
					f.voice.Set(id)
					f.picking.Set(false)
				}
			}
			row("", d.translate("Ikuti Text To Speech"), "", choose(""))
			for _, p := range presets {
				row(p.ID, p.Label, p.Lang, choose(p.ID))
			}
		})
	})
}

func (d *dashboard) eventArt(t actions.Trigger) {
	if t.Type == "gift" {
		giftart.Show(t.Gift, 20)
		return
	}
	icon := map[string]string{"follow": "users", "like": "heart", "chat": "chat", "share": "link", "join": "next"}[t.Type]
	d.icons.Sized(icon, 16, icons.Accent)
}
