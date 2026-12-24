// Package settings menyimpan pengaturan app. Sementara hanya di memori.
package settings

import (
	"maps"
	"sync"
)

type Values = map[string]any

// Hanya kunci ini yang boleh diubah dari UI. Kunci API belum ditangani.
var editable = []string{"mapping", "voice", "gameSettings"}

type Store struct {
	mu     sync.Mutex
	values Values
}

func NewStore() *Store {
	return &Store{values: Values{
		"tiktok":       Values{"username": "", "hasSignApiKey": false},
		"ai":           Values{"provider": "lokal", "model": "", "endpoint": "", "hasApiKey": false},
		"mapping":      Values{},
		"voice":        Values{"lang": "id", "roles": Values{}, "fallback": true},
		"gameSettings": Values{},
	}}
}

// View mengembalikan salinan supaya aman dibaca di luar kunci.
func (s *Store) View() Values {
	s.mu.Lock()
	defer s.mu.Unlock()
	return maps.Clone(s.values)
}

func (s *Store) Update(patch Values) Values {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, k := range editable {
		if v, ok := patch[k]; ok {
			s.values[k] = v
		}
	}
	return maps.Clone(s.values)
}
