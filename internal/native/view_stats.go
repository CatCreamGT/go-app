// Location: internal/native/view_stats.go
package native

import (
	"fmt"
	"rolive/internal/native/kit"

	"rolive/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func stateLabel(state string) string {
	switch state {
	case "live":
		return "Live"
	case "connecting":
		return locales.Connecting()
	case "reconnecting":
		return locales.Reconnecting()
	case "error":
		return locales.Failed()
	}
	return locales.Offline()
}

type stat struct{ icon, label, value, note string }

// statItems dipakai dashboard desktop dan home Android.
func (d *dashboard) statItems() [3]stat {
	tk := d.tiktok.Get()
	detail := tk.Detail
	if detail == "" && tk.Username != "" {
		detail = "@" + tk.Username
	} else if detail == "" {
		detail = locales.NotConnected()
	}
	return [3]stat{
		{"tiktok", locales.TiktokStatus(), stateLabel(tk.State), detail},
		{"users", "Viewers", fmt.Sprint(tk.Viewers), locales.Watching()},
		{"heart", "Likes", fmt.Sprint(d.likes.Get()), locales.SessionTotal()},
	}
}

func (d *dashboard) statCard(item stat, style ...s.Attr) {
	ui.Column().Style(kit.Card, s.Of(style...)).Children(func() {
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			d.badge(item.icon, 34, kit.Paint(func(p kit.Palette) s.Attr {
				return s.Of(s.Background(p.AccentBG), s.TextColor(p.Accent))
			}))
			ui.Text(item.label).Style(kit.Muted())
		})
		ui.Text(item.value).Style(s.FontSize(24), s.FontWeight(s.Bold))
		ui.Text(item.note).Style(kit.Muted())
	})
}

func (d *dashboard) stats() {
	ui.Dynamic(func() {
		items := d.statItems()
		ui.Row().Style(s.Gap(12)).Children(func() {
			for _, item := range items {
				d.statCard(item, s.Grow(1))
			}
		})
	})
}
