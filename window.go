// Location: window.go
package main

import (
	"embed"
	"log"
	"runtime"
	"strings"
	"time"

	"rolive/internal/native"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

//go:embed resources/sprite.svg resources/qris.png sdk/RLogo.png core/plans.json
var nativeFiles embed.FS

func openMain(base string) {
	// Di Android app dikunci portrait; hanya game yang boleh diputar.
	mygo.SetOrientations(mygo.OrientationPortrait)
	var open func(path string)
	open = func(path string) {
		url := path
		if strings.HasPrefix(path, "/") {
			url = base + path
		}
		switch {
		case strings.HasPrefix(url, base+"/games/"):
			openPage(base, url, mygo.WindowOptions{Width: 450, Height: 800}, open)
		case strings.HasPrefix(url, "https://"):
			go func() {
				if err := mygo.Shell.OpenExternal(url); err != nil {
					log.Println(err)
				}
			}()
		}
	}
	read := func(name string) []byte {
		data, err := nativeFiles.ReadFile(name)
		if err != nil {
			log.Fatal(err)
		}
		return data
	}
	assets := native.Assets{Auth: authJSON, Sprite: read("resources/sprite.svg"), Logo: read("sdk/RLogo.png"),
		Plans: read("core/plans.json"), QRIS: read("resources/qris.png")}
	hooks := &native.Hooks{}
	win := mygo.NewWindow(mygo.WindowOptions{
		TitleBarStyle: mygo.TitleBarHidden, TitleBarHeight: 56,
		Title: "RoLive", Width: 1100, Height: 760, MinWidth: 900, MinHeight: 560,
		Content: ui.View(native.Dashboard(base, assets, open, hooks)),
	})
	mainWindow.Store(win)
	closing := false
	win.OnClose(func(e *mygo.CloseEvent) {
		if closing || hooks.Close == nil {
			return
		}
		if !hooks.Close() {
			return
		}
		closing = true
		e.PreventDefault()
		time.AfterFunc(1200*time.Millisecond, win.Destroy)
	})
	win.OnClosed(func() { mygo.App.Quit() })
}

func openPage(base, url string, opts mygo.WindowOptions, open func(string)) *mygo.Window {
	opts.URL = url
	// Di Android game ditumpuk di atas app, lengkap dengan bar dan tombol kembali.
	push := runtime.GOOS == "android"
	if push {
		opts.Title, opts.Hidden = "RoLive", true
	}
	opts.Page = mygo.PageOptions{Autoplay: mygo.AutoplayAllow, TrustedOrigins: []string{base}}
	win := mygo.NewWindow(opts)
	guard(base, win.Page(), open)
	if main := mainWindow.Load(); push && main != nil {
		mygo.SetOrientations(mygo.OrientationAny)
		win.OnClosed(func() { mygo.SetOrientations(mygo.OrientationPortrait) })
		main.Push(win)
	}
	return win
}

func guard(base string, page *mygo.Page, open func(string)) {
	page.OnWillNavigate(func(e *mygo.NavigateEvent) {
		if !strings.HasPrefix(e.URL, base+"/") {
			e.PreventDefault()
		}
	})
	page.SetWindowOpenHandler(func(req mygo.WindowOpenRequest) *mygo.WindowOptions {
		open(req.URL)
		return nil
	})
}
