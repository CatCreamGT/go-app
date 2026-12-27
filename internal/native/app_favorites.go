package native

import "slices"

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
