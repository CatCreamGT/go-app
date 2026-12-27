//go:build android

// Location: internal/native/view_dialog_android.go
package native

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// dialogFrame menampilkan popup di atas latar. Panel menutupi seluruh layar,
// jadi ketukan di luar kartu tidak menutup dialog; hanya tombol ×.
func dialogFrame(backdrop, panel ui.Element, look []s.Attr, body func()) {
	backdrop.Style(s.Align(s.Stretch), s.Justify(s.Start), s.Padding(0))
	panel.Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Padding(72, 16, 16, 16))
	panel.Children(func() {
		ui.Column().Style(look...).Children(body)
	})
}

// closeTop menaruh tombol × di bawah status bar.
const closeTop = 48

// dialogPlace membuat dialog satu layar penuh, jadi tidak ada area luar
// yang bisa menutupnya. Menutup hanya lewat tombol ×.
func dialogPlace(backdrop, panel ui.Element) {
	backdrop.Style(s.Align(s.Stretch), s.Justify(s.Start), s.Padding(0))
	panel.Style(s.Width(s.Fill), s.MaxWidth(s.Fill), s.Height(s.Fill), s.Radius(0), s.BorderWidth(0), s.Padding(48, 20, 20, 20))
}
