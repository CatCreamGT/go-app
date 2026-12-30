// Package gamemenu membuka game di WebView dengan menu native di atasnya.
package gamemenu

import (
	"log"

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
	})
	b.Style(s.Position(s.Absolute), s.Left(14), s.Top(12), s.Width(44), s.Height(44), s.Radius(22),
		s.Align(s.Center), s.Justify(s.Center), s.Background(s.RGBA(18, 18, 21, 0.7)),
		s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.1)))
	b.Children(func() { icons.Set{}.Sized("rolive", 24, icons.White) })
}

func card() s.Attr {
	return kit.Paint(func(p kit.Palette) s.Attr {
		return s.Of(s.Background(p.Card.Alpha(0.72)), s.BorderColor(s.RGBA(255, 255, 255, 0.1)), s.BorderWidth(1), s.TextColor(p.Text), s.Radius(14))
	})
}

func button(icon, label string, primary bool, action func()) {
	b := ui.ButtonBase().Label(label).OnClick(action)
	b.Style(s.Grow(1), s.Height(48), s.Gap(8), s.Align(s.Center), s.Justify(s.Center), s.FontWeight(s.Bold), card())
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

func row(children func()) {
	ui.Row().Style(s.Gap(10), s.Shrink(0)).Children(children)
}

func (m *menu) menuPanel(backdrop, panel ui.Element) {
	backdrop.Style(s.Align(s.Stretch), s.Justify(s.Stretch), s.Padding(16), s.Background(s.RGBA(0, 0, 0, 0.4)))
	panel.Style(s.Grow(1), s.Gap(10), s.Align(s.Stretch), s.Background(s.RGBA(0, 0, 0, 0)), s.BorderWidth(0), s.Padding(0))

	row(func() {
		button("pad", locales.MenuGame(), !m.help.Get(), func() { m.help.Set(false) })
		button("chat", locales.MenuHelp(), m.help.Get(), func() { m.help.Set(true) })
	})
	ui.Column().Style(s.Grow(1), s.Padding(16), card()).Children(func() {
		if m.help.Get() {
			ui.Text(locales.MenuHelpText())
		} else {
			ui.Text(m.title.Get())
		}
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
	panel.Style(s.Width(360), s.Padding(20), s.Gap(12), s.Align(s.Stretch), card())

	ui.Text(locales.MenuLeaveTitle()).Style(s.FontWeight(s.Bold))
	ui.Text(locales.MenuLeaveAsk()).Style(kit.Muted())
	row(func() {
		button("logout", locales.MenuLeave(), true, func() {
			m.win.Hide()
			m.win.Close()
		})
		button("next", locales.MenuCancel(), false, func() { m.leave.Set(false) })
	})
}
