// Location: internal/native/page_game_detail.go
package native

import (
	"rolive/internal/native/icons"
	"rolive/internal/native/kit"
	"slices"

	"rolive/locales"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// detail mirrors the React GameDetail.
func (d *dashboard) detail(g Game, form *gameForm) {
	ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Shrink(0), s.FontSize(13)).Children(func() {
		back := ui.Button("‹ " + locales.Games()).OnClick(func() { d.game.Set(nil) })
		back.Style(kit.Ghost, s.Padding(2, 4), s.FontWeight(s.Semibold), kit.Muted())
		ui.Text("/").Style(kit.Muted())
		ui.Text(g.Name).Style(s.FontWeight(s.Bold))
	})
	ui.Row().Style(kit.Card, s.Padding(16), s.Shrink(0), s.Gap(20), s.Align(s.Center)).Children(func() {
		ui.Box().Style(s.Width(400), s.Height(225), s.Radius(10), s.Align(s.Center), s.Justify(s.Center),
			kit.Paint(func(p kit.Palette) s.Attr { return s.Background(p.AccentBG) })).Children(func() {
			if bitmap := d.thumbs.Get()[g.ID]; bitmap != nil {
				ui.Image(bitmap).Fit(ui.Cover).Style(s.Width(400), s.Height(225), s.Radius(10))
			} else if g.Name != "" {
				ui.Text(string([]rune(g.Name)[0])).Style(s.FontSize(56), s.FontWeight(s.Bold))
			}
			color := icons.Color(icons.White)
			if slices.Contains(d.favorites.Get(), g.ID) {
				color = icons.Gold
			}
			star := ui.Button("").Label("Favorit").OnClick(d.gated(func() { d.toggleFavorite(g.ID) }))
			star.Style(kit.Ghost, s.Position(s.Absolute), s.Top(8), s.Right(8), s.Width(30), s.Height(30), s.Padding(0),
				s.Radius(99), s.Background(s.RGB(0, 0, 0).Alpha(0.38)))
			star.Children(func() { d.icons.Show("star", color) })
		})
		ui.Column().Style(s.Grow(1), s.Width(0), s.Gap(8), s.Align(s.Start)).Children(func() {
			ui.Text(g.Name).Style(s.FontSize(22), s.FontWeight(s.Bold))
			meta := locales.VersionWord() + " " + g.Version
			if g.Aspect != "" {
				meta += " · " + locales.Screen() + " " + g.Aspect
			}
			ui.Text(meta).Style(s.FontSize(13), kit.Muted())
			if len(g.Tags) > 0 {
				ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
					for _, tag := range g.Tags {
						ui.Text(d.translate(tag)).Style(s.FontSize(12), s.Padding(2, 10), s.Radius(99),
							kit.Paint(func(p kit.Palette) s.Attr { return s.Of(s.Background(p.AccentBG), s.TextColor(p.Accent)) }))
					}
				})
			}
			ui.Text(d.translate(g.Description)).Style(s.FontSize(14), kit.Muted())
			url := g.URL
			if g.Type != "roblox" {
				url = "/games/" + g.ID + "/" + g.Entry
			}
			ui.Row().Style(s.Gap(8), s.Wrap(true), s.Margin(6, 0, 0, 0)).Children(func() {
				if g.Locked {
					kit.Button(locales.SubscribeToPlay(), true, d.gated(d.subscribe))
					return
				}
				kit.Button(locales.StartGame(), true, d.gated(func() { d.launch(url) }))
				if g.Type == "web" {
					kit.Button(locales.OpenOverlay(), false, d.gated(func() { d.launch(url + "?overlay=1") }))
					kit.Button(locales.CopyObs(), false, d.gated(func() {
						mygo.Clipboard.WriteText(d.client.Base() + url + "?overlay=1")
						d.toast("", locales.Success(), locales.Copied())
					}))
				}
			})
		})
	})
	if len(g.Settings) > 0 {
		d.gameSettings(g, form)
	}
	if g.Type == "web" && len(g.Actions) > 0 {
		d.gameGifts(g, form)
	}
}
