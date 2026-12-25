// Location: assets.go
package main

import (
	"embed"
	"encoding/json"
	"log"
	"net/http"

	"rolive/internal/games"
	"rolive/internal/license"
	"rolive/internal/server"
	"rolive/internal/settings"
	"rolive/internal/tiktok"

	"github.com/egoist/mygo"
)

// Game dan SDK yang disajikan server lokal.
//
//go:embed all:games all:sdk
var embedded embed.FS

// Alamat Supabase (kunci anon memang publik) dan kunci publik lisensi.
//
//go:embed core/auth.json
var authJSON []byte

//go:embed core/license.pub
var publicKey []byte

// newHandler merakit semua modul.
func newHandler(baseURL string, upd server.Updater) http.Handler {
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
		Version:  appVersion(),
		Web:      embedded,
		Games:    games.NewStore(embedded),
		Settings: set,
		License:  lic,
		Live:     tiktok.New(tiktok.NewDialer(set.SignKey)),
	})
}

//go:embed mygo.json
var appConfig []byte

func appVersion() string {
	if v := mygo.App.Version(); v != "" {
		return v
	}
	var config struct{ Version string }
	_ = json.Unmarshal(appConfig, &config)
	return config.Version
}
