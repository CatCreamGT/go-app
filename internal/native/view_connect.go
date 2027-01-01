// Location: internal/native/view_connect.go
package native

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"rolive/internal/native/icons"
	"rolive/internal/native/kit"
	"rolive/locales"
)

// connectToggle: tombol Hubungkan, atau Putuskan selagi tersambung.
func (d *dashboard) connectToggle() {
	ui.Show(ui.NewMemo(func() bool { return busy(d.tiktok.Get().State) }), func() {
		d.connectButton(locales.Disconnect())
	}, func() {
		d.connectButton(locales.Connect())
	})
}

func (d *dashboard) connectButton(label string, click ...func()) {
	action := d.connect
	if len(click) > 0 {
		action = click[0]
	}
	b := ui.Button("").Label(label).OnClick(action)
	b.Style(s.Height(barButton), s.Padding(0, 16), s.Gap(8), s.Radius(8), s.BorderWidth(0), s.TextColor(kit.White), kit.GradientFill())
	b.Children(func() {
		d.icons.Show("live", icons.White)
		ui.Text(label).Style(s.FontWeight(s.Bold))
	})
}
