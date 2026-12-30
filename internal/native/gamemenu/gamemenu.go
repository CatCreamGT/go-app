// Package gamemenu membuka game di WebView dengan menu native di atasnya.
package gamemenu

import (
	"log"
	"time"

	"rolive/internal/native/icons"
	"rolive/internal/native/kit"
	"rolive/locales"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type menu struct {
	win         *mygo.Window
	web         *ui.Signal[*mygo.WebView]
	open, leave *ui.Signal[bool]
	help        *ui.Signal[bool]
	title       *ui.Signal[string]
	info        *ui.Signal[*info]
	ctx         *ui.Context
	url         string
}

// Open membuat jendela game. setup dipanggil dengan halaman game untuk
// memasang penjaga navigasi dan halaman error.
func Open(url string, opts mygo.WindowOptions, setup func(*mygo.Page)) *mygo.Window {
	m := &menu{
		web:   ui.NewSignal[*mygo.WebView](nil),
		open:  ui.NewSignal(false),
		leave: ui.NewSignal(false),
		help:  ui.NewSignal(false),
		title: ui.NewSignal("RoLive"),
		info:  ui.NewSignal[*info](nil),
		url:   url,
	}
	page := opts.Page
	opts.URL, opts.Page = "", mygo.PageOptions{}
	opts.Content = ui.View(m.view)

	mygo.SetOrientations(mygo.OrientationAny)
	mygo.SystemBars.SetHidden(true)
	m.win = mygo.NewWindow(opts)
	m.win.OnClosed(func() {
		mygo.SystemBars.SetHidden(false)
		mygo.SetOrientations(mygo.OrientationPortrait)
	})

	web, err := m.win.NewWebView(mygo.WebViewOptions{URL: url, Page: page})
	if err != nil {
		log.Println("webview game:", err)
		m.win.Close()
		return m.win
	}
	setup(web.Page())
	web.Page().OnPageTitleUpdated(func(e *mygo.TitleEvent) { m.title.Set(e.Title) })
	web.Page().OnDOMReady(func() {
		go web.Page().Eval(`document.documentElement.classList.add('rolive-app')`)
	})
	m.web.Set(web)
	return m.win
}

func (m *menu) view() {
	m.ctx = ui.Current()
	// Tombol Back Android saat menu tertutup. Saat dialog terbuka, dialog
	// yang menutup dirinya sendiri.
	ui.Shortcut(0, ui.KeyBack, func() { m.leave.Set(true) })

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch), s.Background(s.RGB(0, 0, 0))).Children(func() {
		ui.Dynamic(func() {
			web := m.web.Get()
			if web == nil {
				return
			}
			ui.WebView(web).Style(s.Grow(1)).Children(m.logo)
		})
	})

	ui.DialogBase(m.open, m.menuPanel)
	ui.DialogBase(m.leave, m.leavePanel)
}

func (m *menu) logo() {
	b := ui.ButtonBase().Label(locales.MenuLabel()).OnClick(func() {
		m.help.Set(false)
		m.open.Set(true)
		m.refresh()
	})
	b.Style(s.Position(s.Absolute), s.Left(14), s.Top(12), s.Width(44), s.Height(44), s.Radius(22),
		s.Align(s.Center), s.Justify(s.Center), s.Background(s.RGBA(18, 18, 21, 0.7)),
		s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.1)))
	b.Children(func() { icons.Set{}.Sized("rolive", 24, icons.White) })
}

func fill() s.Attr {
	return kit.Paint(func(p kit.Palette) s.Attr {
		return s.Of(s.Background(p.Card.Alpha(0.72)), s.TextColor(p.Text))
	})
}

func card() s.Attr {
	return s.Of(fill(), s.BorderColor(s.RGBA(255, 255, 255, 0.1)), s.BorderWidth(1), s.Radius(14), s.FontSize(15))
}

func appear() s.Attr {
	return s.Of(
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 160 * time.Millisecond}, Opacity: true, Pose: true}),
		s.Enter(s.Opacity(0), s.Scale(1.02)),
	)
}

