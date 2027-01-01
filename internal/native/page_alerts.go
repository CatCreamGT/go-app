package native

import (
	"rolive/internal/native/kit"
	"slices"
	"strconv"
	"time"

	"rolive/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (d *dashboard) markRead() {
	notes := slices.Clone(d.notes.Peek())
	changed := false
	for i := range notes {
		changed = changed || !notes[i].Read
		notes[i].Read = true
	}
	if changed {
		d.notes.Set(notes)
		d.saveUI(map[string]any{"notes": notes})
	}
}

// bellButton: tombol lonceng di header, membuka daftar notifikasi.
func (d *dashboard) bellButton() {
	button := ui.Button("").Label(locales.Notification()).OnClick(func() {
		d.bellOpen.Set(!d.bellOpen.Peek())
		d.markRead()
	})
	button.Style(kit.Ghost, s.Padding(barPad), s.Gap(4))
	button.Children(func() {
		d.icons.Show("bell")
		ui.Dynamic(func() {
			if n := d.unread(""); n > 0 {
				ui.Text(strconv.Itoa(n)).Style(s.FontSize(10), s.Padding(1, 5), s.Radius(99), s.TextColor(kit.White), kit.GradientFill())
			}
		})
	})
	ui.Popover(button, d.bellOpen, func(panel ui.Element) {
		panel.Style(s.Width(320), s.Padding(12), s.Gap(8), s.Radius(12), s.Align(s.Stretch))
		ui.Row().Style(s.Align(s.Center), s.Shrink(0)).Children(func() {
			ui.Text(locales.Notification()).Style(kit.Title, s.Grow(1))
			ui.Button(locales.ClearAll()).OnClick(func() {
				d.notes.Set([]Note{})
				d.saveUI(map[string]any{"notes": []Note{}})
			})
		})
		ui.ScrollView().Style(s.Height(360), s.Gap(8), s.Align(s.Stretch)).Children(d.noteList)
	})
}

func (d *dashboard) noteList() {
	ui.Dynamic(func() {
		notes := d.notes.Get()
		if len(notes) == 0 {
			ui.Text(locales.NoNotes()).Style(kit.Muted())
			return
		}
		for _, n := range notes {
			ui.Column().Style(kit.Card, s.Shrink(0), s.Gap(6)).Children(func() {
				ui.Text(n.Title).Style(s.FontWeight(s.Bold))
				if n.Text != "" {
					ui.Text(n.Text).Style(s.FontSize(13), kit.Muted())
				}
				ui.Text(time.UnixMilli(n.Time).Format("02/01/2006 15.04")).Style(s.FontSize(11), kit.Muted())
			})
		}
	})
}
