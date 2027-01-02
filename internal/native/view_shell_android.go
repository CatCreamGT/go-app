//go:build android

// Location: internal/native/view_shell_android.go
package native

import (
	"rolive/internal/native/icons"
	"rolive/internal/native/kit"

	"rolive/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	barPad    = 8
	barButton = 34
)

func (d *dashboard) shell() {
	d.drawerDialog()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch),
		kit.Paint(func(p kit.Palette) s.Attr { return s.Of(s.Background(p.BG), s.TextColor(p.Text)) })).Children(func() {
		d.mobileHeader()
		ui.Column().Style(s.Grow(1), s.Height(0), s.Align(s.Stretch)).Children(d.pages)
		d.bottomNav()
	})
}

// mobileHeader: menu, judul, status, tema, dan bahasa.
func (d *dashboard) mobileHeader() {
	ui.Row().Style(s.Height(56), s.Shrink(0), s.Align(s.Center), s.Gap(8), s.Padding(0, 12)).Children(func() {
		d.glyphButton("menu", 22).Label("Menu").OnClick(func() { d.drawer.Set(true) }).Style(kit.Ghost, s.FontSize(22), s.Padding(8))
		ui.Row().Style(s.Grow(1), s.Align(s.Center), s.Gap(1)).Children(func() {
			ui.Image(d.logo).Fit(ui.Contain).Style(s.Width(28), s.Height(28))
			ui.Text("oLive").Style(kit.Title)
		})
		ui.Dynamic(func() {
			ui.Text("● "+stateLabel(d.tiktok.Get().State)).Style(s.FontSize(12), kit.Muted())
		})
		d.themeButton()
		d.bellButton()
		d.languageMenu()
	})
}

func (d *dashboard) bottomNav() {
	ui.Dynamic(func() {
		ui.Row().Style(s.Shrink(0), s.Padding(4), s.Gap(4),
			kit.Paint(func(p kit.Palette) s.Attr { return s.Background(p.Panel) })).Children(func() {
			d.navButton("grid", locales.Home(), "Dashboard")
			d.navButton("pad", locales.FavoriteGames(), "Favorit")
			d.navButton("zap", locales.Actions(), "Aksi & Event")
			d.navButton("gear", locales.Preferences(), "Preferensi")
		})
	})
}

func (d *dashboard) navButton(icon, label, page string) {
	active := d.current.Get() == page
	b := ui.Button("").Label(label).OnClick(func() {
		d.game.Set(nil)
		d.current.Set(page)
	})
	b.Style(kit.Ghost, s.Grow(1), s.Width(0), s.MinHeight(52), s.Padding(4), s.Justify(s.Center),
		kit.Paint(func(p kit.Palette) s.Attr {
			if active {
				return s.TextColor(p.Accent)
			}
			return s.TextColor(p.Muted)
		}))
	b.Children(func() {
		ui.Column().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
			if active {
				d.icons.Show(icon, icons.Accent)
			} else {
				d.icons.Show(icon, icons.Muted)
			}
			ui.Text(label).Style(s.FontSize(11))
		})
	})
}

// section: judul kelompok menu seperti di desktop.
func section(text string) {
	ui.Text(text).Style(s.Shrink(0), s.FontSize(12), s.Padding(10, 14, 4, 14), kit.Muted())
}

// pageTitle: judul halaman dengan garis bawah seperti desktop.
func pageTitle(text string) {
	ui.Column().Style(s.Shrink(0), s.Gap(8), s.Align(s.Stretch)).Children(func() {
		ui.Text(text).Style(s.FontSize(22), s.FontWeight(s.Bold))
		kit.Divider()
	})
}
