package server

import (
	"encoding/json"
	"errors"
	"net/http"

	"rolive/internal/settings"
	"rolive/internal/tts"
)

// routes: satu baris per endpoint. Fitur baru ditambahkan di sini.
func (s *server) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/state", s.state)
	mux.HandleFunc("GET /api/live", s.live)
	mux.HandleFunc("POST /api/tts", s.speak)
	mux.HandleFunc("POST /api/tiktok/connect", s.connect)
	mux.HandleFunc("POST /api/tiktok/disconnect", s.disconnect)
	mux.HandleFunc("PUT /api/settings", s.saveSettings)
	mux.HandleFunc("POST /api/license/session", s.login)
	mux.HandleFunc("POST /api/license/logout", s.logout)
}

func (s *server) state(w http.ResponseWriter, _ *http.Request) {
	lic := s.License.View()
	reply(w, http.StatusOK, map[string]any{
		"version":      "go-0.0.1",
		"update":       map[string]any{"status": "unsupported", "version": "", "percent": 0, "notes": "", "error": ""},
		"games":        s.Games.List(lic.Active),
		"license":      lic,
		"settings":     s.Settings.View(),
		"voiceCatalog": tts.Catalog(),
	})
}

func (s *server) saveSettings(w http.ResponseWriter, r *http.Request) {
	var patch map[string]json.RawMessage
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&patch); err != nil {
		fail(w, http.StatusBadRequest, "JSON tidak valid")
		return
	}
	view, err := s.Settings.Update(patch)
	switch {
	case errors.Is(err, settings.ErrInvalid):
		fail(w, http.StatusBadRequest, err.Error())
	case err != nil:
		fail(w, http.StatusInternalServerError, "gagal menyimpan pengaturan")
	default:
		s.settingsChanged()
		reply(w, http.StatusOK, view)
	}
}

func (s *server) login(w http.ResponseWriter, _ *http.Request) {
	s.license(w, s.License.Login())
}

func (s *server) logout(w http.ResponseWriter, _ *http.Request) {
	s.license(w, s.License.Logout())
}

func (s *server) license(w http.ResponseWriter, err error) {
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	reply(w, http.StatusOK, s.License.View())
}

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, status int, message string) {
	reply(w, status, map[string]string{"error": message})
}
