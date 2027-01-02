package server

import (
	"encoding/json"
	"net/http"
)

func (s *server) devices(w http.ResponseWriter, _ *http.Request) {
	list, err := s.License.Devices()
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	reply(w, http.StatusOK, list)
}

// editDevice mengganti nama perangkat, atau menghapusnya kalau remove true.
func (s *server) editDevice(w http.ResponseWriter, r *http.Request) {
	var b struct {
		ID, Name string
		Remove   bool
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&b); err != nil {
		fail(w, http.StatusBadRequest, "JSON tidak valid")
		return
	}
	var err error
	if b.Remove {
		err = s.License.RemoveDevice(b.ID)
	} else {
		err = s.License.RenameDevice(b.ID, b.Name)
	}
	s.license(w, err)
}
