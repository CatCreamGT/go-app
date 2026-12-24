// Package license menyimpan status login. PERCOBAAN: token tidak disimpan
// dan langganan belum diperiksa ke server.
package license

import (
	"os"
	"path/filepath"
	"sync"
)

type View struct {
	SignedIn  bool   `json:"signedIn"`
	Email     string `json:"email"`
	Active    bool   `json:"active"`
	Plan      string `json:"plan"`
	ExpiresAt int64  `json:"expiresAt"`
}

type Store struct {
	mu     sync.Mutex
	marker string
	view   View
}

func DefaultMarker() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "rolive-go", "login")
}

func NewStore(marker string) *Store {
	_, err := os.Stat(marker)
	return &Store{marker: marker, view: View{SignedIn: err == nil}}
}

func (s *Store) View() View {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.view
}

func (s *Store) Login() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(s.marker), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(s.marker, []byte("1"), 0o600); err != nil {
		return err
	}
	s.view.SignedIn = true
	return nil
}

func (s *Store) Logout() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.view.SignedIn = false
	if err := os.Remove(s.marker); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
