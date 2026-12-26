// Location: internal/native/kit/widgets.go
package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// button is the React ".btn", blue when primary.
func Button(label string, primary bool, action func()) ui.Element {
	b := ui.Button(label).OnClick(action)
	b.Style(s.Padding(9, 16), s.Radius(8), s.BorderWidth(1), s.FontWeight(s.Semibold))
	if primary {
		b.Style(GradientFill(), s.TextColor(s.Hex("#ffffff")), s.BorderColor(s.RGB(0, 0, 0).Alpha(0)))
	} else {
		b.Style(Paint(func(p Palette) s.Attr {
			return s.Of(s.Background(p.Card), s.BorderColor(p.Line), s.TextColor(p.Text))
		}))
	}
	return b
}

// pageHead is the title of a page with the line under it.
func PageHead(title, note string) {
	ui.Column().Style(s.Shrink(0), s.Gap(6), s.Align(s.Stretch)).Children(func() {
		ui.Text(title).Style(s.FontSize(26), s.FontWeight(s.Bold))
		if note != "" {
			ui.Text(note).Style(Muted())
		}
		ui.Box().Style(s.Height(1), s.Shrink(0), s.Margin(14, 0, 0, 0),
			Paint(func(p Palette) s.Attr { return s.Background(p.Line) }))
	})
}

func Divider() {
	ui.Box().Style(s.Height(1), s.Shrink(0), s.Margin(6, 0), Paint(func(p Palette) s.Attr { return s.Background(p.Line) }))
}
