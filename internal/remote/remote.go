// Location: internal/remote/remote.go
package remote

import (
	"archive/zip"
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"maps"
	"net/http"
	"path"
	"strings"
	"sync"
	"testing/fstest"
	"time"
)

const (
	maxCatalog  = 4 << 20
	maxThumb    = 2 << 20
	maxArchive  = 64 << 20
	maxUnpacked = 128 << 20
)

type Config struct {
	URL       string
	PublicKey string
	Token     func() string
	CacheDir  string // kosong = folder data user
}

type entry struct {
	ID       string          `json:"id"`
	Free     bool            `json:"free"`
	SHA256   string          `json:"sha256"`
	Size     int             `json:"size"`
	Manifest json.RawMessage `json:"manifest"`
	Files    []fileEntry     `json:"files"`
}

// Store adalah fs.FS: "games/..." dari RAM, sisanya dari file bawaan app.
type Store struct {
	cfg    Config
	base   fs.FS
	client *http.Client

	// Katalog dan unduhan punya kunci sendiri, supaya membaca manifest tidak
	// menunggu game lain selesai diunduh.
	index   sync.Mutex // melindungi pengisian entries
	entries map[string]entry

	load   sync.Mutex // satu unduhan game pada satu waktu
	loaded map[string]bool

	mu    sync.RWMutex
	files fstest.MapFS
}

func New(cfg Config, base fs.FS) *Store {
	cfg.URL = strings.TrimRight(cfg.URL, "/")
	return &Store{
		cfg:    cfg,
		base:   base,
		client: &http.Client{Timeout: 60 * time.Second},
		loaded: map[string]bool{},
		files:  fstest.MapFS{},
	}
}

// Open mengunduh katalog atau game saat pertama kali dibutuhkan.
func (s *Store) Open(name string) (fs.File, error) {
	if name != "games" && !strings.HasPrefix(name, "games/") {
		return s.base.Open(name)
	}
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
	}
	if err := s.ensure(name); err != nil {
		log.Println("remote:", err)
		return nil, &fs.PathError{Op: "open", Path: name, Err: err}
	}
	s.mu.RLock()
	files := s.files
	s.mu.RUnlock()
	return files.Open(name)
}

func (s *Store) ensure(name string) error {
	if err := s.catalog(); err != nil {
		return err
	}
	parts := strings.SplitN(name, "/", 3)
	if len(parts) < 2 {
		return nil
	}
	e, ok := s.entries[parts[1]]
	if !ok {
		return nil
	}
	if len(parts) == 3 && (parts[2] == "manifest.json" || parts[2] == "thumb.png") {
		return nil
	}
	s.load.Lock()
	defer s.load.Unlock()
	if s.loaded[e.ID] {
		return nil
	}
	err := s.perFile(e)
	if err == nil {
		return nil
	}
	// Jalur zip tetap dipakai kalau jalur per file bermasalah.
	log.Println("remote: per-file download failed, using zip:", e.ID, err)
	return s.game(e)
}

// Free melaporkan apakah katalog menandai game ini gratis.
func (s *Store) Free(id string) bool {
	if err := s.catalog(); err != nil {
		return false
	}
	return s.entries[id].Free
}

func (s *Store) catalog() error {
	s.index.Lock()
	defer s.index.Unlock()
	if s.entries != nil {
		return nil
	}
	raw, err := s.get("/catalog", "", maxCatalog)
	if err != nil {
		return err
	}
	var signed struct{ Data, Sig string }
	if err := json.Unmarshal(raw, &signed); err != nil {
		return err
	}
	key, err1 := base64.StdEncoding.DecodeString(s.cfg.PublicKey)
	data, err2 := base64.StdEncoding.DecodeString(signed.Data)
	sig, err3 := base64.StdEncoding.DecodeString(signed.Sig)
	if err1 != nil || err2 != nil || err3 != nil || len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, data, sig) {
		return errors.New("tanda tangan katalog tidak valid")
	}
	var list []entry
	if err := json.Unmarshal(data, &list); err != nil {
		return err
	}
	entries := map[string]entry{}
	files := fstest.MapFS{}
	for _, e := range list {
		if !fs.ValidPath(e.ID) || strings.Contains(e.ID, "/") || e.ID == "." {
			return fmt.Errorf("id game tidak valid: %q", e.ID)
		}
		entries[e.ID] = e
		files[path.Join("games", e.ID, "manifest.json")] = &fstest.MapFile{Data: e.Manifest}
		thumb, err := s.get("/thumbs/"+e.ID, "", maxThumb)
		if err != nil {
			log.Println("remote: thumbnail", e.ID, err)
			continue
		}
		files[path.Join("games", e.ID, "thumb.png")] = &fstest.MapFile{Data: thumb}
	}
	s.entries = entries
	s.swap(files)
	return nil
}

func (s *Store) game(e entry) error {
	token := ""
	if !e.Free {
		token = s.cfg.Token()
	}
	archive, err := s.get("/games/"+e.ID, token, maxArchive)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(archive)
	if len(archive) != e.Size || hex.EncodeToString(sum[:]) != e.SHA256 {
		return fmt.Errorf("file game %s rusak atau versinya berubah, buka ulang app", e.ID)
	}
	r, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return err
	}
	s.mu.RLock()
	files := maps.Clone(s.files)
	s.mu.RUnlock()
	prefix := path.Join("games", e.ID) + "/"
	total := 0
	for _, f := range r.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if !fs.ValidPath(f.Name) || !strings.HasPrefix(f.Name, prefix) {
			return fmt.Errorf("path tidak valid di zip: %q", f.Name)
		}
		src, err := f.Open()
		if err != nil {
			return err
		}
		content, err := io.ReadAll(io.LimitReader(src, int64(maxUnpacked-total)+1))
		src.Close()
		if err != nil {
			return err
		}
		if total += len(content); total > maxUnpacked {
			return errors.New("isi game terlalu besar")
		}
		files[f.Name] = &fstest.MapFile{Data: content}
	}
	s.swap(files)
	s.loaded[e.ID] = true
	return nil
}

func (s *Store) swap(files fstest.MapFS) {
	s.mu.Lock()
	s.files = files
	s.mu.Unlock()
}

func (s *Store) get(route, token string, limit int64) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, s.cfg.URL+route, nil)
	if err != nil {
		return nil, err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("server game tidak bisa dihubungi: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", route, res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > limit {
		return nil, fmt.Errorf("%s: file terlalu besar", route)
	}
	return body, nil
}

// fetch mengunduh link bertanda tangan. URL tidak ikut di pesan error
// supaya tanda tangannya tidak masuk log.
func (s *Store) fetch(link string, size int) ([]byte, error) {
	res, err := s.client.Get(link)
	if err != nil {
		return nil, errors.New("penyimpanan game tidak bisa dihubungi")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unduhan gagal: HTTP %d", res.StatusCode)
	}
	return io.ReadAll(io.LimitReader(res.Body, int64(size)+1))
}
