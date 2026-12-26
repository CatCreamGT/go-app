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
)

func colors() palette {
	return paletteFor(isDark.Get(), accentID.Get())
}

func paint(pick func(p palette) s.Attr) s.Attr {
	return s.Dynamic(func() s.Attr { return pick(colors()) })
}
