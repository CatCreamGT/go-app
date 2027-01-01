//go:build !android

// Location: internal/native/view_shell_desktop.go
package native

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"rolive/internal/native/kit"
)

const sidebarBreakpoint = 1000

const (
	barPad    = 5
	barButton = 28
)

func (d *dashboard) shell() {
	root := ui.Row()
	size := root.Size()
	ui.Watch(func() bool {
		width := size.Get().Width
		return width > 0 && width < sidebarBreakpoint
	}, func(narrow, _ bool) { d.collapsed.Set(narrow) })
	root.Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch),
		kit.Paint(func(p kit.Palette) s.Attr { return s.Of(s.Background(p.BG), s.TextColor(p.Text)) })).Children(func() {
		d.sidebar()
		ui.Column().Style(s.Grow(1), s.Align(s.Stretch)).Children(func() {
			d.topbar()
			d.pages()
		})
	})
}

func (d *dashboard) homePage() {
	ui.ScrollView().Style(s.Grow(1), s.Padding(28), s.Gap(16)).Children(func() {
		d.header()
		d.stats()
		d.games()
		d.activity()
	})
}

// dialogFrame: di desktop panel itu sendiri yang jadi kartu dialog.
func dialogFrame(_, panel ui.Element, look []s.Attr, body func()) {
	panel.Style(look...)
	panel.Children(body)
}

// closeTop: jarak tombol × dari atas dialog.
const closeTop = 10

func (d *dashboard) arcadePage() { d.arcade() }

// dialogPlace: di desktop dialog tetap di tengah.
func dialogPlace(_, _ ui.Element) {}
