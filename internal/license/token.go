// Location: internal/license/token.go

package license

import "log"

// AccessToken mengembalikan token sesi aktif, atau kosong kalau belum login.
func (s *Store) AccessToken() string {
	s.op.Lock()
	defer s.op.Unlock()
	if s.access == "" {
		if err := s.sync(); err != nil {
			log.Println("lisensi:", err)
		}
	}
	return s.access
}
