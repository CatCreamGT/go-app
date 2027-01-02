package gifts

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strings"
)

// Entry adalah satu gift di katalog tersimpan (catalog.json).
type Entry struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Coins int    `json:"coins"`
	Icon  string `json:"icon"`
}

// Merge menambahkan daftar baru ke katalog tersimpan lalu mengunduh ikonnya
// satu per satu. Gift lama tidak dihapus.
func Merge(list []Entry) error {
	if err := os.MkdirAll(dir(), 0o700); err != nil {
		return err
	}
	file := filepath.Join(dir(), "catalog.json")
	all := map[int64]Entry{}
	if raw, err := os.ReadFile(file); err == nil {
		var old []Entry
		if err := json.Unmarshal(raw, &old); err != nil {
			log.Println("katalog gift lama rusak, dibuat ulang:", err)
		}
		for _, e := range old {
			all[e.ID] = e
		}
	}
	for _, e := range list {
		all[e.ID] = e
	}
	out := make([]Entry, 0, len(all))
	for _, e := range all {
		out = append(out, e)
	}
	raw, err := json.MarshalIndent(out, "", " ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(file, raw, 0o600); err != nil {
		return err
	}
	log.Printf("katalog gift: %d gift tersimpan di %s", len(out), file)
	failed := 0
	for _, e := range list {
		img := path(e.Name)
		if img == "" || !strings.HasPrefix(e.Icon, "https://") {
			continue
		}
		if _, err := os.Stat(img); err == nil {
			continue
		}
		if err := download(e.Icon, img); err != nil {
			failed++
		}
	}
	log.Printf("ikon gift selesai diunduh, gagal: %d", failed)
	return nil
}
