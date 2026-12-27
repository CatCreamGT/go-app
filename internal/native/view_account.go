// Location: internal/native/view_account.go
package native

import (
	"fmt"
	"math"
	"rolive/internal/native/icons"
	"rolive/internal/native/kit"
	"strings"
	"time"

	"rolive/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func avatar(name string, size float32) {
	ui.Row().Style(s.Width(size), s.Height(size), s.Shrink(0), s.Radius(99), s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.Hex("#16a34a")), s.TextColor(s.Hex("#ffffff"))).Children(func() {
		ui.Text(strings.ToUpper(name[:1])).Style(s.FontSize(size/2), s.FontWeight(s.Bold))
	})
}

func (d *dashboard) account() {
	license := d.state.Get().License
	if !license.SignedIn || license.Email == "" {
		ui.Button(locales.SignIn()).OnClick(func() { d.login.open.Set(true) })
		return
	}
	name, _, _ := strings.Cut(license.Email, "@")
	open := d.accountOpen
	button := ui.Button("").Label(name).OnClick(func() { open.Set(!open.Peek()) })
	button.Style(s.Gap(8), s.Radius(8), s.Padding(5, 12, 5, 6))
	button.Children(func() {
		avatar(name, 28)
		ui.Text(name)
		d.icons.Show("chev")
	})
	ui.Popover(button, open, func(panel ui.Element) {
		panel.Style(s.Width(280), s.Padding(6), s.Gap(2), s.Radius(12), s.Align(s.Stretch),
			kit.Paint(func(p kit.Palette) s.Attr {
				return s.Of(s.Background(p.Card), s.BorderColor(p.Line), s.TextColor(p.Text))
			}))
		ui.Row().Style(s.Gap(10), s.Padding(10), s.Align(s.Center)).Children(func() {
			avatar(name, 36)
			ui.Column().Style(s.Grow(1)).Children(func() {
				ui.Text(name).Style(s.FontWeight(s.Bold))
				ui.Text(license.Email).Style(s.FontSize(12), kit.Muted())
			})
		})
		days := int(math.Ceil(time.Until(time.UnixMilli(license.ExpiresAt)).Hours() / 24))
		label, hint := locales.Subscribe(), locales.UnlockAll()
		if license.Active && days > 0 {
			label, hint = locales.SubscriptionActive(), locales.DaysLeft(fmt.Sprint(days))
		}
		sub := ui.Button("").Label(label).OnClick(func() {
			open.Set(false)
			d.subscribe()
		})
		sub.Style(kit.Ghost, s.Height(40), s.Padding(0, 12), s.Gap(10), s.Justify(s.Start),
			kit.Paint(func(p kit.Palette) s.Attr { return s.Of(s.Background(p.AccentBG), s.TextColor(p.Accent)) }))
		sub.Children(func() {
			d.icons.Show("spark", icons.Accent)
			ui.Text(label).Style(s.FontWeight(s.Bold), s.Grow(1))
			ui.Text(hint).Style(s.FontSize(12), kit.Muted())
		})
		kit.Divider()
		out := ui.Button("").Label(locales.SignOut()).OnClick(func() {
			open.Set(false)
			d.logout()
		})
		out.Style(kit.Ghost, s.Height(38), s.Padding(0, 12), s.Gap(10), s.Justify(s.Start), s.TextColor(s.Hex("#ef4444")))
		out.Children(func() {
			d.icons.Show("logout")
			ui.Text(locales.SignOut())
		})
	})
}
