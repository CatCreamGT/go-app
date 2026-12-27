// Location: internal/native/view_header.go
package native

import (
	"rolive/internal/native/icons"
	"rolive/internal/native/kit"
	"rolive/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (d *dashboard) header() {
	defer kit.Divider()
	ui.Row().Style(s.Align(s.Start), s.Shrink(0)).Children(func() {
		ui.Column().Style(s.Gap(4), s.Grow(1)).Children(func() {
			ui.Text("Dashboard").Style(s.FontSize(26), s.FontWeight(s.Bold))
			ui.Text(locales.Subtitle()).Style(kit.Muted())
		})
		ui.Row().Style(s.Gap(6), s.Align(s.Center), s.Padding(5, 10), s.Radius(6), s.FontSize(12), s.FontWeight(s.Bold),
			kit.Paint(func(p kit.Palette) s.Attr { return s.Of(s.Background(p.AccentBG), s.TextColor(p.Accent)) })).Children(func() {
			d.icons.Show("link", icons.Accent)
			ui.Text(locales.Unlimited())
		})
	})
}

func (d *dashboard) badge(icon string, size float32, style s.Attr, color ...icons.Color) {
	if len(color) == 0 {
		color = []icons.Color{icons.Accent}
	}
	ui.Row().Style(s.Width(size), s.Height(size), s.Shrink(0), s.Radius(10), s.Align(s.Center), s.Justify(s.Center), style).Children(func() {
		d.icons.Show(icon, color...)
	})
}
