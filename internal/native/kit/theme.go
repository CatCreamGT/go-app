// Location: internal/native/kit/theme.go
package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Palette struct{ BG, Panel, Card, Line, Text, Muted, Accent, AccentBG s.Color }

var (
	DarkPalette  = Palette{s.Hex("#07090d"), s.Hex("#0c1017"), s.Hex("#0f141c"), s.Hex("#1b2330"), s.Hex("#eef2f8"), s.Hex("#7f8a9c"), s.Hex("#3ea6ff"), s.Hex("#0f2237")}
	LightPalette = Palette{s.Hex("#f3f6fa"), s.Hex("#ffffff"), s.Hex("#ffffff"), s.Hex("#dde4ee"), s.Hex("#121a26"), s.Hex("#617085"), s.Hex("#1a73d9"), s.Hex("#e3effd")}
	IsDark       = ui.NewSignal(true)
	AccentID     = ui.NewSignal("safir")
)

func Colors() Palette {
	return PaletteFor(IsDark.Get(), AccentID.Get())
}

func Paint(pick func(p Palette) s.Attr) s.Attr {
	return s.Dynamic(func() s.Attr { return pick(Colors()) })
}

type Accent struct {
	ID, Name         string
	Dark, Light      string // warna utama tiap tema
	DarkBG, LightBG  string // latar lembut tiap tema
	GradFrom, GradTo string
}

// Accents[0] adalah bawaan, dipakai juga oleh yang belum berlangganan.
var Accents = []Accent{
	{"safir", "Safir", "#3ea6ff", "#1a73d9", "#0f2237", "#e3effd", "#2a8cff", "#18c6f0"},
	{"aqua", "Aquamarine", "#14d1d1", "#0b8a8a", "#0a2a2c", "#def7f7", "#0eb5c4", "#22ddc8"},
	{"zamrud", "Zamrud", "#10c48f", "#08805c", "#0a2a21", "#def6ee", "#0aa678", "#2fd3a0"},
	{"hijau", "Hijau limau", "#35cc1f", "#23820f", "#132a0f", "#e6f7e2", "#27a815", "#5cd62b"},
	{"emas", "Emas", "#d9a11a", "#8f6800", "#2b220a", "#faf0d5", "#b07d00", "#dcaa1f"},
	{"amber", "Amber", "#ff8a1f", "#bd5700", "#301c0a", "#ffeeda", "#f26b00", "#ff9d2e"},
	{"merah", "Merah", "#ff5258", "#cc1f26", "#331216", "#fde4e5", "#e0242c", "#ff5a4d"},
	{"pink", "Merah muda", "#ff5c8d", "#cc2a5e", "#33121f", "#fde5ee", "#f0356f", "#ff6f9c"},
	{"fuchsia", "Fuchsia", "#ff45d3", "#b9159a", "#32102b", "#fde3f7", "#e01fbc", "#ff58c8"},
	{"ungu", "Ungu", "#a46bff", "#6b2fd6", "#211538", "#eee6fd", "#8040f0", "#b56bff"},
}

func AccentOf(id string) Accent {
	for _, a := range Accents {
		if a.ID == id {
			return a
		}
	}
	return Accents[0]
}

func PaletteFor(dark bool, id string) Palette {
	a := AccentOf(id)
	p, main, bg := LightPalette, a.Light, a.LightBG
	if dark {
		p, main, bg = DarkPalette, a.Dark, a.DarkBG
	}
	p.Accent, p.AccentBG = s.Hex(main), s.Hex(bg)
	return p
}

// gradientFill mewarnai tombol utama sesuai warna yang dipilih.
func GradientFill() s.Attr {
	return s.Dynamic(func() s.Attr {
		a := AccentOf(AccentID.Get())
		return ui.GradientFill(ui.LinearGradient{Angle: 135, Stops: []ui.GradientStop{
			{Color: s.Hex(a.GradFrom), At: 0}, {Color: s.Hex(a.GradTo), At: 1}}})
	})
}
