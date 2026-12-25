package native

import (
	"encoding/json"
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
	roles                              map[string]*ui.Signal[string]
	fallback                           *ui.Signal[bool]
	reply, user, message, gift, amount *ui.Signal[string]
	playing                            *audio.Player
	voice                              *ui.Signal[string]
	showVoice, showAI                  *ui.Signal[bool]
}

func newToolsForm() *toolsForm {
	return &toolsForm{roles: map[string]*ui.Signal[string]{}, fallback: ui.NewSignal(true),
		reply: ui.NewSignal(""), user: ui.NewSignal("penonton1"), message: ui.NewSignal(""),
		gift: ui.NewSignal("Rose"), amount: ui.NewSignal("1"),
		voice: ui.NewSignal("ardi"), showVoice: ui.NewSignal(false), showAI: ui.NewSignal(false)}
}

func (d *dashboard) voiceLang() string {
	if d.state.Peek().Settings.Voice["lang"] == "en" {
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
	lang := d.voiceLang()
	saved, _ := state.Settings.Voice["roles"].(map[string]any)
	for _, role := range d.voiceRoles() {
		preset, _ := saved[role.ID].(string)
		if !slices.ContainsFunc(state.VoiceCatalog.Presets, func(p struct{ ID, Label, Lang string }) bool { return p.ID == preset && p.Lang == lang }) {
			preset = role.Defs[lang]
		}
		if preset == "" {
			preset = map[string]string{"id": "ardi", "en": "guy"}[lang]
		}
		d.tools.roles[role.ID] = ui.NewSignal(preset)
	}
	if roles := d.voiceRoles(); len(roles) > 0 {
		d.tools.voice.Set(d.tools.roles[roles[0].ID].Peek())
	}
	d.tools.fallback.Set(state.Settings.Voice["fallback"] != false)
	d.tools.reply.Set("")
	d.openPage("Suara & Tes")
}

func (d *dashboard) preview(preset, text string) {
	go func() {
		data, err := d.client.Fetch("/api/tts", map[string]string{"preset": preset, "text": text})
		var sound *audio.Sound
		if err == nil {
			sound, err = audio.DecodeSound(data)
		}
		d.ctx.Post(func() {
			if err != nil {
				d.fail(err.Error())
				return
			}
			if d.tools.playing != nil {
				d.tools.playing.Pause()
			}
			d.tools.playing = sound.Play()
		})
	}()
}

func (d *dashboard) testAI() {
	d.tools.reply.Set(locales.WaitingAi())
	go func() {
		data, err := d.client.Fetch("/api/ai/test", map[string]string{})
		var answer struct{ Text string }
		if err == nil {
			err = json.Unmarshal(data, &answer)
		}
		d.ctx.Post(func() {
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
	}()
}

func (d *dashboard) simulate(event map[string]any) {
	event["senderUid"], event["sender"] = d.tools.user.Peek(), d.tools.user.Peek()
	go func() {
		if err := d.client.Post("/api/simulate", event); err != nil {
			d.ctx.Post(func() { d.fail(err.Error()) })
		}
	}()
}

func (d *dashboard) sendChat() {
	if text := strings.TrimSpace(d.tools.message.Peek()); text != "" {
		d.simulate(map[string]any{"type": "chat", "message": text})
		d.tools.message.Set("")
	}
}

func (d *dashboard) toolsPage() {
	box := func(title string, body func()) {
		ui.Column().Style(card, s.Shrink(0), s.Gap(10), s.Align(s.Stretch)).Children(func() {
			ui.Text(title).Style(s.FontWeight(s.Bold))
			body()
		})
	}
	dialog := func(open *ui.Signal[bool], name string, body func()) {
		ui.Dialog(open, func(panel ui.Element) {
			panel.Style(s.Width(460), s.Padding(20), s.Gap(10), s.Radius(14), s.Align(s.Stretch),
				paint(func(p palette) s.Attr {
					return s.Of(s.Background(p.card), s.BorderColor(p.line), s.TextColor(p.text))
				}))
			ui.Text(name).Style(title)
			body()
			ui.Button(locales.Close()).OnClick(func() { open.Set(false) })
		})
	}
	summary := func(open *ui.Signal[bool], icon, name, text, action string) {
		ui.Column().Style(card, s.Grow(1), s.Width(0), s.Gap(10), s.Align(s.Start)).Children(func() {
			d.badge(icon, 40, paint(func(p palette) s.Attr { return s.Of(s.Background(p.accentBg), s.TextColor(p.accent)) }))
			ui.Text(name).Style(title)
			ui.Text(text).Style(s.FontSize(13), muted())
			ui.Button(action + " →").OnClick(d.gated(func() { open.Set(true) }))
		})
	}
	d.gamePage(func() {
		ui.Row().Style(s.Gap(16), s.Align(s.Stretch), s.Shrink(0)).Children(func() {
			summary(d.tools.showVoice, "live", d.translate("Suara"), d.translate("Satu suara NPC untuk semua game."), d.translate("Atur suara"))
			summary(d.tools.showAI, "spark", "AI", d.translate("Pilih AI lokal, Groq, atau server sendiri."), d.translate("Atur AI"))
		})
		box(locales.Simulation(), func() {
			field(d.tools.user, locales.ViewerName())
			ui.Row().Style(s.Gap(8)).Children(func() {
				field(d.tools.message, locales.ChatMessage()).OnSubmit(d.gated(d.sendChat)).Style(s.Grow(1))
				ui.Button(locales.SendChat()).OnClick(d.gated(d.sendChat))
			})
			ui.Row().Style(s.Gap(8)).Children(func() {
				field(d.tools.gift, "Gift").Style(s.Grow(1))
				field(d.tools.amount, "Diamond").Style(s.Width(100))
				ui.Button(locales.SendGift()).OnClick(d.gated(func() {
					diamonds, err := strconv.Atoi(d.tools.amount.Peek())
					if err != nil || diamonds < 1 {
						diamonds = 1
					}
					d.simulate(map[string]any{"type": "gift", "giftName": d.tools.gift.Peek(), "diamonds": diamonds, "count": 1, "isFinal": true})
				}))
			})
		})
	})
	dialog(d.tools.showVoice, d.translate("Suara NPC"), func() {
		lang := d.voiceLang()
		options, names := []string{}, map[string]string{}
		for _, p := range d.state.Peek().VoiceCatalog.Presets {
			if p.Lang == lang {
				options = append(options, p.ID)
				names[p.ID] = p.Label
			}
		}
		ui.SelectNamed(d.tools.voice, options, func(v string) string { return names[v] })
		ui.Button(locales.Try()).OnClick(d.gated(func() {
			text := "Halo, ini suara NPC."
			if lang == "en" {
				text = "Hello, this is the NPC voice."
			}
			d.preview(d.tools.voice.Peek(), text)
		}))
		ui.Checkbox(d.tools.fallback, locales.FallbackVoice())
		ui.PrimaryButton(locales.SaveVoice()).OnClick(d.gated(func() {
			roles := map[string]string{}
			for _, role := range d.voiceRoles() {
				roles[role.ID] = d.tools.voice.Peek()
			}
			d.saveSettings(map[string]any{"voice": map[string]any{"lang": d.voiceLang(), "fallback": d.tools.fallback.Peek(), "roles": roles}})
		}))
	})
	dialog(d.tools.showAI, "AI", func() {
		d.aiSettings()
		ui.Button(locales.TestNow()).OnClick(d.gated(d.testAI))
		ui.Dynamic(func() {
			if reply := d.tools.reply.Get(); reply != "" {
				ui.Text(reply)
			}
		})
	})
}
