package server

import (
	"encoding/json"
	"net/http"

	"rolive/internal/tts"
)

func (s *server) speak(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Text, Preset, Voice, Rate, Pitch string
		Preview                          bool // "Coba": pakai pilihan di dialog, belum disimpan
		Speed, Volume                    *int
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&b); err != nil {
		fail(w, http.StatusBadRequest, "JSON tidak valid")
		return
	}
	var audio []byte
	var err error
	if b.Preset != "" {
		v := s.Settings.Voice()
		preset := b.Preset
		if !b.Preview {
			preset = tts.Choose(preset, tts.Options{Default: v.Default, Random: v.Random})
		} else {
			if b.Speed != nil {
				v.Speed = max(-50, min(*b.Speed, 50))
			}
			if b.Volume != nil {
				v.Volume = *b.Volume
			}
		}
		audio, err = s.tts.Preset(b.Text, preset, v.Speed, v.Volume)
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
