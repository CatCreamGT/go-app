// Location: internal/native/page_common.go
package native

import (
	"rolive/internal/native/icons"
	"rolive/internal/native/kit"

	"rolive/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (d *dashboard) gamePage(body func()) {
	ui.ScrollView().Style(s.Grow(1), s.Padding(24, 28, 40), s.Gap(20), s.Align(s.Stretch)).Children(func() {
		page := d.current.Peek()
		title, note := page, ""
		switch page {
		case "Game":
			title, note = "Berita game", "Game baru, peta, penyesuaian, dan perbaikan."
		case "Suara & Tes":
			title, note = "Text-to-Speech", "Atur suara dan AI untuk live kamu."
		case "Preferensi":
			title, note = "Pengaturan umum", "Kelola akun TikTok dan tampilan aplikasi kamu"
		case "Arcade":
			title, note = "Game", "Mini game web ringan yang jalan di jendelanya sendiri."
		}
		ui.Dynamic(func() {
			d.state.Get() // follow the language
			kit.PageHead(d.translate(title), d.translate(note))
		})
		body()
	})
}

func (d *dashboard) cardTitle(icon, text string) {
	ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
		d.icons.Show(icon)
		ui.Text(text).Style(kit.Title)
	})
}

func (d *dashboard) soon(title string) {
	ui.ScrollView().Style(s.Grow(1), s.Padding(24, 28, 40), s.Align(s.Stretch)).Children(func() {
		ui.Column().Style(kit.Card, s.MinHeight(320), s.Shrink(0), s.Gap(10), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			d.badge("spark", 48, s.Of(kit.GradientFill(), s.TextColor(s.Hex("#ffffff"))), icons.White)
			ui.Text(d.translate(title)).Style(s.FontSize(26), s.FontWeight(s.Bold))
			ui.Text(locales.ComingSoon()).Style(kit.Muted())
		})
	})
}
