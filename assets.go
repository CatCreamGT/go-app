package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"

	"rolive/internal/games"
	"rolive/internal/license"
	"rolive/internal/server"
	"rolive/internal/settings"
	"rolive/internal/tiktok"
)

// UI dan manifest game, diisi oleh copy-ui.js.
//
//go:embed all:web
var embedded embed.FS

// newHandler merakit semua modul.
func newHandler(baseURL string) http.Handler {
	web, err := fs.Sub(embedded, "web")
	if err != nil {
		log.Fatal(err)
	}
	return server.New(server.Config{
		BaseURL:  baseURL,
		Web:      web,
		Games:    games.NewStore(web),
		Settings: settings.NewStore(settings.DefaultFile()),
		License:  license.NewStore(license.DefaultMarker()),
		Live:     tiktok.New(tiktok.Dial),
	})
}
