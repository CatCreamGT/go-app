//go:build android

// Location: internal/native/page_game_detail_android.go
package native

import (
	"rolive/internal/native/kit"

	"rolive/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// mobileDetail: halaman game dengan tombol main besar di bawah.
func (d *dashboard) mobileDetail(g Game, form *gameForm) {
	url := g.URL
	if g.Type != "roblox" {
		url = "/games/" + g.ID + "/" + g.Entry
	}
	ui.Column().Style(s.Grow(1), s.Align(s.Stretch)).Children(func() {
		ui.ScrollView().Style(s.Grow(1), s.Height(0), s.Padding(16), s.Gap(12), s.Align(s.Stretch)).Children(func() {
			ui.Button("‹ "+locales.Games()).OnClick(func() {
				d.game.Set(nil)
				if d.current.Peek() != "Favorit" {
					d.current.Set("Dashboard")
				}
			}).Style(kit.Ghost, s.Shrink(0), s.Justify(s.Start), kit.Muted())
			ui.Row().Style(s.Shrink(0), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(g.Name).Style(s.FontSize(22), s.FontWeight(s.Bold), s.Grow(1), s.Width(0))
				d.star(g)
			})
			ui.Column().Style(s.Shrink(0), s.Height(200), s.Align(s.Stretch)).Children(func() { d.cover(g, 200) })
			ui.Text(locales.VersionWord()+" "+g.Version).Style(s.Shrink(0), s.FontSize(12), kit.Muted())
			gameCredit(g)
			if len(g.Tags) > 0 {
				ui.Row().Style(s.Shrink(0), s.Gap(6), s.Wrap(true)).Children(func() {
					for _, tag := range g.Tags {
						d.tagChip(tag)
					}
				})
			}
			ui.Text(d.translate(g.Description)).Style(s.Shrink(0), s.FontSize(14))
			if len(g.Settings) > 0 {
				d.gameSettings(g, form)
			}
			if g.Type == "web" && len(g.Actions) > 0 {
				d.gameGifts(g, form)
			}
		})
		ui.Row().Style(s.Shrink(0), s.Padding(12), s.Gap(8)).Children(func() {
			if g.Locked {
				kit.Button(locales.SubscribeToPlay(), true, d.gated(d.subscribe)).Style(s.Grow(1), s.MinHeight(52))
				return
			}
			kit.Button("▶  "+locales.Play(), true, d.gated(func() {
				d.addRecent(g.ID)
				d.launch(url)
			})).Style(s.Grow(1), s.MinHeight(52), s.FontSize(18))
		})
	})
}

func (d *dashboard) connectCard() {
	ui.Column().Style(kit.Card, s.Shrink(0), s.Gap(10), s.Align(s.Stretch)).Children(func() {
		ui.TextInput(d.name).Placeholder("@username").OnSubmit(d.connect).Style(s.Height(48))
		d.connectToggle()
		d.connectStatus()
	})
}

// connectStatus menampilkan alasan koneksi TikTok gagal.
func (d *dashboard) connectStatus() {
	ui.Dynamic(func() {
		if tk := d.tiktok.Get(); tk.Detail != "" {
			ui.Text(d.translate(tk.Detail)).Style(s.FontSize(12), kit.Muted())
		}
	})
}
