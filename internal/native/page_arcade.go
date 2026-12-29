// Location: internal/native/page_arcade.go
package native

import (
	"fmt"
	"rolive/internal/native/kit"
	"slices"
	"strconv"
	"strings"

	"rolive/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (d *dashboard) openGame(id string) {
	form := &gameForm{id: id, texts: map[string]*ui.Signal[string]{}, bools: map[string]*ui.Signal[bool]{}}
	for _, g := range d.state.Peek().Games {
		if g.ID != id {
			continue
		}
		saved := d.state.Peek().Settings.GameSettings[id]
		for _, def := range g.Settings {
			value, ok := saved[def.ID]
			if !ok {
				value = def.Default
			}
			if def.Type == "boolean" {
				form.bools["set."+def.ID] = ui.NewSignal(value == true)
			} else {
				form.texts["set."+def.ID] = ui.NewSignal(fmt.Sprint(value))
			}
		}
		for _, a := range g.Actions {
			row, ok := d.state.Peek().Settings.Mapping[id][a.ID]
			if !ok {
				row = GiftRow{Gift: a.Default.Gift, MinDiamonds: a.Default.MinDiamonds, Enabled: true}
			}
			form.texts["gift."+a.ID] = ui.NewSignal(row.Gift)
			form.texts["min."+a.ID] = ui.NewSignal(strconv.Itoa(row.MinDiamonds))
			form.bools["on."+a.ID] = ui.NewSignal(row.Enabled)
		}
	}
	d.game.Set(form)
	page := "Arcade"
	for _, g := range d.state.Peek().Games {
		if g.ID == id {
			page = pageOf(g)
		}
	}
	d.current.Set(page)
}

func (d *dashboard) arcade() {
	d.gamePage(func() {
		ui.Dynamic(func() {
			games := d.state.Get().Games
			if form := d.game.Get(); form != nil {
				if i := slices.IndexFunc(games, func(g Game) bool { return g.ID == form.id }); i >= 0 {
					d.detail(games[i], form)
					return
				}
			}
			games = gamesIn(games, d.current.Peek())
			if len(games) == 0 {
				ui.Text(locales.NoGames()).Style(kit.Muted())
				return
			}
			for i := 0; i < len(games); i += 3 {
				ui.Row().Style(s.Gap(16), s.Align(s.Stretch), s.Shrink(0), s.MaxWidth(1060)).Children(func() {
					for j := i; j < i+3; j++ {
						if j < len(games) {
							d.gameCard(games[j])
						} else {
							ui.Box().Style(s.Grow(1), s.Width(0))
						}
					}
				})
			}
		})
	})
}

func (d *dashboard) launch(url string) {
	if strings.HasPrefix(url, "/") || strings.HasPrefix(url, "https://") {
		d.external(url)
	}
}
