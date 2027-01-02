// Location: internal/native/page_games.go
package native

import (
	"rolive/internal/native/icons"
	"rolive/internal/native/kit"
	"slices"

	"rolive/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (d *dashboard) play(g Game) {
	if !d.signedIn() {
		return
	}
	if !g.Locked {
		d.addRecent(g.ID)
	}
	switch {
	case g.Locked:
		d.subscribe()
	case g.Type == "roblox":
		d.external(g.URL)
	default:
		d.external("/games/" + g.ID + "/" + g.Entry)
	}
}

func (d *dashboard) arrow(icon string, step int) {
	label := "Sebelumnya"
	if step > 0 {
		label = "Berikutnya"
	}
	d.glyphButton(icon, 14).Label(d.translate(label)).OnClick(d.gated(func() {
		d.offset.Set(max(0, min(d.offset.Peek()+step, len(d.favorites.Peek())-2)))
	})).Style(s.Width(32), s.Height(32), s.Radius(99), s.Padding(0), s.Align(s.Center), s.Justify(s.Center), s.BorderWidth(1),
		kit.Paint(func(p kit.Palette) s.Attr { return s.Of(s.Background(p.Card), s.BorderColor(p.Line)) })).
		Disabled(step < 0 && d.offset.Get() == 0 || step > 0 && d.offset.Get() >= len(d.favorites.Get())-2)
}

func (d *dashboard) gameCard(g Game) {
	box := ui.Column()
	box.Style(kit.Card, s.Grow(1), s.Width(0), s.Padding(0), s.Gap(0), s.Align(s.Stretch), s.Cursor(s.CursorPointer))
	box.Label("Detail " + g.Name).OnClick(d.gated(func() { d.openGame(g.ID) }))
	box.Children(func() {
		ui.Box().Style(s.Height(230), s.Shrink(0), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			if bitmap := d.thumbs.Get()[g.ID]; bitmap != nil {
				ui.Image(bitmap).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(230), s.Radius(11))
			} else if letters := []rune(g.Name); len(letters) > 0 {
				ui.Text(string(letters[0])).Style(s.FontSize(48), s.FontWeight(s.Bold), kit.Muted())
			}
			ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0), s.Height(70),
				kit.Paint(func(p kit.Palette) s.Attr {
					return ui.GradientFill(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{{Color: p.Card.Alpha(0), At: 0}, {Color: p.Card, At: 1}}})
				}))
			if g.Locked {
				ui.Row().Style(s.Position(s.Absolute), s.Top(10), s.Right(10), s.Gap(6), s.Align(s.Center), s.Padding(4, 10), s.Radius(99),
					s.Background(s.RGB(0, 0, 0).Alpha(0.75)), s.TextColor(kit.White)).Children(func() {
					d.icons.Show("lock", icons.White)
					ui.Text(locales.Locked()).Style(s.FontSize(12), s.FontWeight(s.Bold))
				})
			}
		})
		ui.Column().Style(s.Padding(14), s.Gap(8), s.Grow(1), s.Align(s.Stretch)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Text(g.Name).Style(s.FontWeight(s.Bold), s.Grow(1))
				d.star(g)
			})
			ui.Text(d.description(g)).Style(s.FontSize(12), s.Grow(1), kit.Muted())
			if g.Locked {
				d.iconed(ui.Button(""), "lock", locales.SubscribeToPlay()).OnClick(func() { d.play(g) })
				return
			}
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text("v"+g.Version).Style(s.FontSize(12), s.Grow(1), kit.Muted())
				d.iconed(ui.Button(""), "play", locales.Play()).OnClick(func() { d.play(g) })
			})
		})
	})
}

func (d *dashboard) games() {
	ui.Row().Style(s.Align(s.Center), s.Gap(10), s.Shrink(0)).Children(func() {
		ui.Text(locales.FavoriteGames()).Style(kit.Title)
		ui.Text(locales.PlayedOften()).Style(s.FontSize(12), s.Padding(4, 10), s.Radius(6),
			kit.Paint(func(p kit.Palette) s.Attr { return s.Background(p.Card) }))
		ui.Box().Style(s.Grow(1))
		ui.Dynamic(func() {
			if len(d.favorites.Get()) > 2 {
				ui.Row().Style(s.Gap(8)).Children(func() {
					d.arrow("prev", -1)
					d.arrow("next", 1)
				})
			}
		})
	})
	ui.Row().Style(s.Gap(14), s.Align(s.Stretch), s.Shrink(0)).Children(func() {
		ui.Dynamic(func() {
			favorites := d.favorites.Get()
			shown := []Game{}
			for _, g := range d.state.Get().Games {
				if slices.Contains(favorites, g.ID) {
					shown = append(shown, g)
				}
			}
			start := max(0, min(d.offset.Get(), len(shown)-2))
			shown = shown[start:min(start+3, len(shown))]
			for _, g := range shown {
				d.gameCard(g)
			}
			if len(shown) == 3 {
				return
			}
			label := locales.AddFavorite()
			add := ui.Button("").Label(label).OnClick(d.gated(func() { d.openPage("Arcade") }))
			add.Style(kit.Ghost, s.Grow(1), s.Width(0), s.MinHeight(180), s.Radius(12), s.BorderWidth(1), s.BorderStyle(s.Dashed),
				s.Justify(s.Center), kit.Paint(func(p kit.Palette) s.Attr { return s.BorderColor(p.Line) }))
			add.Children(func() {
				ui.Column().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					d.icons.Show("spark")
					ui.Text(label).Style(s.FontWeight(s.Bold))
					ui.Text(locales.PickGame()).Style(s.FontSize(12), kit.Muted())
				})
			})
			for range 2 - len(shown) {
				ui.Box().Style(s.Grow(1), s.Width(0))
			}
		})
	})
}

// text memakai teks Inggris dari manifest kalau bahasanya English.
func (d *dashboard) text(id, en string) string {
	if isEnglish() && en != "" {
		return en
	}
	return d.translate(id)
}

func (d *dashboard) description(g Game) string {
	if g.DescriptionEn != "" {
		return d.text(g.Description, g.DescriptionEn)
	}
	switch g.ID {
	case "gerbang-kota":
		return locales.DescGate()
	case "clean-the-moon":
		return locales.DescMoon()
	case "penjual-pentol":
		return locales.DescPentol()
	case "warung-madura":
		return locales.DescWarung()
	}
	return g.Description
}
