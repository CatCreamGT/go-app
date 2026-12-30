package native

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"rolive/internal/native/icons"
	"rolive/internal/native/kit"
)

func (d *dashboard) toggleFavorite(id string) {
	next := slices.Clone(d.favorites.Peek())
	if i := slices.Index(next, id); i >= 0 {
		next = slices.Delete(next, i, i+1)
	} else {
		next = append(next, id)
	}
	if next == nil {
		next = []string{}
	}
	d.favorites.Set(next)
	d.offset.Set(0)
	d.saveUI(map[string]any{"favs": next})
}

// addRecent menaruh game di urutan pertama "Terakhir dimainkan".
func (d *dashboard) addRecent(id string) {
	next := []string{id}
	for _, old := range d.recent.Peek() {
		if old != id && len(next) < 10 {
			next = append(next, old)
		}
	}
	d.recent.Set(next)
	d.saveUI(map[string]any{"recent": next})
}

// star: tombol bintang favorit, dipakai desktop dan Android.
func (d *dashboard) star(g Game) {
	name := "staro"
	if slices.Contains(d.favorites.Get(), g.ID) {
		name = "star"
	}
	button := ui.Button("").Label(d.translate("Favorit") + " " + g.Name).OnClick(d.gated(func() { d.toggleFavorite(g.ID) }))
	button.Style(kit.Ghost, s.Padding(2, 6))
	button.Children(func() { d.icons.Show(name, icons.Gold) })
}
