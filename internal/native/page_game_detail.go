// Location: internal/native/page_game_detail.go
package native

import (
	"rolive/internal/native/icons"
	"rolive/internal/native/kit"
	"slices"
	"strings"

	"rolive/locales"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// detail mirrors the React GameDetail.
func (d *dashboard) detail(g Game, form *gameForm) {
	ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Shrink(0), s.FontSize(13)).Children(func() {
		back := d.iconed(ui.Button(""), "arrowleft", locales.Games()).OnClick(func() { d.game.Set(nil) })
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
			star := ui.Button("").Label(d.translate("Favorit")).OnClick(d.gated(func() { d.toggleFavorite(g.ID) }))
			star.Style(kit.Ghost, s.Position(s.Absolute), s.Top(8), s.Right(8), s.Width(30), s.Height(30), s.Padding(0),
				s.Radius(99), s.Background(s.RGB(0, 0, 0).Alpha(0.38)))
			star.Children(func() { d.icons.Show("star", color) })
		})
		ui.Column().Style(s.Grow(1), s.Width(0), s.Gap(8), s.Align(s.Start)).Children(func() {
			ui.Text(g.Name).Style(s.FontSize(22), s.FontWeight(s.Bold))
			d.gameCredit(g)
			meta := locales.VersionWord() + " " + g.Version
			if g.Aspect != "" {
				meta += " · " + locales.Screen() + " " + g.Aspect
			}
			ui.Text(meta).Style(s.FontSize(12), kit.Muted())
			if len(g.Tags) > 0 {
				ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
					for _, tag := range g.Tags {
						d.tagChip(tag)
					}
				})
			}
			ui.Text(d.description(g)).Style(s.FontSize(14), kit.Muted())
			url := g.URL
			if g.Type != "roblox" {
				url = "/games/" + g.ID + "/" + g.Entry
			}
			ui.Row().Style(s.Gap(8), s.Wrap(true), s.Margin(6, 0, 0, 0)).Children(func() {
				if g.Locked {
					d.iconed(kit.Button("", true, d.gated(d.subscribe)), "lock", locales.SubscribeToPlay(), icons.White)
					return
				}
				d.iconed(kit.Button("", true, d.gated(func() { d.launch(url) })), "play", locales.StartGame(), icons.White)
				if g.Type == "web" {
					d.iconed(kit.Button("", false, d.gated(func() { d.launch(url + "?overlay=1") })), "monitor", locales.OpenOverlay())
					d.iconed(kit.Button("", false, d.gated(func() {
						mygo.Clipboard.WriteText(d.client.Base() + url + "?overlay=1")
						d.toast("", locales.Success(), locales.Copied())
					})), "copy", locales.CopyObs())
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

func (d *dashboard) gameCredit(g Game) {
	platforms := g.Platforms
	if len(platforms) == 0 {
		platforms = []string{"desktop", "android"}
	}
	names := map[string]string{"desktop": "PC", "android": "Android"}
	if g.Developer != "" {
		ui.Row().Style(s.Shrink(0), s.Gap(4), s.FontSize(13)).Children(func() {
			ui.Text(d.translate("oleh")).Style(kit.Muted())
			ui.Text(g.Developer).Style(s.FontWeight(s.Bold))
		})
	}
	ui.Row().Style(s.Shrink(0), s.Gap(6)).Children(func() {
		for _, p := range platforms {
			ui.Text(names[p]).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.Padding(2, 8), s.Radius(6),
				s.Background(s.RGB(128, 128, 128).Alpha(0.18)))
		}
	})
}

func (d *dashboard) tagChip(tag string) {
	name := map[string]string{
		"chat":    "chat",
		"gift":    "gift",
		"like":    "heart",
		"follow":  "user",
		"ai":      "spark",
		"3d":      "cube",
		"lowpoly": "cube",
	}[strings.ToLower(tag)]
	ui.Row().Style(s.Shrink(0), s.Gap(4), s.Align(s.Center), s.Padding(2, 8), s.Radius(99),
		kit.Paint(func(p kit.Palette) s.Attr { return s.Background(p.Line) })).Children(func() {
		if name != "" {
			d.icons.Sized(name, 14, icons.Accent)
		}
		ui.Text(d.translate(tag)).Style(s.FontSize(11), s.FontWeight(s.Semibold))
	})
}
