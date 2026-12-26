// Location: internal/native/kit/style.go
package kit

import s "github.com/egoist/mygo/style"

var (
	Card = s.Of(s.Padding(20), s.Gap(8), s.Radius(12), s.BorderWidth(1),
		Paint(func(p Palette) s.Attr { return s.Of(s.Background(p.Card), s.BorderColor(p.Line)) }))
	Title = s.Of(s.FontSize(16), s.FontWeight(s.Bold))
	Ghost = s.Of(s.BorderWidth(0), s.Radius(8), s.Background(s.RGB(0, 0, 0).Alpha(0)))
)

func Muted() s.Attr { return Paint(func(p Palette) s.Attr { return s.TextColor(p.Muted) }) }
