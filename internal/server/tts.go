package server

import (
	"encoding/json"
	"net/http"
)

func (s *server) speak(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Text, Preset, Voice, Rate, Pitch string
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&b); err != nil {
		fail(w, http.StatusBadRequest, "JSON tidak valid")
		return
	}
	var audio []byte
	var err error
	if b.Preset != "" {
		audio, err = s.tts.Preset(b.Text, b.Preset)
	} else {
		audio, err = s.tts.Speak(b.Text, b.Voice, b.Rate, b.Pitch)
	}
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	w.Header().Set("Content-Type", "audio/mpeg")
	w.Write(audio)
}
