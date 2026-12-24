package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func patch(t *testing.T, s string) (p map[string]json.RawMessage) {
	t.Helper()
	if err := json.Unmarshal([]byte(s), &p); err != nil {
		t.Fatal(err)
	}
	return
}

func TestPersist(t *testing.T) {
	file := filepath.Join(t.TempDir(), "x", "settings.json")
	s := NewStore(file)
	if _, err := s.Update(patch(t, `{"tiktok":{"username":"@mc.game"},"voice":{"lang":"en"},"gameSettings":{"warung-madura":{"modal":50000}}}`)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Update(patch(t, `{"tiktok":{"username":"ok_name"},"voice":{"lang":"xx"}}`)); err == nil {
		t.Fatal("bahasa salah harus ditolak")
	}
	got := NewStore(file).d
	if got.Username != "mc.game" || got.Voice.Lang != "en" || got.GameSettings["warung-madura"]["modal"] != float64(50000) {
		t.Fatalf("%+v", got)
	}
}

func TestBrokenFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "settings.json")
	os.WriteFile(file, []byte("{rusak"), 0o600)
	NewStore(file)
	if _, err := os.Stat(file + ".bak"); err != nil {
		t.Fatal(err)
	}
}

func TestSignKey(t *testing.T) {
	file := filepath.Join(t.TempDir(), "settings.json")
	s := NewStore(file)
	view, err := s.Update(patch(t, `{"tiktok":{"signApiKey":" rahasia "}}`))
	if err != nil || view["tiktok"].(Values)["hasSignApiKey"] != true {
		t.Fatal(view, err)
	}
	// Mengganti username tidak boleh menghapus key.
	if _, err := s.Update(patch(t, `{"tiktok":{"username":"ok_name"}}`)); err != nil {
		t.Fatal(err)
	}
	if got := NewStore(file).SignKey(); got != "rahasia" {
		t.Fatal(got)
	}
	if _, err := s.Update(patch(t, `{"tiktok":{"clearSignApiKey":true}}`)); err != nil {
		t.Fatal(err)
	}
	if got := NewStore(file).SignKey(); got != "" {
		t.Fatal(got)
	}
}
