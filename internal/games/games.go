// Package games membaca daftar game dari manifest.
package games

import (
	"encoding/json"
	"io/fs"
	"path"
	"runtime"
	"slices"
)

const apiVersion = 1

func supported(value any) bool {
	platform := "desktop"
	if runtime.GOOS == "android" {
		platform = "android"
	}
	list, _ := value.([]any)
	return len(list) == 0 || slices.Contains(list, any(platform))
}

func compatible(value any) bool {
	version, ok := value.(float64)
	return !ok || version <= apiVersion
}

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
		if json.Unmarshal(raw, &g) != nil || !supported(g["platforms"]) || !compatible(g["apiVersion"]) {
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
