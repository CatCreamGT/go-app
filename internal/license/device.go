package license

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"rolive/internal/secret"
)

// deviceID membaca ID perangkat, atau membuat yang baru. Di Windows isinya
// dienkripsi, jadi salinan berkas di PC lain tidak terbaca.
func deviceID(file string) string {
	if raw, err := os.ReadFile(file); err == nil {
		if plain, err := secret.Unprotect(raw); err == nil && len(plain) == 32 {
			return string(plain)
		}
	}
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		panic(err)
	}
	id := hex.EncodeToString(buf)
	raw, err := secret.Protect([]byte(id))
	if err == nil {
		err = os.MkdirAll(filepath.Dir(file), 0o700)
	}
	if err == nil {
		err = os.WriteFile(file, raw, 0o600)
	}
	if err != nil {
		log.Println("lisensi: gagal menyimpan ID perangkat:", err)
	}
	return id
}

func deviceName() string {
	if runtime.GOOS == "android" {
		return "HP Android"
	}
	name, err := os.Hostname()
	if err != nil || name == "" {
		return runtime.GOOS
	}
	return name
}
