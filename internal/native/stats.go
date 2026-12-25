// Location: internal/native/stats.go
package native

import (
	"fmt"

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

func (d *dashboard) stats() {
	ui.Dynamic(func() {
		tk := d.tiktok.Get()
		detail := tk.Detail
		if detail == "" && tk.Username != "" {
			detail = "@" + tk.Username
		} else if detail == "" {
			detail = locales.NotConnected()
		}
		ui.Row().Style(s.Gap(12)).Children(func() {
			for i, stat := range [][3]string{
				{locales.TiktokStatus(), stateLabel(tk.State), detail},
				{"Viewers", fmt.Sprint(tk.Viewers), locales.Watching()},
				{"Likes", fmt.Sprint(d.likes.Get()), locales.SessionTotal()},
			} {
				ui.Column().Style(card, s.Grow(1)).Children(func() {
					ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
						d.badge([]string{"link", "users", "spark"}[i], 34, paint(func(p palette) s.Attr {
							return s.Of(s.Background(p.accentBg), s.TextColor(p.accent))
						}))
						ui.Text(stat[0]).Style(muted())
					})
					ui.Text(stat[1]).Style(s.FontSize(24), s.FontWeight(s.Bold))
					ui.Text(stat[2]).Style(muted())
				})
			}
		})
	})
}
