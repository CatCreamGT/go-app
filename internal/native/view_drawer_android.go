//go:build android

// Location: internal/native/view_drawer_android.go
package native

import (
	"fmt"
	"rolive/internal/native/icons"
	"rolive/internal/native/kit"
	"strings"

	"rolive/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// drawerDialog: menu geser; profil di atas, versi di bawah.
func (d *dashboard) drawerDialog() {
	safe := d.ctx.SafeArea()
	ui.DialogBase(d.drawer, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Align(s.Start), s.Justify(s.Start), s.Background(s.RGBA(0, 0, 0, 0.6)))
		panel.Style(s.Width(280), s.Height(s.Fill), s.Align(s.Stretch), s.Gap(4),
			s.Dynamic(func() s.Attr { return s.Padding(safe.Get().Top+8, 8, safe.Get().Bottom+8, 8) }),
			kit.Paint(func(p kit.Palette) s.Attr { return s.Of(s.Background(p.Panel), s.TextColor(p.Text)) }))
		d.drawerProfile()
		kit.Divider()
		ui.ScrollView().Style(s.Grow(1), s.Height(0), s.Gap(2), s.Align(s.Stretch)).Children(func() { ui.Dynamic(d.drawerMenu) })
		ui.Dynamic(d.drawerFooter)
	})
}

// drawerProfile: ketuk profil untuk membuka dropdown paket dan keluar.
func (d *dashboard) drawerProfile() {
	ui.Dynamic(func() {
		license := d.state.Get().License
		if !license.SignedIn || license.Email == "" {
			kit.Button(locales.SignIn(), true, func() {
				d.drawer.Set(false)
				d.login.open.Set(true)
			})
			return
		}
		name, _, _ := strings.Cut(license.Email, "@")
		open := d.accountOpen.Get()
		head := ui.Button("").Label(name).OnClick(func() { d.accountOpen.Set(!d.accountOpen.Peek()) })
		head.Style(kit.Ghost, s.Shrink(0), s.Padding(8), s.Justify(s.Start))
		head.Children(func() {
			ui.Row().Style(s.Grow(1), s.Gap(10), s.Align(s.Center)).Children(func() {
				avatar(name, 44)
				ui.Column().Style(s.Grow(1), s.Width(0)).Children(func() {
					ui.Text(name).Style(s.FontWeight(s.Bold))
					ui.Text(license.Email).Style(s.FontSize(12), kit.Muted())
				})
				d.icons.Show("chev")
			})
		})
		if !open {
			return
		}
		label, hint := locales.Subscribe(), locales.UnlockAll()
		if days := d.daysLeft(); license.Active && days > 0 {
			label, hint = locales.SubscriptionActive(), locales.DaysLeft(fmt.Sprint(days))
		}
		sub := ui.Button("").Label(label).OnClick(func() {
			d.drawer.Set(false)
			d.subscribe()
		})
		sub.Style(kit.Ghost, s.Shrink(0), s.Height(44), s.Padding(0, 12), s.Justify(s.Start),
			kit.Paint(func(p kit.Palette) s.Attr { return s.Of(s.Background(p.AccentBG), s.TextColor(p.Accent)) }))
		sub.Children(func() {
			ui.Row().Style(s.Grow(1), s.Gap(10), s.Align(s.Center)).Children(func() {
				d.icons.Show("spark", icons.Accent)
				ui.Text(label).Style(s.FontWeight(s.Bold), s.Grow(1))
				ui.Text(hint).Style(s.FontSize(12), kit.Muted())
			})
		})
		out := ui.Button("").Label(locales.SignOut()).OnClick(func() {
			d.accountOpen.Set(false)
			d.logout()
		})
		out.Style(kit.Ghost, s.Shrink(0), s.Height(42), s.Padding(0, 12), s.Justify(s.Start), s.TextColor(s.Hex("#ef4444")))
		out.Children(func() {
			ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
				d.icons.Show("logout")
				ui.Text(locales.SignOut())
			})
		})
	})
}

// drawerMenu sama dengan sidebar desktop, termasuk grup dropdown.
func (d *dashboard) drawerMenu() {
	d.item(navItem{icon: "grid", label: locales.Home(), page: "Dashboard"}, d.home)
	d.group("spark", locales.WhatsNew(), d.newsOpen, func() {
		d.web("win", "App", "App")
		d.item(navItem{icon: "pad", label: locales.Game(), page: "Game", badge: "game-"}, d.gated(d.openNews))
	})
	section(locales.Tools())
	d.group("pad", locales.Game(), d.gamesOpen, func() {
		ui.Dynamic(func() {
			locked := !d.state.Get().License.Active
			for _, x := range [][2]string{{"pick", "Minecraft"}, {"blocks", "Roblox"}, {"user", "Arcade"}, {"mon", "Steam"}} {
				d.item(navItem{icon: x[0], label: x[1], page: x[1], lock: locked}, func() { d.openPage(x[1]) })
			}
		})
	})
	d.item(navItem{icon: "zap", label: locales.Actions(), page: "Aksi & Event"}, d.gated(func() { d.openPage("Aksi & Event") }))
	d.item(navItem{icon: "bell", label: "Alert", page: "Alert"}, d.gated(d.openAlerts))
	section("Audio")
	d.item(navItem{icon: "tts", label: "Text To Speech", page: "Suara & Tes"}, d.gated(d.openTools))
}

func (d *dashboard) drawerFooter() {
	kit.Divider()
	d.web("card", locales.MyPlan(), "Paketku")
	d.web("dev", locales.Devices(), "Perangkat")
	d.boxed("gift", locales.Invite(), kit.Paint(func(p kit.Palette) s.Attr {
		return s.Of(s.Background(p.AccentBG), s.BorderColor(p.Accent), s.BorderStyle(s.Dashed))
	}), d.gated(func() {
		d.drawer.Set(false)
		d.openPage("Undangan")
	}))
	d.updateButton()
}
