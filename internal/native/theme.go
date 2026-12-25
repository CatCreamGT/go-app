// Location: internal/native/theme.go
package native

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type palette struct{ bg, panel, card, line, text, muted, accent, accentBg s.Color }

var (
	darkPalette  = palette{s.Hex("#07090d"), s.Hex("#0c1017"), s.Hex("#0f141c"), s.Hex("#1b2330"), s.Hex("#eef2f8"), s.Hex("#7f8a9c"), s.Hex("#3ea6ff"), s.Hex("#0f2237")}
	lightPalette = palette{s.Hex("#f3f6fa"), s.Hex("#ffffff"), s.Hex("#ffffff"), s.Hex("#dde4ee"), s.Hex("#121a26"), s.Hex("#617085"), s.Hex("#1a73d9"), s.Hex("#e3effd")}
	isDark       = ui.NewSignal(true)
	grad         = ui.LinearGradient{Angle: 135, Stops: []ui.GradientStop{{Color: s.Hex("#2a8cff"), At: 0}, {Color: s.Hex("#18c6f0"), At: 1}}}
)

func colors() palette {
	if isDark.Get() {
		return darkPalette
	}
	return lightPalette
}

func paint(pick func(p palette) s.Attr) s.Attr {
	return s.Dynamic(func() s.Attr { return pick(colors()) })
}
