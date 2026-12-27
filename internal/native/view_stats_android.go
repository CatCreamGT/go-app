//go:build android

// Location: internal/native/view_stats_android.go
package native

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// mobileStats: status selebar layar, viewers dan likes berdampingan.
func (d *dashboard) mobileStats() {
	ui.Dynamic(func() {
		items := d.statItems()
		ui.Column().Style(s.Shrink(0), s.Gap(8), s.Align(s.Stretch)).Children(func() {
			d.statCard(items[0])
			ui.Row().Style(s.Gap(8), s.Align(s.Stretch)).Children(func() {
				d.statCard(items[1], s.Grow(1), s.Width(0))
				d.statCard(items[2], s.Grow(1), s.Width(0))
			})
		})
	})
}
