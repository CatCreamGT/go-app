// Alat uji suara: go run ./cmd/tts-test
package main

import (
	"log"
	"os"

	"rolive/internal/tts"
)

func main() {
	audio, err := tts.New().Preset("Halo, ini tes suara.", "ardi", 0, 100)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("tes.mp3", audio, 0o600); err != nil {
		log.Fatal(err)
	}
	log.Println("berhasil: tes.mp3,", len(audio), "byte")
}
