// Location: window.go
package main

import (
	"embed"
	"html"
	"log"
	"runtime"
	"strings"
	"time"

	"rolive/internal/native"
	"rolive/internal/native/gamemenu"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

//go:embed resources/sprite.svg resources/qris.png sdk/RLogo.png core/plans.json
var nativeFiles embed.FS

func openMain(base string) {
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
		Title: "RoLive", Width: 1100, Height: 680, MinWidth: 900, MinHeight: 560,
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
	push := runtime.GOOS == "android"
	if push {
		opts.Title = "RoLive"
	}
	opts.Page = mygo.PageOptions{Autoplay: mygo.AutoplayAllow, TrustedOrigins: []string{base}}
	setup := func(page *mygo.Page) {
		guard(base, page, open)
		showLoadError(page, url)
	}
	if push {
		return gamemenu.Open(url, opts, setup)
	}
	win := mygo.NewWindow(opts)
	setup(win.Page())
	return win
}

// showLoadError mengganti halaman error bawaan WebView.
func showLoadError(page *mygo.Page, url string) {
	page.OnDidFailLoad(func(e *mygo.LoadError) {
		log.Println("gagal memuat halaman:", e.URL, e.Description)
		page.LoadHTML(`<!doctype html>
<meta name="viewport" content="width=device-width,initial-scale=1">
<body style="margin:0;height:100vh;display:flex;flex-direction:column;align-items:center;justify-content:center;background:#111;color:#eee;font-family:sans-serif;text-align:center">
<h3>Game belum bisa dibuka</h3>
<p>Coba lagi sebentar.</p>
<a href="`+html.EscapeString(url)+`" style="color:#fff;background:#e5484d;padding:12px 24px;border-radius:8px;text-decoration:none">Coba lagi</a>
</body>`, "")
	})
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
