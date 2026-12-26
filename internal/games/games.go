// Package games membaca daftar game dari manifest.
package games

import (
	"encoding/json"
	"io/fs"
	"path"
)

// Game adalah isi manifest.json apa adanya, ditambah type dan locked.
type Game = map[string]any

type Store struct{ files fs.FS }

func NewStore(files fs.FS) *Store { return &Store{files: files} }

// List mengembalikan semua game, urut menurut nama folder.
func (s *Store) List(subscribed bool) []Game {
	// Status gratis datang dari katalog server. Tanpa katalog, semua terkunci.
	catalog, _ := s.files.(interface{ Free(id string) bool })
	list := []Game{}
	dirs, _ := fs.ReadDir(s.files, "games")
	for _, d := range dirs {
		raw, err := fs.ReadFile(s.files, path.Join("games", d.Name(), "manifest.json"))
		if err != nil {
			continue
		}
		var g Game
		if json.Unmarshal(raw, &g) != nil {
			continue
		}
		for _, k := range []string{"actions", "settings", "tags"} {
			if g[k] == nil {
				g[k] = []any{}
			}
		}
		g["type"] = "web"
		g["locked"] = !subscribed && (catalog == nil || !catalog.Free(d.Name()))
		list = append(list, g)
	}
	return list
}
