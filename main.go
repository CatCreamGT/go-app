//go:build !preview

package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"sync/atomic"

	"rolive/internal/server"

	"github.com/egoist/mygo"
)

// Jendela utama, dibaca saat app dibuka untuk kedua kalinya.
var mainWindow atomic.Pointer[mygo.Window]

func main() {
	if !mygo.App.RequestSingleInstanceLock() {
		return // instance pertama yang akan tampil
	}
	mygo.App.OnSecondInstance(func([]string, string) {
		if win := mainWindow.Load(); win != nil {
			if win.IsMinimized() {
				win.Restore()
			}
			win.Focus()
		}
	})

	// Server lokal untuk jendela aplikasi, jendela game, dan overlay OBS.
	ln, err := listen(17999)
	if err != nil {
		log.Fatal(err)
	}
	addr := ln.Addr().String()
	base := "http://" + addr
	handler := newHandler(base)
	go func() { log.Fatal(http.Serve(ln, server.Guard(addr, handler))) }()

	mygo.App.WhenReady(func() { openMain(base) })
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func openMain(base string) {
	win := mygo.NewWindow(mygo.WindowOptions{
		Title: "RoLive (percobaan Go)", URL: base + "/app/",
		Width: 1100, Height: 760, MinWidth: 720, MinHeight: 520,
		// Bar judul bawaan disembunyikan; tombol jendela menyatu dengan UI.
		TitleBarStyle: mygo.TitleBarHidden, TitleBarHeight: 48,
		// WebView2 hanya membaca opsi autoplay dari jendela pertama.
		Page: mygo.PageOptions{Autoplay: mygo.AutoplayAllow, TrustedOrigins: []string{base}},
	})
	mainWindow.Store(win)
	// Jendela utama tidak boleh pindah ke situs lain.
	win.Page().OnWillNavigate(func(e *mygo.NavigateEvent) {
		if !strings.HasPrefix(e.URL, base+"/") {
			e.PreventDefault()
		}
	})
	// Game terbuka di jendela sendiri; tautan lain ke browser.
	win.Page().SetWindowOpenHandler(func(req mygo.WindowOpenRequest) *mygo.WindowOptions {
		if strings.HasPrefix(req.URL, base+"/games/") {
			return &mygo.WindowOptions{
				Width: 450, Height: 800,
			}
		}
		if strings.HasPrefix(req.URL, "https://") {
			go func() {
				if err := mygo.Shell.OpenExternal(req.URL); err != nil {
					log.Println(err)
				}
			}()
		}
		return nil
	})
	// Menutup jendela utama ikut menutup jendela game.
	win.OnClosed(func() { mygo.App.Quit() })
}

// listen mencoba port first dan 20 port sesudahnya.
func listen(first int) (ln net.Listener, err error) {
	for port := first; port <= first+20; port++ {
		if ln, err = net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port)); err == nil {
			return ln, nil
		}
	}
	return nil, err
}
