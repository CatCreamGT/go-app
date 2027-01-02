package remote

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"testing/fstest"
)

func TestPerFile(t *testing.T) {
	data := map[string]string{"index.html": "<p>", "a.png": "img"}
	var list []fileEntry
	for name, body := range data {
		sum := sha256.Sum256([]byte(body))
		list = append(list, fileEntry{name, hex.EncodeToString(sum[:]), len(body)})
	}
	downloads := 0
	var url string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/games/p/files" {
			var links []map[string]string
			for _, f := range list {
				links = append(links, map[string]string{"sha256": f.SHA256, "url": url + "/o/" + f.Path})
			}
			_ = json.NewEncoder(w).Encode(links)
			return
		}
		downloads++
		_, _ = w.Write([]byte(data[r.URL.Path[len("/o/"):]]))
	}))
	defer srv.Close()
	url = srv.URL
	dir := t.TempDir()
	load := func() {
		s := New(Config{URL: url, CacheDir: dir, Token: func() string { return "x" }}, fstest.MapFS{})
		s.entries = map[string]entry{"p": {ID: "p", Files: list}}
		if got, err := fs.ReadFile(s, "games/p/a.png"); err != nil || string(got) != "img" {
			t.Fatal(string(got), err)
		}
	}
	load()
	load()
	cached, _ := os.ReadDir(dir)
	// Aset sekali unduh dan di-cache; kode berbayar diunduh lagi dan tidak di disk.
	if downloads != 3 || len(cached) != 1 {
		t.Fatalf("downloads=%d cached=%d", downloads, len(cached))
	}
}
