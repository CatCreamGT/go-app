// Location: assets.go
package main

import (
	"embed"
	"encoding/json"
	"log"
	"net/http"

	"rolive/internal/games"
	"rolive/internal/license"
	"rolive/internal/remote"
	"rolive/internal/server"
	"rolive/internal/settings"
	"rolive/internal/tiktok"

	"github.com/egoist/mygo"
)

// SDK yang disajikan server lokal. Game diunduh dari backend.
//
//go:embed all:sdk
var embedded embed.FS

// Alamat Supabase (kunci anon memang publik) dan kunci publik lisensi.
//
//go:embed core/auth.json
var authJSON []byte

//go:embed core/license.pub
var publicKey []byte

//go:embed core/server.json
var serverJSON []byte

// newHandler merakit semua modul.
func newHandler(baseURL string, upd server.Updater) http.Handler {
	var auth struct{ URL, AnonKey string }
	if err := json.Unmarshal(authJSON, &auth); err != nil {
		log.Fatal(err)
	}
	var backend struct{ URL, PublicKey string }
	if err := json.Unmarshal(serverJSON, &backend); err != nil {
		log.Fatal(err)
	}
	lic := license.NewStore(license.Config{File: license.DefaultFile(),
		URL: auth.URL, AnonKey: auth.AnonKey, PublicKey: publicKey})
	lic.Start()
	set := settings.NewStore(settings.DefaultFile())
	files := remote.New(remote.Config{URL: backend.URL, PublicKey: backend.PublicKey,
		Token: lic.AccessToken}, embedded)
	return server.New(server.Config{
		BaseURL:  baseURL,
		Updater:  upd,
		Version:  appVersion(),
		Web:      files,
		Games:    games.NewStore(files),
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
