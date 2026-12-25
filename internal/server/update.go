package server

import "net/http"

// UpdateState sama bentuknya dengan UpdateState di UI.
type UpdateState struct {
	Status  string `json:"status"`
	Version string `json:"version"`
	Percent int    `json:"percent"`
	Notes   string `json:"notes"`
	Error   string `json:"error"`
}

// Updater disediakan oleh aplikasi desktop. Kosong di mode preview dan tes.
type Updater interface {
	State() UpdateState
	Check() UpdateState
	Install() error
}

func (s *server) updateState() UpdateState {
	if s.Updater == nil {
		return UpdateState{Status: "unsupported"}
	}
	return s.Updater.State()
}

func (s *server) checkUpdate(w http.ResponseWriter, _ *http.Request) {
	if s.Updater == nil {
		reply(w, http.StatusOK, s.updateState())
		return
	}
	reply(w, http.StatusOK, s.Updater.Check())
}

func (s *server) installUpdate(w http.ResponseWriter, _ *http.Request) {
	if s.Updater == nil {
		fail(w, http.StatusBadRequest, "Update tidak tersedia")
		return
	}
	if err := s.Updater.Install(); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	reply(w, http.StatusOK, map[string]bool{"ok": true})
}
