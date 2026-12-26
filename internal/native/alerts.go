package native

import (
	"rolive/internal/native/kit"
	"slices"
	"time"

	"rolive/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (d *dashboard) openAlerts() {
	d.current.Set("Alert")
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

func (d *dashboard) alerts() {
	d.gamePage(func() {
		ui.Row().Style(s.Align(s.Center), s.Shrink(0)).Children(func() {
			ui.Text(locales.Notification()).Style(kit.Title, s.Grow(1))
			ui.Button(locales.ClearAll()).OnClick(func() {
				d.notes.Set([]Note{})
				d.saveUI(map[string]any{"notes": []Note{}})
			})
		})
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
	})
}
