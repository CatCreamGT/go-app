package native

import (
	"rolive/internal/native/icons"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// iconed mengisi tombol dengan ikon dan teks. Ikon "" berarti teks saja.
func (d *dashboard) iconed(b ui.Element, icon, label string, color ...icons.Color) ui.Element {
	b.Label(label).Style(s.Gap(8))
	b.Children(func() {
		if icon != "" {
			d.icons.Sized(icon, 16, color...)
		}
		ui.Text(label)
	})
	return b
}

// glyphButton adalah tombol yang isinya hanya ikon.
func (d *dashboard) glyphButton(icon string, size float32) ui.Element {
	b := ui.Button("")
	b.Children(func() { d.icons.Sized(icon, size) })
	return b
}
