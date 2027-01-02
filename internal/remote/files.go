// Location: internal/remote/files.go
package remote

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"maps"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing/fstest"
)

const maxFileList = 1 << 20

// codeExt: file kode game berbayar tidak pernah ditulis ke disk.
var codeExt = map[string]bool{
	".html": true, ".js": true, ".mjs": true, ".css": true, ".json": true, ".wasm": true,
}

// fileEntry berasal dari katalog yang sudah diverifikasi tanda tangannya.
type fileEntry struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Size   int    `json:"size"`
}

func (f fileEntry) matches(content []byte) bool {
	sum := sha256.Sum256(content)
	return len(content) == f.Size && hex.EncodeToString(sum[:]) == f.SHA256
}

// perFile memuat game file demi file. Yang ada di cache tidak diunduh lagi.
func (s *Store) perFile(e entry) error {
	if len(e.Files) == 0 {
		return errors.New("katalog belum punya daftar file")
	}
	token := ""
	if !e.Free {
		token = s.cfg.Token()
	}
	// Selalu minta ke server, supaya langganan tetap dicek.
	raw, err := s.get("/games/"+e.ID+"/files", token, maxFileList)
	if err != nil {
		return err
	}
	var links []struct {
		SHA256 string `json:"sha256"`
		URL    string `json:"url"`
	}
	if err := json.Unmarshal(raw, &links); err != nil {
		return err
	}
	urls := map[string]string{}
	for _, l := range links {
		urls[l.SHA256] = l.URL
	}

	s.mu.RLock()
	files := maps.Clone(s.files)
	s.mu.RUnlock()
	total := 0
	for _, f := range e.Files {
		// SHA256 dipakai sebagai nama file cache, jadi formatnya harus benar.
		if hash, err := hex.DecodeString(f.SHA256); err != nil || len(hash) != sha256.Size {
			return fmt.Errorf("hash tidak valid: %q", f.Path)
		}
		if !fs.ValidPath(f.Path) || f.Size < 0 || f.Size > maxArchive {
			return fmt.Errorf("file tidak valid: %q", f.Path)
		}
		if total += f.Size; total > maxUnpacked {
			return errors.New("isi game terlalu besar")
		}
		cache := ""
		if e.Free || !codeExt[strings.ToLower(path.Ext(f.Path))] {
			cache = s.cachePath(f.SHA256)
		}
		content, err := s.file(f, urls[f.SHA256], cache)
		if err != nil {
			return fmt.Errorf("%s: %w", f.Path, err)
		}
		files[path.Join("games", e.ID, f.Path)] = &fstest.MapFile{Data: content}
	}
	s.swap(files)
	s.loaded[e.ID] = true
	return nil
}

// file membaca dari cache kalau hash-nya cocok, kalau tidak unduh dari link.
func (s *Store) file(f fileEntry, link, cache string) ([]byte, error) {
	if cache != "" {
		if content, err := os.ReadFile(cache); err == nil && f.matches(content) {
			return content, nil
		}
	}
	if link == "" {
		return nil, errors.New("link unduh tidak ada")
	}
	content, err := s.fetch(link, f.Size)
	if err != nil {
		return nil, err
	}
	if !f.matches(content) {
		return nil, errors.New("isi file tidak cocok dengan katalog")
	}
	if cache != "" {
		if err := writeCache(cache, content); err != nil {
			log.Println("remote: failed to write cache:", err)
		}
	}
	return content, nil
}

// cachePath kosong berarti hanya di memori. Untuk menyimpan di disk,
// isi Config.CacheDir saat memanggil New.
func (s *Store) cachePath(hash string) string {
	if s.cfg.CacheDir == "" {
		return ""
	}
	return filepath.Join(s.cfg.CacheDir, hash)
}

func writeCache(file string, content []byte) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return err
	}
	return os.WriteFile(file, content, 0o600)
}
