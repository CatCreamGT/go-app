// Location: window.go
package main

import (
	"embed"
	"html"
	"log"
	"runtime"
	"strconv"
	"strings"
	"time"

	"rolive/internal/native"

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
	push := runtime.GOOS == "android"
	if push {
		opts.Title = "RoLive"
	}
	opts.Page = mygo.PageOptions{Autoplay: mygo.AutoplayAllow, TrustedOrigins: []string{base}}
	win := mygo.NewWindow(opts)
	guard(base, win.Page(), open)
	showLoadError(win, url)
	if push {
		addBackButton(base, win)
	}
	return win
}

// showLoadError mengganti halaman error bawaan WebView.
func showLoadError(win *mygo.Window, url string) {
	win.Page().OnDidFailLoad(func(e *mygo.LoadError) {
		log.Println("gagal memuat halaman:", e.URL, e.Description)
		win.Page().LoadHTML(`<!doctype html>
<meta name="viewport" content="width=device-width,initial-scale=1">
<body style="margin:0;height:100vh;display:flex;flex-direction:column;align-items:center;justify-content:center;background:#111;color:#eee;font-family:sans-serif;text-align:center">
<h3>Game belum bisa dibuka</h3>
<p>Coba lagi sebentar.</p>
<a href="`+html.EscapeString(url)+`" style="color:#fff;background:#e5484d;padding:12px 24px;border-radius:8px;text-decoration:none">Coba lagi</a>
</body>`, "")
	})
}

// addBackButton memasang tombol bulat di kiri atas, pengganti bar Android.
func addBackButton(base string, win *mygo.Window) {
	mygo.SetOrientations(mygo.OrientationAny)
	win.OnClosed(func() { mygo.SetOrientations(mygo.OrientationPortrait) })

	exit := base + "/__close"
	win.Page().OnWillNavigate(func(e *mygo.NavigateEvent) {
		if e.URL == exit {
			e.PreventDefault()
			win.Hide()
			win.Close()
		}
	})
	win.Page().OnDOMReady(func() {
		go win.Page().Eval(`(()=>{
  const a=document.createElement('a');
  a.href=` + strconv.Quote(exit) + `;
  a.textContent='‹';
  a.style.cssText='position:fixed;z-index:2147483647;left:12px;top:calc(env(safe-area-inset-top,0px) + 12px);width:40px;height:40px;border-radius:50%;background:rgba(0,0,0,.45);color:#fff;font:28px/36px sans-serif;text-align:center;text-decoration:none';
  document.body.appendChild(a);
})()`)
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
