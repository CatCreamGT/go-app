// Location: internal/native/header.go
package native

import (
	"rolive/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (d *dashboard) header() {
	defer divider()
	ui.Row().Style(s.Align(s.Start), s.Shrink(0)).Children(func() {
		ui.Column().Style(s.Gap(4), s.Grow(1)).Children(func() {
			ui.Text("Dashboard").Style(s.FontSize(26), s.FontWeight(s.Bold))
			ui.Text(locales.Subtitle()).Style(muted())
		})
		ui.Row().Style(s.Gap(6), s.Align(s.Center), s.Padding(5, 10), s.Radius(6), s.FontSize(12), s.FontWeight(s.Bold),
			paint(func(p palette) s.Attr { return s.Of(s.Background(p.accentBg), s.TextColor(p.accent)) })).Children(func() {
			d.icons.show("link")
			ui.Text(locales.Unlimited())
		})
	})
}

func (d *dashboard) badge(icon string, size float32, style s.Attr) {
	ui.Row().Style(s.Width(size), s.Height(size), s.Shrink(0), s.Radius(10), s.Align(s.Center), s.Justify(s.Center), style).Children(func() {
		d.icons.show(icon)
	})
}
