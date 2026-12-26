package remote

import (
	"io/fs"
	"testing"
	"testing/fstest"
	"time"
)

func TestManifestDuringDownload(t *testing.T) {
	s := New(Config{}, fstest.MapFS{})
	s.entries = map[string]entry{"a": {ID: "a", Free: true}, "b": {ID: "b"}}
	s.files = fstest.MapFS{"games/a/manifest.json": {Data: []byte("{}")}}
	s.load.Lock() // game lain sedang diunduh
	defer s.load.Unlock()

	done := make(chan error, 1)
	go func() {
		_, err := fs.ReadFile(s, "games/a/manifest.json")
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("membaca manifest ikut menunggu unduhan")
	}
	if !s.Free("a") || s.Free("b") || s.Free("tidak-ada") {
		t.Fatal("status gratis tidak sesuai katalog")
	}
}
