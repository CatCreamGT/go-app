// Location: internal/native/category.go
package native

import (
	"rolive/internal/native/kit"
	"slices"

	"rolive/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Urutan tombol filter.
var categories = []struct{ id, label string }{
	{"arcade", "Arcade"},
	{"roblox", "Roblox"},
	{"minecraft", "Minecraft"},
}

// categoryOf: manifest tanpa category dianggap arcade, kecuali game Roblox.
func categoryOf(g Game) string {
	switch {
	case g.Category != "":
		return g.Category
	case g.Type == "roblox":
		return "roblox"
	}
	return "arcade"
}

// categoryBar menggambar tombol filter dan mengembalikan game yang lolos.
func (d *dashboard) categoryBar(games []Game) []Game {
	has := func(id string) bool {
		return slices.ContainsFunc(games, func(g Game) bool { return categoryOf(g) == id })
	}
	selected := d.category.Get()
	if !has(selected) {
		selected = ""
	}
	button := func(id, label string) {
		kit.Button(label, selected == id, func() { d.category.Set(id) }).Style(s.Shrink(0))
	}
	ui.Row().Style(s.Shrink(0), s.Gap(8), s.Overflow(s.ScrollX)).Children(func() {
		button("", locales.AllGames())
		for _, c := range categories {
			if has(c.id) {
				button(c.id, c.label)
			}
		}
	})
	if selected == "" {
		return games
	}
	shown := []Game{}
	for _, g := range games {
		if categoryOf(g) == selected {
			shown = append(shown, g)
		}
	}
	return shown
}
