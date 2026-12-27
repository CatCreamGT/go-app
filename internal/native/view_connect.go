// Location: internal/native/view_connect.go
package native

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"rolive/internal/native/icons"
	"rolive/internal/native/kit"
)

func (d *dashboard) connectButton(label string, click ...func()) {
	action := d.connect
	if len(click) > 0 {
		action = click[0]
	}
	b := ui.Button("").Label(label).OnClick(action)
	b.Style(s.Height(34), s.Padding(0, 16), s.Gap(8), s.Radius(8), s.BorderWidth(0), s.TextColor(s.Hex("#ffffff")), kit.GradientFill())
	b.Children(func() {
		d.icons.Show("live", icons.White)
		ui.Text(label).Style(s.FontWeight(s.Bold))
	})
}