func button(icon, label string, primary bool, action func()) {
	b := ui.ButtonBase().Label(label).OnClick(action)
	b.Style(card(), s.Grow(1), s.MinHeight(48), s.Gap(8), s.Align(s.Center), s.Justify(s.Center), s.FontWeight(s.Bold))
	tint := icons.Text
	if primary {
		b.Style(kit.GradientFill(), s.TextColor(s.RGB(255, 255, 255)))
		tint = icons.White
	}
	b.Children(func() {
		icons.Set{}.Sized(icon, 22, tint)
		ui.Text(label)
	})
}

func (m *menu) tab(icon, label string, help bool) {
	b := ui.ButtonBase().Label(label).OnClick(func() { m.help.Set(help) })
	b.Style(s.Grow(1), s.Basis(0), s.Padding(13, 0), s.Gap(8), s.Align(s.Center), s.Justify(s.Center),
		s.FontWeight(s.Bold), s.BorderWidth(0, 0, 3, 0),
		s.Opacity(func() float32 {
			if m.help.Get() == help {
				return 1
			}
			return 0.6
		}),
		s.BorderColor(func() s.Color {
			if m.help.Get() == help {
				return s.Hex(kit.AccentOf(kit.AccentID.Get()).GradFrom)
			}
			return s.RGBA(0, 0, 0, 0)
		}))
	b.Children(func() {
		icons.Set{}.Sized(icon, 22, icons.Text)
		ui.Text(label)
	})
}

func row(children func()) {
	ui.Row().Style(s.Gap(10), s.Shrink(0), s.Align(s.Stretch)).Children(children)
}

func (m *menu) menuPanel(backdrop, panel ui.Element) {
	backdrop.Style(s.Align(s.Stretch), s.Justify(s.Stretch), s.Padding(16), s.Background(s.RGBA(0, 0, 0, 0.4)))
	panel.Style(s.Grow(1), s.Gap(10), s.Align(s.Stretch), s.Background(s.RGBA(0, 0, 0, 0)), s.BorderWidth(0), s.Padding(0), appear())

	ui.Row().Style(card(), s.Shrink(0), s.Overflow(s.Clip)).Children(func() {
		m.tab("pad", locales.MenuGame(), false)
		m.tab("chat", locales.MenuHelp(), true)
	})
	ui.Column().Style(card(), s.Grow(1), s.Basis(0), s.Padding(14), s.Gap(10), s.Align(s.Stretch), s.Overflow(s.Scroll), s.LineHeight(1.5)).Children(func() {
		ui.Dynamic(func() {
			if m.help.Get() {
				ui.Text(locales.MenuHelpText())
				return
			}
			m.gameTab()
		})
	})
	row(func() {
		button("sync", locales.MenuReload(), false, func() {
			m.open.Set(false)
			m.web.Peek().Page().Reload()
		})
		button("logout", locales.MenuLeave(), true, func() {
			m.open.Set(false)
			m.leave.Set(true)
		})
		button("next", locales.MenuResume(), false, func() { m.open.Set(false) })
	})
}

func (m *menu) leavePanel(backdrop, panel ui.Element) {
	backdrop.Style(s.Padding(16), s.Background(s.RGBA(0, 0, 0, 0.4)))
	panel.Style(card(), s.Width(360), s.MaxWidth(s.Fill), s.Padding(20), s.Gap(8), s.Align(s.Stretch), appear())

	ui.Text(locales.MenuLeaveTitle()).Style(s.FontWeight(s.Bold), s.TextAlign(s.Center))
	ui.Text(locales.MenuLeaveAsk()).Style(kit.Muted(), s.TextAlign(s.Center), s.Margin(0, 0, 12, 0))
	row(func() {
		button("logout", locales.MenuLeave(), true, func() {
			m.win.Hide()
			m.win.Close()
		})
		button("next", locales.MenuCancel(), false, func() { m.leave.Set(false) })
	})
}
