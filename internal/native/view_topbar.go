// Location: internal/native/view_topbar.go
package native

import (
	"rolive/internal/native/icons"
	"rolive/internal/native/kit"
	"rolive/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (d *dashboard) topbar() {
	bar := d.ctx.TitleBar()
	ui.Row().DragWindow().Style(s.Height(40), s.Shrink(0), s.Align(s.Center), s.Gap(10), headerLine(),
		s.Dynamic(func() s.Attr { return s.Padding(0, bar.Get().Right+10, 0, 16) })).Children(func() {
		ui.Dynamic(func() {
			label := "Offline"
			if d.tiktok.Get().State == "live" {
				label = "Live"
			}
			ui.Text("● "+label).Style(s.Padding(3, 10), s.FontSize(12), s.Radius(99), kit.Paint(func(p kit.Palette) s.Attr {
				return s.Of(s.Background(p.Card), s.TextColor(p.Muted))
			}))
		})
		ui.Dynamic(func() {
			d.state.Get()
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				if busy(d.tiktok.Get().State) {
					d.connectButton(locales.Disconnect())
					return
				}
				if !d.connectOpen.Get() {
					d.connectButton(d.translate("Hubungkan TikTok LIVE"), func() { d.connectOpen.Set(true) })
					return
				}
				ui.TextInput(d.name).Placeholder("@username").OnSubmit(d.connect).Style(s.Width(180), s.Height(30))
				d.connectButton(locales.Connect())
				d.glyphButton("close", 16).Label(locales.Close()).OnClick(func() { d.connectOpen.Set(false) }).Style(kit.Ghost, s.FontSize(20))
			})
		})
		ui.Box().Style(s.Grow(1))
		d.bellButton()
		d.themeButton()
		d.languageMenu()
		ui.Dynamic(func() {
			license := d.state.Get().License
			plan := locales.Subscribe()
			if license.Active {
				plan = locales.SubscriptionActive()
			}
			if d.expiring() {
				plan = locales.Renew()
			}
			ui.Button(plan).OnClick(func() {
				if license.Active && !d.expiring() {
					d.openPage("Paketku")
				} else {
					d.subscribe()
				}
			}).
				Style(s.BorderWidth(0), s.Radius(8), s.Padding(5, 12), s.FontSize(13), s.TextColor(kit.White), kit.GradientFill())
			d.account()
		})
	})
}

func headerLine() s.Attr {
	return s.Of(s.BorderWidth(0, 0, 1, 0), kit.Paint(func(p kit.Palette) s.Attr { return s.BorderColor(p.Line) }))
}

func (d *dashboard) languageMenu() {
	button := ui.Button("").Label(locales.Language()).OnClick(func() { d.langOpen.Set(!d.langOpen.Peek()) })
	button.Style(kit.Ghost, s.Padding(barPad))
	button.Children(func() {
		ui.Dynamic(func() {
			lang, _ := d.state.Get().Settings.Voice["lang"].(string)
			icons.Flag(lang)
		})
	})
	ui.Popover(button, d.langOpen, func(panel ui.Element) {
		panel.Style(s.Width(160), s.Padding(8), s.Gap(4), s.Radius(12))
		for _, item := range [][2]string{{"id", "Indonesia"}, {"en", "English"}} {
			choice := ui.Button("").Label(item[1]).OnClick(func() {
				d.langOpen.Set(false)
				d.setLang(item[0])
			})
			choice.Style(kit.Ghost, s.Width(s.Fill), s.Gap(10), s.Justify(s.Start))
			choice.Children(func() {
				icons.Flag(item[0])
				ui.Text(item[1])
			})
		}
	})
}

func (d *dashboard) themeButton() {
	theme := ui.Button("").Label(locales.ChangeTheme()).OnClick(func() { d.setDark(!kit.IsDark.Peek()) })
	theme.Style(kit.Ghost, s.Padding(barPad))
	theme.Children(func() {
		ui.Dynamic(func() {
			if kit.IsDark.Get() {
				d.icons.Show("sun")
			} else {
				d.icons.Show("moon")
			}
		})
	})
}
