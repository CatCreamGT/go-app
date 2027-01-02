package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"rolive/internal/events"
	"rolive/internal/settings"
	"rolive/internal/tts"
)

// routes: satu baris per endpoint. Fitur baru ditambahkan di sini.
func (s *server) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/state", s.state)
	mux.HandleFunc("GET /api/ui", s.getUI)
	mux.HandleFunc("PUT /api/ui", s.putUI)
	mux.HandleFunc("POST /api/update/check", s.checkUpdate)
	mux.HandleFunc("POST /api/update/install", s.installUpdate)
	mux.HandleFunc("POST /api/tts", s.speak)
	mux.HandleFunc("POST /api/ai/test", s.testAI)
	mux.HandleFunc("POST /api/simulate", s.apiSimulate)
	mux.HandleFunc("POST /api/tiktok/connect", s.connect)
	mux.HandleFunc("POST /api/tiktok/disconnect", s.disconnect)
	mux.HandleFunc("PUT /api/settings", s.saveSettings)
	mux.HandleFunc("POST /api/license/session", s.login)
	mux.HandleFunc("POST /api/license/logout", s.logout)
	mux.HandleFunc("POST /api/license/redeem", s.redeem)
	mux.HandleFunc("GET /api/license/devices", s.devices)
	mux.HandleFunc("POST /api/license/devices", s.editDevice)
}

func (s *server) state(w http.ResponseWriter, _ *http.Request) {
	s.License.Wait(8 * time.Second)
	lic := s.License.View()
	reply(w, http.StatusOK, map[string]any{
		"version":      s.Version,
		"update":       s.updateState(),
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

func (s *server) login(w http.ResponseWriter, r *http.Request) {
	var b struct {
		RefreshToken string `json:"refreshToken"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&b); err != nil {
		fail(w, http.StatusBadRequest, "JSON tidak valid")
		return
	}
	s.license(w, s.License.SetSession(b.RefreshToken))
}

func (s *server) redeem(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&b); err != nil {
		fail(w, http.StatusBadRequest, "JSON tidak valid")
		return
	}
	s.license(w, s.License.Redeem(b.Code))
}

func (s *server) logout(w http.ResponseWriter, _ *http.Request) {
	s.license(w, s.License.Logout())
}

func (s *server) license(w http.ResponseWriter, err error) {
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	reply(w, http.StatusOK, s.License.View())
}

func (s *server) testAI(w http.ResponseWriter, _ *http.Request) {
	system, user := "Balas satu kalimat pendek dalam bahasa Indonesia.", "Sapa penonton live."
	if s.speechLang() == "en" {
		system, user = "Reply with one short sentence in English.", "Greet the live audience."
	}
	text, err := s.ai.Complete(system, user)
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	reply(w, http.StatusOK, map[string]any{"ok": true, "text": text, "provider": s.ai.Provider()})
}

// apiSimulate dipakai halaman Tools untuk menguji tanpa live.
func (s *server) apiSimulate(w http.ResponseWriter, r *http.Request) {
	var e events.Event
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&e); err != nil {
		fail(w, http.StatusBadRequest, "JSON tidak valid")
		return
	}
	reply(w, http.StatusOK, map[string]bool{"ok": s.simulate(e)})
}

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, status int, message string) {
	reply(w, status, map[string]string{"error": message})
}
