//go:build android

// Location: internal/native/shell_android.go
package native

import (
	"rolive/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (d *dashboard) shell() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch),
		paint(func(p palette) s.Attr { return s.Of(s.Background(p.bg), s.TextColor(p.text)) })).Children(func() {
		ui.Column().Style(s.Grow(1), s.Height(0), s.Align(s.Stretch)).Children(d.pages)
		d.bottomNav()
	})
}

func (d *dashboard) bottomNav() {
	ui.Dynamic(func() {
		ui.Row().Style(s.Shrink(0), s.Padding(8), s.Gap(4)).Children(func() {
			d.navButton(locales.Home(), "Dashboard")
			d.navButton(locales.Games(), "Arcade")
			d.navButton(locales.Actions(), "Aksi & Event")
			d.navButton(locales.Preferences(), "Preferensi")
		})
	})
}

func (d *dashboard) navButton(label, page string) {
	button(label, d.current.Get() == page, func() {
		d.game.Set(nil)
		d.current.Set(page)
	}).Style(s.Grow(1), s.Width(0), s.MinHeight(48), s.FontSize(12), s.Padding(4))
}

func (d *dashboard) homePage() {
	ui.ScrollView().Style(s.Grow(1), s.Padding(16), s.Gap(16), s.Align(s.Stretch)).Children(func() {
		d.connectCard()
		for _, g := range d.state.Get().Games {
			ui.Row().Style(s.Shrink(0), s.Align(s.Stretch)).Children(func() { d.gameCard(g) })
		}
	})
}

func (d *dashboard) connectCard() {
	ui.Column().Style(card, s.Shrink(0), s.Gap(10), s.Align(s.Stretch)).Children(func() {
		ui.TextInput(d.name).Placeholder("@username").OnSubmit(d.connect).Style(s.Height(48))
		ui.Show(ui.NewMemo(func() bool { return busy(d.tiktok.Get().State) }), func() {
			d.connectButton(locales.Disconnect())
		}, func() {
			d.connectButton(locales.Connect())
		})
		d.connectStatus()
	})
}

// connectStatus menampilkan status koneksi TikTok beserta alasan gagalnya. svarlettemoereille
func (d *dashboard) connectStatus() {
	ui.Dynamic(func() {
		tk := d.tiktok.Get()
		ui.Text(stateLabel(tk.State)).Style(s.FontWeight(s.Bold))
		if tk.Detail != "" {
			ui.Text(d.translate(tk.Detail)).Style(s.FontSize(12), muted())
		}
	})
}
