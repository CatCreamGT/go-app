// Location: internal/native/sidebar.go
package native

import (
	"fmt"
	"rolive/locales"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type navItem struct {
	icon, label string
	page        string
	lock        bool
	chevron     *ui.Signal[bool]
	badge       string
}

func muted() s.Attr { return paint(func(p palette) s.Attr { return s.TextColor(p.muted) }) }

func (d *dashboard) item(n navItem, action func()) {
	b := ui.Button("").Label(n.label).OnClick(func() {
		action()
		if n.chevron == nil {
			d.drawer.Set(false)
		}
	})
	b.Style(ghost, s.Width(s.Fill), s.Height(38), s.Padding(0, 14, 0, 0), s.Gap(12), s.Justify(s.Start),
		paint(func(p palette) s.Attr {
			if n.page != "" && d.current.Get() == n.page {
				return s.Background(p.accentBg)
			}
			return s.Of(s.Hover(s.Background(p.card)))
		}))
	b.Children(func() {
		active := n.page != "" && d.current.Get() == n.page
		ui.Box().Style(s.Width(3), s.Height(22), s.Radius(2), paint(func(p palette) s.Attr {
			if active {
				return s.Background(p.accent)
			}
			return s.Of()
		}))
		d.icons.show(n.icon)
		if d.collapsed.Get() {
			return
		}
		ui.Text(n.label).Style(s.Grow(1))
		if active {
			ui.Box().Style(s.Width(7), s.Height(7), s.Radius(99), paint(func(p palette) s.Attr { return s.Background(p.accent) }))
		}
		if n.badge != "" {
			ui.Dynamic(func() {
				if count := d.unread(strings.TrimPrefix(n.badge, "*")); count > 0 {
					ui.Text(fmt.Sprint(min(count, 99))).Style(s.FontSize(11), s.Padding(1, 7), s.Radius(99),
						s.Background(s.Hex("#ef4444")), s.TextColor(s.Hex("#ffffff")))
				}
			})
		}
		if n.lock {
			d.icons.show("lock")
		}
		if n.chevron != nil {
			ui.Dynamic(func() {
				if n.chevron.Get() {
					d.icons.show("chevup")
				} else {
					d.icons.show("chev")
				}
			})
		}
	})
}

func (d *dashboard) group(icon, label string, open *ui.Signal[bool], children func()) {
	d.item(navItem{icon: icon, label: label, chevron: open}, func() { open.Set(!open.Peek()) })
	ui.Dynamic(func() {
		if !open.Get() || d.collapsed.Get() {
			return
		}
		ui.Row().Style(s.Align(s.Stretch), s.Padding(0, 0, 0, 22), s.Shrink(0)).Children(func() {
			ui.Box().Style(s.Width(1), paint(func(p palette) s.Attr { return s.Background(p.line) }))
			ui.Column().Style(s.Grow(1), s.Padding(0, 0, 0, 6), s.Gap(2), muted()).Children(children)
		})
	})
}

func divider() {
	ui.Box().Style(s.Height(1), s.Shrink(0), s.Margin(6, 0), paint(func(p palette) s.Attr { return s.Background(p.line) }))
}

func (d *dashboard) boxed(icon, label string, style s.Attr, action func()) {
	b := ui.Button("").Label(label).OnClick(action)
	b.Style(s.Width(s.Fill), s.Height(42), s.Shrink(0), s.Padding(0, 12), s.Gap(10), s.Radius(10), s.BorderWidth(1), style)
	b.Children(func() {
		d.icons.show(icon)
		if !d.collapsed.Get() {
			ui.Text(label).Style(s.FontSize(13), s.FontWeight(s.Bold))
		}
	})
}

func (d *dashboard) web(icon, label, page string) {
	d.item(navItem{icon: icon, label: label, page: page}, d.gated(func() { d.openPage(page) }))
}

func (d *dashboard) sidebar() {
	ui.Column().DragWindow().Style(s.Shrink(0), s.Padding(10, 8), s.Gap(2),
		s.Dynamic(func() s.Attr {
			if d.collapsed.Get() {
				return s.Width(68)
			}
			return s.Width(240)
		}),
		paint(func(p palette) s.Attr { return s.Background(p.panel) })).Children(func() {
		ui.Dynamic(func() {
			narrow := d.collapsed.Get()
			ui.Row().Style(s.Align(s.Center), s.Gap(10), s.Padding(0, 8, 10, 8)).Children(func() {
				ui.Image(d.logo).Fit(ui.Contain).Style(s.Width(32), s.Height(32))
				if !narrow {
					ui.Text("RoLive.app").Style(title, s.Grow(1))
					d.toggleButton()
				}
			})
			if narrow {
				d.toggleButton()
			}
			ui.ScrollView().Style(s.Grow(1), s.Gap(2)).Children(func() {
				d.item(navItem{icon: "grid", label: locales.Home(), page: "Dashboard"}, d.home)
				d.group("spark", locales.WhatsNew(), d.newsOpen, func() {
					d.web("win", "App", "App")
					d.item(navItem{icon: "pad", label: locales.Game(), page: "Game", badge: "game-"}, d.gated(d.openNews))
				})
				if !narrow {
					ui.Text(locales.Tools()).Style(s.FontSize(12), s.Padding(10, 14, 4, 14), muted())
				}
				d.group("pad", locales.Game(), d.gamesOpen, func() {
					ui.Dynamic(func() {
						locked := !d.state.Get().License.Active
						for _, x := range [][2]string{{"pick", "Minecraft"}, {"blocks", "Roblox"}, {"user", "Arcade"}, {"mon", "Steam"}} {
							d.item(navItem{icon: x[0], label: x[1], page: x[1], lock: locked}, func() { d.openPage(x[1]) })
						}
					})
				})
				d.item(navItem{icon: "zap", label: locales.Actions(), page: "Aksi & Event"}, d.gated(func() { d.openPage("Aksi & Event") }))
				d.item(navItem{icon: "bell", label: "Alert", page: "Alert", badge: "*"}, d.gated(d.openAlerts))
				if !narrow {
					ui.Text("Audio").Style(s.FontSize(12), s.Padding(10, 14, 4, 14), muted())
				}
				d.item(navItem{icon: "live", label: "Text To Speech", page: "Suara & Tes"}, d.gated(d.openTools))
			})
			divider()
			d.item(navItem{icon: "gear", label: locales.Preferences(), page: "Preferensi"}, d.gated(d.openSettings))
			d.web("card", locales.MyPlan(), "Paketku")
			d.web("dev", locales.Devices(), "Perangkat")
			d.boxed("gift", locales.Invite(), paint(func(p palette) s.Attr {
				return s.Of(s.Background(p.accentBg), s.BorderColor(p.accent), s.BorderStyle(s.Dashed))
			}), d.gated(func() { d.openPage("Undangan") }))
			d.updateButton()
		})
	})
}

func (d *dashboard) toggleButton() {
	b := ui.Button("").Label(locales.Collapse()).OnClick(func() { d.collapsed.Set(!d.collapsed.Peek()) })
	b.Style(ghost, s.Padding(8))
	b.Children(func() { d.icons.show("panel") })
}

func (d *dashboard) updateButton() {
	ui.Dynamic(func() {
		u := d.update.Get()
		version := "v" + d.state.Get().Version
		label := version
		switch u.Status {
		case "checking":
			label = locales.Checking()
		case "downloading":
			label = locales.Downloading(fmt.Sprint(u.Percent))
		case "ready":
			label = locales.Install(u.Version)
		case "latest":
			label = locales.Latest(version)
		case "error":
			label = locales.UpdateFailed()
		case "unsupported":
			label = locales.UpdateUnsupported(version)
		}
		path := "/api/update/check"
		if u.Status == "ready" {
			path = "/api/update/install"
		}
		look := paint(func(p palette) s.Attr {
			return s.Of(s.Background(p.accentBg), s.BorderColor(p.accentBg), s.TextColor(p.accent))
		})
		if u.Status == "ready" {
			label = locales.NewVersion()
			look = s.Of(s.Background(s.Hex("#16a34a").Alpha(0.15)), s.BorderColor(s.Hex("#16a34a")), s.TextColor(s.Hex("#22c55e")))
		}
		d.boxed("sync", label, look, d.gated(func() {
			if u.Status != "checking" && u.Status != "downloading" {
				d.installing = path == "/api/update/install"
				d.send(path)
			}
		}))
	})
}
