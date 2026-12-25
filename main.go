//go:build !preview

package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"sync/atomic"

	"rolive/internal/server"

	"github.com/egoist/mygo"
)

var mainWindow atomic.Pointer[mygo.Window]

func main() {
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	mygo.App.OnSecondInstance(func([]string, string) {
		if win := mainWindow.Load(); win != nil {
			if win.IsMinimized() {
				win.Restore()
			}
			win.Focus()
		}
	})
	ln, err := listen(17999)
	if err != nil {
		log.Fatal(err)
	}
	addr := ln.Addr().String()
	base := "http://" + addr
	upd := &updater{state: server.UpdateState{Status: "idle"}}
	handler := newHandler(base, upd)
	go func() { log.Fatal(http.Serve(ln, server.Guard(addr, handler))) }()

	mygo.App.WhenReady(func() {
		openMain(base)
		upd.Check()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func listen(first int) (ln net.Listener, err error) {
	for port := first; port <= first+20; port++ {
		if ln, err = net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port)); err == nil {
			return ln, nil
		}
	}
	return nil, err
}
