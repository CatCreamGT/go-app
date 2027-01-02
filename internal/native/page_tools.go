package native

import (
	"encoding/json"
	"rolive/internal/native/icons"
	"rolive/internal/native/kit"
	"slices"
	"strconv"
	"strings"

	"rolive/locales"

	"github.com/egoist/mygo/audio"
	_ "github.com/egoist/mygo/audio/mp3"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type toolsForm struct {
	fallback, random                   *ui.Signal[bool]
	speed, volume                      *ui.Signal[float64]
	reply, user, message, gift, amount *ui.Signal[string]
	playing                            *audio.Player
	voice                              *ui.Signal[string]
	showVoice, showAI, picking         *ui.Signal[bool]
	showRules                          *ui.Signal[bool]
}

func newToolsForm() *toolsForm {
	return &toolsForm{fallback: ui.NewSignal(true), random: ui.NewSignal(false),
		speed: ui.NewSignal(0.0), volume: ui.NewSignal(100.0),
		reply: ui.NewSignal(""), user: ui.NewSignal("penonton1"), message: ui.NewSignal(""),
		gift: ui.NewSignal("Rose"), amount: ui.NewSignal("1"),
		voice: ui.NewSignal(""), showVoice: ui.NewSignal(false), showAI: ui.NewSignal(false), picking: ui.NewSignal(false), showRules: ui.NewSignal(false)}
}

func (d *dashboard) voiceLang() string {
	if isEnglish() {
		return "en"
	}
	return "id"
}

// voiceRoles is the catalog's roles plus those the games ask for.
func (d *dashboard) voiceRoles() []VoiceRole {
	state := d.state.Peek()
	list := slices.Clone(state.VoiceCatalog.Roles)
	for _, g := range state.Games {
		for _, id := range g.Capabilities.VoicePresets {
			if !slices.ContainsFunc(list, func(r VoiceRole) bool { return r.ID == id }) {
				list = append(list, VoiceRole{ID: id, Label: id})
			}
		}
	}
	return list
}

func (d *dashboard) openTools() {
	ai := d.state.Peek().Settings.AI
	d.form.provider.Set(ai.Provider)
	d.form.model.Set(ai.Model)
	d.form.endpoint.Set(ai.Endpoint)
	d.form.apiKey.Set("")
	state := d.state.Peek()
	preset, _ := state.Settings.Voice["default"].(string)
	d.tools.voice.Set(preset)
	d.tools.picking.Set(false)
	d.tools.random.Set(state.Settings.Voice["random"] == true)
	speed, _ := state.Settings.Voice["speed"].(float64)
	d.tools.speed.Set(speed)
	volume, ok := state.Settings.Voice["volume"].(float64)
	if !ok {
		volume = 100
	}
	d.tools.volume.Set(volume)
	d.tools.fallback.Set(state.Settings.Voice["fallback"] != false)
	d.tools.reply.Set("")
	d.loadReader()
	d.loadVoice()
	d.openPage("Suara & Tes")
}

func (d *dashboard) preview(preset, text string) {
	body := map[string]any{"preset": preset, "text": text, "preview": true,
		"speed": int(d.tools.speed.Peek()), "volume": int(d.tools.volume.Peek())}
	var sound *audio.Sound
	d.request(func() error {
		data, err := d.client.Fetch("/api/tts", body)
		if err == nil {
			sound, err = audio.DecodeSound(data)
		}
		return err
	}, func() {
		if d.tools.playing != nil {
			d.tools.playing.Pause()
		}
		d.tools.playing = sound.Play()
	})
}

func (d *dashboard) testAI() {
	d.tools.reply.Set(locales.WaitingAi())
	var answer struct{ Text string }
	d.async(func() error {
		data, err := d.client.Fetch("/api/ai/test", map[string]string{})
		if err == nil {
			err = json.Unmarshal(data, &answer)
		}
		return err
	}, func(err error) {
		if err != nil {
			d.tools.reply.Set("")
			d.fail(err.Error())
			return
		}
		if answer.Text == "" {
			answer.Text = locales.LocalMode()
		}
		d.tools.reply.Set(answer.Text)
		d.toast("", locales.TestAi(), answer.Text)
	})
}

func (d *dashboard) simulate(event map[string]any) {
	event["senderUid"], event["sender"] = d.tools.user.Peek(), d.tools.user.Peek()
	d.request(func() error { return d.client.Post("/api/simulate", event) }, nil)
}

func (d *dashboard) sendChat() {
	if text := strings.TrimSpace(d.tools.message.Peek()); text != "" {
		d.simulate(map[string]any{"type": "chat", "message": text})
		d.tools.message.Set("")
	}
}

// voicePicker adalah daftar suara dengan bendera bahasanya.
func (d *dashboard) voicePicker() {
	presets := d.state.Peek().VoiceCatalog.Presets
	row := func(id, name, lang string, click func()) {
		b := ui.Button("").Label(name).OnClick(click)
		b.Style(kit.Ghost, s.Padding(8, 10), s.Gap(8), s.Radius(8), s.Justify(s.Start), s.Shrink(0))
		b.Children(func() {
			if lang != "" {
				icons.Flag(lang)
			}
			ui.Text(name).Style(s.Grow(1))
			if id == d.tools.voice.Get() {
				ui.Box().Style(s.Width(8), s.Height(8), s.Shrink(0), s.Radius(99),
					kit.Paint(func(p kit.Palette) s.Attr { return s.Background(p.Accent) }))
			}
		})
	}
	ui.Dynamic(func() {
		name, lang := d.translate("Sesuai karakter"), ""
		for _, p := range presets {
			if p.ID == d.tools.voice.Get() {
				name, lang = p.Label, p.Lang
			}
		}
		selected := ui.Button("").Label(name).OnClick(func() { d.tools.picking.Set(!d.tools.picking.Peek()) })
		selected.Style(s.Padding(8, 10), s.Gap(8), s.Radius(8), s.Justify(s.Start))
		selected.Children(func() {
			if lang != "" {
				icons.Flag(lang)
			}
			ui.Text(name).Style(s.Grow(1))
			d.icons.Sized("chev", 14)
		})
		if !d.tools.picking.Get() {
			return
		}
		choose := func(id string) func() {
			return func() {
				d.tools.voice.Set(id)
				d.tools.picking.Set(false)
			}
		}
		ui.ScrollView().Style(s.Height(200), s.Shrink(0), s.Gap(2), s.Align(s.Stretch)).Children(func() {
			row("", d.translate("Sesuai karakter"), "", choose(""))
			for _, group := range []struct{ lang, title string }{{"id", "Indonesia"}, {"en", "English"}} {
				ui.Text(group.title).Style(s.FontSize(12), s.FontWeight(s.Bold), s.Padding(10, 10, 4, 10), s.Shrink(0), kit.Muted())
				for _, p := range presets {
					if p.Lang == group.lang {
						row(p.ID, p.Label, p.Lang, choose(p.ID))
					}
				}
			}
		})
	})
}

func (d *dashboard) toolsPage() {
	box := func(title string, body func()) {
		ui.Column().Style(kit.Card, s.Shrink(0), s.Gap(10), s.Align(s.Stretch)).Children(func() {
			ui.Text(title).Style(s.FontWeight(s.Bold))
			body()
		})
	}
	dialog := func(open *ui.Signal[bool], name string, width float32, body func()) {
		ui.Dialog(open, func(panel ui.Element) {
			panel.Style(s.Width(width), s.MaxWidth(s.Fill), s.Padding(20), s.Gap(10), s.Radius(14), s.Align(s.Stretch),
				kit.Paint(func(p kit.Palette) s.Attr {
					return s.Of(s.Background(p.Card), s.BorderColor(p.Line), s.TextColor(p.Text))
				}))
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(name).Style(kit.Title, s.Grow(1))
				d.glyphButton("close", 16).Label(locales.Close()).OnClick(func() { open.Set(false) }).Style(kit.Ghost, s.Padding(4, 10))
			})
			body()
		})
	}
	summary := func(open *ui.Signal[bool], icon, name, text, action string) {
		ui.Column().Style(kit.Card, s.Grow(1), s.Basis(200), s.Gap(10), s.Align(s.Start)).Children(func() {
			d.badge(icon, 40, kit.Paint(func(p kit.Palette) s.Attr { return s.Of(s.Background(p.AccentBG), s.TextColor(p.Accent)) }))
			ui.Text(name).Style(kit.Title)
			ui.Text(text).Style(s.FontSize(13), kit.Muted())
			d.iconed(ui.Button(""), "arrowright", action).OnClick(d.gated(func() { open.Set(true) }))
		})
	}
	d.gamePage(func() {
		ui.Row().Style(s.Gap(16), s.Wrap(true), s.Align(s.Stretch), s.Shrink(0)).Children(func() {
			summary(d.tools.showVoice, "live", d.translate("Suara"), d.translate("Satu suara NPC untuk semua game."), d.translate("Atur suara"))
			summary(d.tools.showAI, "spark", "AI", d.translate("Pilih AI lokal, Groq, atau server sendiri."), d.translate("Atur AI"))
			summary(d.tools.showRules, "gear", locales.TtsRules(), locales.TtsChooseWhichCommentsAreRead(), locales.TtsSetRules())
		})
		d.historyCard()
		d.mp3Card()
		box(locales.Simulation(), func() {
			field(d.tools.user, locales.ViewerName())
			ui.Row().Style(s.Gap(8)).Children(func() {
				field(d.tools.message, locales.ChatMessage()).OnSubmit(d.gated(d.sendChat)).Style(s.Grow(1))
				d.iconed(ui.Button(""), "send", locales.SendChat()).OnClick(d.gated(d.sendChat))
			})
			ui.Row().Style(s.Gap(8)).Children(func() {
				field(d.tools.gift, "Gift").Style(s.Grow(1))
				field(d.tools.amount, "Diamond").Style(s.Width(100))
				d.iconed(ui.Button(""), "gift", locales.SendGift()).OnClick(d.gated(func() {
					diamonds, err := strconv.Atoi(d.tools.amount.Peek())
					if err != nil || diamonds < 1 {
						diamonds = 1
					}
					d.simulate(map[string]any{"type": "gift", "giftName": d.tools.gift.Peek(), "diamonds": diamonds, "count": 1, "isFinal": true})
				}))
			})
		})
	})
	dialog(d.tools.showVoice, d.translate("Suara NPC"), 460, func() {
		ui.Text(d.translate("Suara default")).Style(s.FontSize(12), kit.Muted())
		d.voicePicker()
		ui.Switch(d.tools.random, d.translate("Suara acak"))
		ui.Dynamic(func() {
			ui.Text(d.translate("Kecepatan") + " " + strconv.Itoa(int(d.tools.speed.Get())) + "%")
		})
		ui.Slider(d.tools.speed, -50, 50)
		ui.Dynamic(func() {
			ui.Text("Volume " + strconv.Itoa(int(d.tools.volume.Get())))
		})
		ui.Slider(d.tools.volume, 0, 100)
		d.iconed(ui.Button(""), "play", locales.Try()).OnClick(d.gated(func() {
			preset := d.tools.voice.Peek()
			if preset == "" {
				preset = map[string]string{"id": "ardi", "en": "guy"}[d.voiceLang()]
			}
			text := "Halo, ini suara NPC."
			if strings.HasPrefix(preset, "guy") || strings.HasPrefix(preset, "jenny") {
				text = "Hello, this is the NPC voice."
			}
			d.preview(preset, text)
		}))
		ui.Checkbox(d.tools.fallback, locales.FallbackVoice())
		d.iconed(ui.PrimaryButton(""), "check", locales.SaveVoice(), icons.White).OnClick(d.gated(func() {
			roles := map[string]string{} // hapus pilihan lama per karakter
			for _, role := range d.voiceRoles() {
				roles[role.ID] = ""
			}
			d.saveSettings(map[string]any{"voice": map[string]any{"fallback": d.tools.fallback.Peek(), "roles": roles,
				"default": d.tools.voice.Peek(), "random": d.tools.random.Peek(),
				"speed": int(d.tools.speed.Peek()), "volume": int(d.tools.volume.Peek())}})
		}))
	})
	dialog(d.tools.showRules, locales.TtsRules(), 820, d.readerRules)
	dialog(d.tools.showAI, "AI", 460, func() {
		d.aiSettings()
		d.iconed(ui.Button(""), "bolt", locales.TestNow()).OnClick(d.gated(d.testAI))
		ui.Dynamic(func() {
			if reply := d.tools.reply.Get(); reply != "" {
				ui.Text(reply)
			}
		})
	})
}
