package server

import (
	"encoding/json"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	"rolive/internal/settings"
)

var uiMu sync.Mutex

func uiFile() string { return filepath.Join(filepath.Dir(settings.DefaultFile()), "ui.json") }

func readUI() map[string]json.RawMessage {
	data := map[string]json.RawMessage{}
	if raw, err := os.ReadFile(uiFile()); err == nil {
		_ = json.Unmarshal(raw, &data)
	}
	return data
}

func (s *server) getUI(w http.ResponseWriter, _ *http.Request) {
	uiMu.Lock()
	defer uiMu.Unlock()
	reply(w, http.StatusOK, readUI())
}

func (s *server) putUI(w http.ResponseWriter, r *http.Request) {
	var patch map[string]json.RawMessage
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&patch) != nil {
		fail(w, http.StatusBadRequest, "JSON tidak valid")
		return
	}
	uiMu.Lock()
	defer uiMu.Unlock()
	data := readUI()
	maps.Copy(data, patch)
	raw, err := json.Marshal(data)
	if err == nil {
		err = os.MkdirAll(filepath.Dir(uiFile()), 0o700)
	}
	if err == nil {
		err = os.WriteFile(uiFile(), raw, 0o600)
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "gagal menyimpan pengaturan")
		return
	}
	reply(w, http.StatusOK, data)
}
