// Location: internal/server/live.go
package server

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
)

var tiktokName = regexp.MustCompile(`^[A-Za-z0-9_.]{2,24}$`)

func (s *server) connect(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&body); err != nil {
		fail(w, http.StatusBadRequest, "JSON tidak valid")
		return
	}
	name := strings.TrimPrefix(strings.TrimSpace(body.Username), "@")
	if name == "" {
		name = s.Settings.Username()
	}
	if !tiktokName.MatchString(name) {
		fail(w, http.StatusBadRequest, "Username TikTok tidak valid")
		return
	}
	raw, _ := json.Marshal(map[string]string{"username": name})
	if _, err := s.Settings.Update(map[string]json.RawMessage{"tiktok": raw}); err != nil {
		fail(w, http.StatusInternalServerError, "gagal menyimpan username")
		return
	}
	s.Live.Connect(name)
	reply(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *server) disconnect(w http.ResponseWriter, _ *http.Request) {
	s.Live.Disconnect()
	reply(w, http.StatusOK, map[string]bool{"ok": true})
}
