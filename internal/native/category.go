// Location: internal/native/category.go
package native

// pageOf: menu sidebar tempat game tampil, dari category di manifest.
func pageOf(g Game) string {
	switch {
	case g.Category == "minecraft":
		return "Minecraft"
	case g.Category == "steam":
		return "Steam"
	case g.Category == "roblox" || g.Category == "" && g.Type == "roblox":
		return "Roblox"
	}
	return "Arcade"
}

func gamesIn(games []Game, page string) []Game {
	shown := []Game{}
	for _, g := range games {
		if pageOf(g) == page {
			shown = append(shown, g)
		}
	}
	return shown
}
