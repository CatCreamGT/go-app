// Location: internal/native/style.go
package native

import s "github.com/egoist/mygo/style"

var (
	card = s.Of(s.Padding(20), s.Gap(8), s.Radius(12), s.BorderWidth(1),
		paint(func(p palette) s.Attr { return s.Of(s.Background(p.card), s.BorderColor(p.line)) }))
	title = s.Of(s.FontSize(16), s.FontWeight(s.Bold))
	ghost = s.Of(s.BorderWidth(0), s.Radius(8), s.Background(s.RGB(0, 0, 0).Alpha(0)))
)
