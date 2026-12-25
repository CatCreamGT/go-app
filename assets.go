// Location: assets.go
package main

import (
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"

	"rolive/internal/games"
	"rolive/internal/license"
	"rolive/internal/server"
	"rolive/internal/settings"
	"rolive/internal/tiktok"

	"github.com/egoist/mygo"
)

// UI dan manifest game, diisi oleh copy-ui.js.
//
//go:embed all:web
var embedded embed.FS

// Alamat Supabase (kunci anon memang publik) dan kunci publik lisensi.
//
//go:embed core/auth.json
var authJSON []byte

//go:embed core/license.pub
var publicKey []byte

// newHandler merakit semua modul.
func newHandler(baseURL string, upd server.Updater) http.Handler {
	web, err := fs.Sub(embedded, "web")
	if err != nil {
		log.Fatal(err)
	}
	var auth struct{ URL, AnonKey string }
	if err := json.Unmarshal(authJSON, &auth); err != nil {
		log.Fatal(err)
	}
	lic := license.NewStore(license.Config{File: license.DefaultFile(),
		URL: auth.URL, AnonKey: auth.AnonKey, PublicKey: publicKey})
	lic.Start()
	set := settings.NewStore(settings.DefaultFile())
	return server.New(server.Config{
		BaseURL:  baseURL,
		Updater:  upd,
		Version:  mygo.App.Version(),
		AuthURL:  auth.URL,
		Web:      web,
		Games:    games.NewStore(web),
		Settings: set,
		License:  lic,
		Live:     tiktok.New(tiktok.NewDialer(set.SignKey)),
	})
}
