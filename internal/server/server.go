// Package server menyajikan UI React dan API yang dipakainya.
package server

import (
	"io/fs"
	"net/http"
	"path"
	"strings"

	"rolive/internal/ai"
	"rolive/internal/games"
	"rolive/internal/license"
	"rolive/internal/settings"
	"rolive/internal/tiktok"
	"rolive/internal/tts"
)

type Config struct {
	Web      fs.FS
	Games    *games.Store
	Settings *settings.Store
	License  *license.Store
	Live     *tiktok.Source
	// BaseURL adalah alamat server lokal untuk game dan overlay.
	BaseURL string
	Updater Updater
	// Version ditampilkan di lobby.
	Version string
	// AuthURL adalah alamat Supabase yang boleh dihubungi lobby.
	AuthURL string
}

type server struct {
	Config
	files http.Handler
	hub   hub
	tts   *tts.Engine
	ai    *ai.Client
}

func New(cfg Config) http.Handler {
	s := &server{Config: cfg, files: http.FileServer(http.FS(cfg.Web)), tts: tts.New()}
	s.hub.clients = map[*client]bool{}
	s.ai = ai.New(func() ai.Config {
		p, m, e, k := cfg.Settings.AIConfig()
		return ai.Config{Provider: p, Model: m, Endpoint: e, APIKey: k}
	})
	if cfg.Live != nil {
		cfg.Live.OnEvent = s.dispatch
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ws", s.ws)
	mux.HandleFunc("GET /games/", s.gameFiles)
	s.routes(mux)
	mux.HandleFunc("/", s.static)
	return mux
}

func (s *server) static(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; "+
		"style-src 'self' 'unsafe-inline'; img-src 'self' data: https:; media-src 'self' data:; "+
		"connect-src 'self' "+s.AuthURL+" "+strings.Replace(s.BaseURL, "http://", "ws://", 1)+"; "+
		"object-src 'none'; base-uri 'none'; frame-ancestors 'self'")
	p := r.URL.Path
	// Halaman utama disajikan langsung, tanpa redirect.
	if p == "/" || p == "/app" || p == "/app/" {
		index, err := fs.ReadFile(s.Web, "app/index.html")
		if err != nil {
			http.Error(w, "UI belum di-build: jalankan node copy-ui.js", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(index)
		return
	}
	if strings.HasPrefix(p, "/api/") {
		fail(w, http.StatusBadRequest, "Belum ada di versi Go")
		return
	}
	r.URL.Path = path.Clean(p)
	if strings.HasPrefix(r.URL.Path+"/", "/games/") {
		http.NotFound(w, r)
		return
	}
	s.files.ServeHTTP(w, r)
}
