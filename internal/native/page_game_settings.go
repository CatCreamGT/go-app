// Location: internal/native/page_game_settings.go
package native

import (
	"fmt"
	"maps"
	"rolive/internal/gifts"
	"rolive/internal/native/giftart"
	"rolive/internal/native/icons"
	"rolive/internal/native/kit"
	"strconv"

	"rolive/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type gameForm struct {
	id    string
	texts map[string]*ui.Signal[string]
	bools map[string]*ui.Signal[bool]
}

func (d *dashboard) gameSettings(g Game, form *gameForm) {
	values := func() map[string]any {
		out := map[string]any{}
		for _, def := range g.Settings {
			key := "set." + def.ID
			switch def.Type {
			case "boolean":
				out[def.ID] = form.bools[key].Get()
			case "number":
				if n, err := strconv.ParseFloat(form.texts[key].Get(), 64); err == nil {
					out[def.ID] = n
				} else {
					out[def.ID] = def.Default
				}
			default:
				out[def.ID] = form.texts[key].Get()
			}
		}
		return out
	}
	ui.Column().Style(kit.Card, s.Shrink(0), s.Gap(10), s.Align(s.Stretch)).Children(func() {
		d.cardTitle("gear", locales.GameSettings())
		ui.Row().Style(s.Gap(14), s.Wrap(true), s.Align(s.Start)).Children(func() {
			for _, def := range g.Settings {
				key := "set." + def.ID
				if def.Type == "boolean" {
					continue
				}
				ui.Column().Style(s.Width(220), s.Grow(1), s.Gap(4), s.Align(s.Stretch)).Children(func() {
					ui.Text(d.text(def.Label, def.LabelEn)).Style(s.FontSize(12), kit.Muted())
					if def.Type == "select" {
						options, names := []string{}, map[string]string{}
						for _, o := range def.Options {
							options = append(options, o.Value)
							names[o.Value] = d.text(o.Label, o.LabelEn)
						}
						ui.SelectNamed(form.texts[key], options, func(v string) string { return names[v] })
					} else {
						field(form.texts[key], "")
					}
					if def.Hint != "" {
						ui.Text(d.text(def.Hint, def.HintEn)).Style(s.FontSize(12), kit.Muted())
					}
				})
			}
		})
		for _, def := range g.Settings {
			if def.Type == "boolean" {
				kit.Divider()
				ui.Switch(form.bools["set."+def.ID], d.text(def.Label, def.LabelEn))
			}
		}
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			kit.Button(locales.SaveSettingsBtn(), true, d.gated(func() {
				d.saveSettings(map[string]any{"gameSettings": map[string]any{g.ID: values()}})
			}))
			kit.Button(locales.Restore(), false, d.gated(func() {
				for _, def := range g.Settings {
					key := "set." + def.ID
					if def.Type == "boolean" {
						form.bools[key].Set(def.Default == true)
					} else {
						form.texts[key].Set(fmt.Sprint(def.Default))
					}
				}
			}))
			ui.Dynamic(func() {
				saved := maps.Clone(d.state.Get().Settings.GameSettings[g.ID])
				for _, def := range g.Settings {
					base, ok := saved[def.ID]
					if !ok {
						base = def.Default
					}
					if fmt.Sprint(values()[def.ID]) != fmt.Sprint(base) {
						ui.Text(locales.Unsaved()).Style(s.FontSize(12), s.TextColor(s.Hex("#f59e0b")))
						return
					}
				}
			})
		})
		ui.Text(locales.SettingsNote()).Style(s.FontSize(11), kit.Muted())
	})
}

func (d *dashboard) gameGifts(g Game, form *gameForm) {
	ui.Column().Style(kit.Card, s.Shrink(0), s.Gap(10), s.Align(s.Stretch)).Children(func() {
		d.cardTitle("gift", locales.ActionsGifts())
		for i, a := range g.Actions {
			if i > 0 {
				kit.Divider()
			}
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Dynamic(func() { giftart.Show(form.texts["gift."+a.ID].Get(), 32) })
				ui.Text(d.text(a.Label, a.LabelEn)).Style(s.Grow(1))
				d.giftSlot(form.texts["gift."+a.ID])
				field(form.texts["min."+a.ID], "diamond").Style(s.Width(90))
				ui.Switch(form.bools["on."+a.ID], "")
			})
		}
		ui.Row().Children(func() {
			kit.Button(locales.SaveGifts(), true, d.gated(func() {
				mapping := maps.Clone(d.state.Peek().Settings.Mapping)
				if mapping == nil {
					mapping = map[string]map[string]GiftRow{}
				}
				rows := map[string]GiftRow{}
				for _, a := range g.Actions {
					least, _ := strconv.Atoi(form.texts["min."+a.ID].Peek())
					rows[a.ID] = GiftRow{Gift: form.texts["gift."+a.ID].Peek(), MinDiamonds: least, Enabled: form.bools["on."+a.ID].Peek()}
				}
				mapping[g.ID] = rows
				d.saveSettings(map[string]any{"mapping": mapping})
			}))
		})
	})
}

func (d *dashboard) giftSlot(value *ui.Signal[string]) {
	ui.Dynamic(func() {
		name := value.Get()
		ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
			b := ui.ButtonBase().Label(d.translate("Pilih hadiah")).OnClick(func() {
				d.openGiftDialog(name, func(g gifts.Entry) { value.Set(g.Name) })
			})
			b.Style(s.Width(170), s.Padding(10, 12), s.Gap(8), s.Radius(8), s.BorderWidth(1), s.Align(s.Center),
				kit.Paint(func(p kit.Palette) s.Attr { return s.BorderColor(p.Line) }))
			b.Children(func() {
				text := name
				if text == "" {
					text = d.translate("Pilih hadiah")
				}
				ui.Text(shortGift(text)).Style(s.Grow(1), s.FontSize(13), s.FontWeight(s.Bold))
				d.icons.Sized("edit", 16, icons.Accent)
			})
			ui.Row().Style(s.Width(30), s.Justify(s.Center)).Children(func() {
				if name != "" {
					ui.Button("✕").Label(locales.Close()).OnClick(func() { value.Set("") }).Style(kit.Ghost, s.Padding(4, 8))
				}
			})
		})
	})
}
