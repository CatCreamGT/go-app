// Package gifts menyimpan gambar gift TikTok di folder data user.
package gifts

import (
	"bytes"
	"encoding/hex"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	_ "golang.org/x/image/webp"
)

const (
	maxBytes = 1 << 20
	maxSide  = 1024
)

var separator = regexp.MustCompile(`[^a-z0-9]+`)

var pending sync.Map

var client = &http.Client{
	Timeout: 10 * time.Second,
	CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if r.URL.Scheme != "https" || len(via) >= 3 {
			return errors.New("pengalihan ditolak")
		}
		return nil
	},
}

func dir() string {
	base, err := os.UserConfigDir()
	if err != nil {
		base = os.TempDir()
	}
	return filepath.Join(base, "rolive-go", "gifts")
}

func path(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" || name == "gift" {
		return ""
	}
	id := strings.Trim(separator.ReplaceAllString(name, "-"), "-")
	if id == "" {
		id = "x" + hex.EncodeToString([]byte(name))
	}
	return filepath.Join(dir(), id[:min(len(id), 100)]+".img")
}

// Load mengembalikan gambar tersimpan, atau false kalau belum ada.
func Load(name string) ([]byte, bool) {
	file := path(name)
	if file == "" {
		return nil, false
	}
	raw, err := os.ReadFile(file)
	return raw, err == nil
}

// Save mengunduh gambar gift di belakang, hanya kalau belum tersimpan.
func Save(name, url string) {
	file := path(name)
	if file == "" || !strings.HasPrefix(url, "https://") {
		return
	}
	if _, err := os.Stat(file); err == nil {
		return
	}
	if _, busy := pending.LoadOrStore(file, true); busy {
		return
	}
	go func() {
		defer pending.Delete(file)
		if err := download(url, file); err != nil {
			log.Println("gambar gift:", name, err)
		}
	}()
}

func download(url, file string) error {
	res, err := client.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return errors.New(res.Status)
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxBytes+1))
	if err != nil {
		return err
	}
	return store(file, raw)
}

func store(file string, raw []byte) error {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return err
	}
	if len(raw) > maxBytes || cfg.Width > maxSide || cfg.Height > maxSide {
		return errors.New("gambar terlalu besar")
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return err
	}
	tmp := file + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, file)
}
