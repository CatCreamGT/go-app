//go:build !preview

package main

import (
	"fmt"
	"log"
	"net"
	"net/http"

	"rolive/internal/server"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

func main() {
	// Server lokal untuk game di browser dan overlay. Dipakai juga oleh
	// jendela aplikasi, supaya event dan pengaturannya sama.
	ln, err := listen(17999)
	if err != nil {
		log.Fatal(err)
	}
	addr := ln.Addr().String()
	handler := newHandler("http://" + addr)
	go func() { log.Fatal(http.Serve(ln, server.Guard(addr, handler))) }()

	err = wails.Run(&options.App{
		Title: "RoLive (percobaan Go)", Width: 1100, Height: 760, MinWidth: 720, MinHeight: 520,
		AssetServer: &assetserver.Options{Handler: handler},
	})
	if err != nil {
		log.Fatal(err)
	}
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
