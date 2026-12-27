//go:build android

// Location: internal/native/page_games_android.go
package native

import (
	"rolive/internal/native/kit"
	"slices"

	"rolive/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (d *dashboard) homePage() {
	ui.ScrollView().Style(s.Grow(1), s.Padding(12), s.Gap(12), s.Align(s.Stretch)).Children(func() {
		pageTitle(locales.Home())
		d.connectCard()
		d.mobileStats()
		d.recentGames()
	})
}

// recentGames: deretan "Terakhir dimainkan" yang bisa digeser.
func (d *dashboard) recentGames() {
	ui.Dynamic(func() {
		games := []Game{}
		for _, id := range d.recent.Get() {
			all := d.state.Get().Games
			if i := slices.IndexFunc(all, func(g Game) bool { return g.ID == id }); i >= 0 {
				games = append(games, all[i])
			}
		}
		if len(games) == 0 {
			ui.Text(locales.NoRecent()).Style(s.Shrink(0), kit.Muted())
			kit.Button(locales.BrowseGames(), true, func() { d.openPage("Arcade") }).Style(s.Shrink(0))
			return
		}
		ui.Row().Style(s.Shrink(0), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text(locales.RecentlyPlayed()).Style(s.FontSize(18), s.FontWeight(s.Bold))
			d.icons.Show("next")
		})
		ui.Row().Style(s.Shrink(0), s.Gap(10), s.Align(s.Start), s.Overflow(s.ScrollX)).Children(func() {
			for _, g := range games {
				ui.Column().Style(s.Width(150), s.Shrink(0), s.Gap(4), s.Align(s.Stretch)).Children(func() {
					image := ui.Button("").Label("Lanjutkan " + g.Name).OnClick(d.gated(func() { d.showGame(g.ID) }))
					image.Style(kit.Ghost, s.Height(150), s.Padding(0), s.Radius(12), s.Justify(s.Center))
					image.Children(func() { d.cover(g, 150) })
					ui.Text(g.Name).Style(s.FontSize(12), s.FontWeight(s.Semibold))
				})
			}
		})
	})
}

func (d *dashboard) arcadePage() {
	ui.Dynamic(func() {
		if form := d.game.Get(); form != nil {
			games := d.state.Get().Games
			if i := slices.IndexFunc(games, func(g Game) bool { return g.ID == form.id }); i >= 0 {
				d.mobileDetail(games[i], form)
				return
			}
		}
		ui.ScrollView().Style(s.Grow(1), s.Padding(12), s.Gap(12), s.Align(s.Stretch)).Children(func() {
			if d.current.Peek() == "Favorit" {
				pageTitle(locales.FavoriteGames())
				d.gameGrid(true)
				return
			}
			pageTitle("Arcade")
			d.gameGrid(false)
		})
	})
}

// gameGrid menyusun game dua kolom; favorite hanya menampilkan favorit.
func (d *dashboard) gameGrid(favorite bool) {
	ui.Dynamic(func() {
		favorites := d.favorites.Get()
		games := []Game{}
		for _, g := range d.state.Get().Games {
			if !favorite || slices.Contains(favorites, g.ID) {
				games = append(games, g)
			}
		}
		if favorite && len(games) == 0 {
			ui.Text(locales.PickGame()).Style(kit.Muted())
			return
		}
		ui.Column().Style(s.Shrink(0), s.Gap(16), s.Align(s.Stretch)).Children(func() {
			for i := 0; i < len(games); i += 2 {
				ui.Row().Style(s.Shrink(0), s.Gap(12), s.Align(s.Stretch)).Children(func() {
					d.gameTile(games[i])
					if i+1 < len(games) {
						d.gameTile(games[i+1])
						return
					}
					ui.Box().Style(s.Grow(1), s.Width(0))
				})
			}
		})
	})
}

// gameTile: kartu seperti desktop, thumbnail dipotong tinggi.
func (d *dashboard) gameTile(g Game) {
	ui.Column().Style(kit.Card, s.Grow(1), s.Width(0), s.Padding(0), s.Align(s.Stretch)).Children(func() {
		image := ui.Button("").Label("Detail " + g.Name).OnClick(d.gated(func() { d.showGame(g.ID) }))
		image.Style(kit.Ghost, s.Height(210), s.Padding(0), s.Radius(12), s.Justify(s.Center))
		image.Children(func() { d.cover(g, 210) })
		ui.Column().Style(s.Grow(1), s.Padding(10), s.Gap(6), s.Align(s.Stretch)).Children(func() {
			ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
				ui.Text(g.Name).Style(s.FontSize(14), s.FontWeight(s.Bold), s.Grow(1), s.Width(0))
				d.star(g)
			})
			ui.Text("v"+g.Version).Style(s.FontSize(11), kit.Muted())
			label := locales.Play()
			if g.Locked {
				label = locales.SubscribeToPlay()
			}
			kit.Button(label, true, func() { d.play(g) })
		})
	})
}

func (d *dashboard) cover(g Game, height float32) {
	ui.Dynamic(func() {
		if bitmap := d.thumbs.Get()[g.ID]; bitmap != nil {
			ui.Image(bitmap).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(height), s.Radius(12))
		}
	})
}

func (d *dashboard) star(g Game) {
	mark := "☆"
	if slices.Contains(d.favorites.Get(), g.ID) {
		mark = "★"
	}
	ui.Button(mark).Label("Favorit "+g.Name).OnClick(d.gated(func() { d.toggleFavorite(g.ID) })).
		Style(kit.Ghost, s.Padding(4, 8), s.FontSize(20), s.TextColor(s.Hex("#ffc83d")))
}

// showGame membuka detail tanpa meninggalkan tab Favorit.
func (d *dashboard) showGame(id string) {
	d.openGame(id)
	if d.current.Peek() != "Favorit" {
		d.current.Set("Arcade")
	}
}
