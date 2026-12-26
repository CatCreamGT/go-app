// Location: internal/native/settings.go
package native

import (
	"rolive/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type settingsForm struct {
	provider, model, endpoint, apiKey, euler *ui.Signal[string]
}

func newSettingsForm() settingsForm {
	return settingsForm{ui.NewSignal("lokal"), ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")}
}

func (d *dashboard) openSettings() {
	ai := d.state.Peek().Settings.AI
	d.form.provider.Set(ai.Provider)
	d.form.model.Set(ai.Model)
	d.form.endpoint.Set(ai.Endpoint)
	d.form.apiKey.Set("")
	d.form.euler.Set("")
	d.current.Set("Preferensi")
}

func (d *dashboard) saveSettings(patch map[string]any) {
	go func() {
		err := d.client.Put("/api/settings", patch)
		if err == nil {
			d.load()
		}
		d.ctx.Post(func() {
			if err != nil {
				d.fail(err.Error())
				return
			}
			d.form.apiKey.Set("")
			d.form.euler.Set("")
			d.toast("", locales.Success(), locales.Saved())
		})
	}()
}

func field(value *ui.Signal[string], hint string) *ui.TextInputElement {
	input := ui.TextInput(value)
	input.Placeholder(hint).Style(s.Height(38), s.Shrink(0))
	return input
}

func (d *dashboard) settings() {
	d.gamePage(func() {
		d.tiktokAccountCard()
		d.eulerCard()
		d.lookSettings()
	})
}

func (d *dashboard) tiktokAccountCard() {
	ui.Column().Style(card, s.Shrink(0), s.Gap(10), s.Align(s.Stretch)).Children(func() {
		d.cardTitle("live", d.translate("Akun TikTok"))
		ui.Text(d.translate("Simpan username TikTok kamu. Kamu bisa terhubung ke live dari sini atau dari bar atas.")).Style(muted())
		ui.Text(d.translate("Username TikTok")).Style(s.FontWeight(s.Bold))
		ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.TextInput(d.name).Placeholder("@username").OnSubmit(d.connect).Style(s.Width(420), s.Shrink(1), s.Height(38))
			ui.Box().Style(s.Grow(1))
			ui.Show(ui.NewMemo(func() bool { return busy(d.tiktok.Get().State) }), func() {
				d.connectButton(locales.Disconnect())
			}, func() {
				d.connectButton(locales.Connect())
			})
		})
	})
}

func (d *dashboard) eulerCard() {
	ui.Column().Style(card, s.Shrink(0), s.Gap(10), s.Align(s.Stretch)).Children(func() {
		ui.Text("Euler Stream").Style(s.FontWeight(s.Bold))
		ui.Dynamic(func() {
			has := d.state.Get().Settings.Tiktok.HasSignApiKey
			hint := locales.ApiKeyOptional()
			if has {
				hint = locales.KeySaved()
			}
			field(d.form.euler, hint).Password(true)
			ui.Button(locales.SaveKey()).OnClick(d.gated(func() {
				if key := d.form.euler.Peek(); key != "" {
					d.saveSettings(map[string]any{"tiktok": map[string]any{"signApiKey": key}})
				}
			}))
			if has {
				ui.Button(locales.DeleteKey()).OnClick(d.gated(func() {
					d.saveSettings(map[string]any{"tiktok": map[string]any{"clearSignApiKey": true}})
				}))
			}
		})
	})
}

func (d *dashboard) aiSettings() {
	ui.Select(d.form.provider, []string{"lokal", "groq", "custom"})
	ui.Dynamic(func() {
		provider := d.form.provider.Get()
		if provider != "lokal" {
			field(d.form.model, "model")
		}
		if provider == "custom" {
			field(d.form.endpoint, "endpoint")
		}
		if provider != "lokal" {
			hint := "API key"
			if d.state.Get().Settings.AI.HasApiKey {
				hint = locales.KeySaved()
			}
			field(d.form.apiKey, hint).Password(true)
		}
	})
	ui.Button(locales.SaveAi()).OnClick(d.gated(func() {
		d.saveSettings(map[string]any{"ai": map[string]string{
			"provider": d.form.provider.Peek(), "model": d.form.model.Peek(),
			"endpoint": d.form.endpoint.Peek(), "apiKey": d.form.apiKey.Peek(),
		}})
	}))
}
