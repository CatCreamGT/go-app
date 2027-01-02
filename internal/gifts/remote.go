// Location: internal/gifts/remote.go
package gifts

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

const (
	indexURL      = "https://assets.rolive.site/gifts.json"
	indexFile     = "gifts.json"
	indexMaxBytes = 5 << 20
)

// List mengambil daftar gift dari server. Kalau gagal (offline atau server
// bermasalah), daftar terakhir yang tersimpan di perangkat dipakai.
func List() ([]Entry, error) {
	file := filepath.Join(dir(), indexFile)
	raw, err := fetchIndex()
	if err == nil {
		list, parseErr := parseIndex(raw)
		if parseErr == nil {
			saveIndex(file, raw)
			return list, nil
		}
		err = parseErr
	}
	log.Println("failed to fetch gift list, using local copy:", err)
	cached, readErr := os.ReadFile(file)
	if readErr != nil {
		return nil, err
	}
	return parseIndex(cached)
}

func fetchIndex() ([]byte, error) {
	res, err := client.Get(indexURL)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, errors.New(res.Status)
	}
	return io.ReadAll(io.LimitReader(res.Body, indexMaxBytes))
}

func parseIndex(raw []byte) ([]Entry, error) {
	var list []Entry
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, errors.New("daftar gift kosong")
	}
	return list, nil
}

func saveIndex(file string, raw []byte) {
	if err := os.MkdirAll(dir(), 0o700); err != nil {
		log.Println("failed to create gift folder:", err)
		return
	}
	if err := os.WriteFile(file, raw, 0o600); err != nil {
		log.Println("failed to save gift list:", err)
	}
}
