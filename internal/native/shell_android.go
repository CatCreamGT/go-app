//go:build android

// Location: internal/native/shell_android.go
package native

import (
	"fmt"
	"rolive/internal/native/kit"
	"slices"
	"strings"

	"rolive/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (d *dashboard) shell() {
	d.drawerDialog()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch),
		kit.Paint(func(p kit.Palette) s.Attr { return s.Of(s.Background(p.BG), s.TextColor(p.Text)) })).Children(func() {
		d.mobileHeader()
		ui.Column().Style(s.Grow(1), s.Height(0), s.Align(s.Stretch)).Children(d.pages)
		d.bottomNav()
	})
}

// mobileHeader: menu, judul, status, tema, dan bahasa.
func (d *dashboard) mobileHeader() {
	ui.Row().Style(s.Height(56), s.Shrink(0), s.Align(s.Center), s.Gap(8), s.Padding(0, 12)).Children(func() {
		ui.Button("☰").Label("Menu").OnClick(func() { d.drawer.Set(true) }).Style(kit.Ghost, s.FontSize(22), s.Padding(8))
		ui.Row().Style(s.Grow(1), s.Align(s.Center), s.Gap(1)).Children(func() {
			ui.Image(d.logo).Fit(ui.Contain).Style(s.Width(28), s.Height(28))
			ui.Text("oLive").Style(kit.Title)
		})
		ui.Dynamic(func() {
			ui.Text("● "+stateLabel(d.tiktok.Get().State)).Style(s.FontSize(12), kit.Muted())
		})
		d.themeButton()
		d.languageMenu()
	})
}

// drawerDialog: menu geser; profil di atas, versi di bawah.
func (d *dashboard) drawerDialog() {
	safe := d.ctx.SafeArea()
	ui.DialogBase(d.drawer, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Align(s.Start), s.Justify(s.Start), s.Background(s.RGBA(0, 0, 0, 0.6)))
		panel.Style(s.Width(280), s.Height(s.Fill), s.Align(s.Stretch), s.Gap(4),
			s.Dynamic(func() s.Attr { return s.Padding(safe.Get().Top+8, 8, safe.Get().Bottom+8, 8) }),
			kit.Paint(func(p kit.Palette) s.Attr { return s.Of(s.Background(p.Panel), s.TextColor(p.Text)) }))
		d.drawerProfile()
		kit.Divider()
		ui.ScrollView().Style(s.Grow(1), s.Height(0), s.Gap(2), s.Align(s.Stretch)).Children(func() { ui.Dynamic(d.drawerMenu) })
		ui.Dynamic(d.drawerFooter)
	})
}

// drawerProfile: ketuk profil untuk membuka dropdown paket dan keluar.
func (d *dashboard) drawerProfile() {
	ui.Dynamic(func() {
		license := d.state.Get().License
		if !license.SignedIn || license.Email == "" {
			kit.Button(locales.SignIn(), true, func() {
				d.drawer.Set(false)
				d.login.open.Set(true)
			})
			return
		}
		name, _, _ := strings.Cut(license.Email, "@")
		open := d.accountOpen.Get()
		head := ui.Button("").Label(name).OnClick(func() { d.accountOpen.Set(!d.accountOpen.Peek()) })
		head.Style(kit.Ghost, s.Shrink(0), s.Padding(8), s.Justify(s.Start))
		head.Children(func() {
			ui.Row().Style(s.Grow(1), s.Gap(10), s.Align(s.Center)).Children(func() {
				avatar(name, 44)
				ui.Column().Style(s.Grow(1), s.Width(0)).Children(func() {
					ui.Text(name).Style(s.FontWeight(s.Bold))
					ui.Text(license.Email).Style(s.FontSize(12), kit.Muted())
				})
				d.icons.show("chev")
			})
		})
		if !open {
			return
		}
		label, hint := locales.Subscribe(), locales.UnlockAll()
		if days := d.daysLeft(); license.Active && days > 0 {
			label, hint = locales.SubscriptionActive(), locales.DaysLeft(fmt.Sprint(days))
		}
		sub := ui.Button("").Label(label).OnClick(func() {
			d.drawer.Set(false)
			d.subscribe()
		})
		sub.Style(kit.Ghost, s.Shrink(0), s.Height(44), s.Padding(0, 12), s.Justify(s.Start),
			kit.Paint(func(p kit.Palette) s.Attr { return s.Of(s.Background(p.AccentBG), s.TextColor(p.Accent)) }))
		sub.Children(func() {
			ui.Row().Style(s.Grow(1), s.Gap(10), s.Align(s.Center)).Children(func() {
				d.icons.show("spark")
				ui.Text(label).Style(s.FontWeight(s.Bold), s.Grow(1))
				ui.Text(hint).Style(s.FontSize(12), kit.Muted())
			})
		})
		out := ui.Button("").Label(locales.SignOut()).OnClick(func() {
			d.accountOpen.Set(false)
			d.logout()
		})
		out.Style(kit.Ghost, s.Shrink(0), s.Height(42), s.Padding(0, 12), s.Justify(s.Start), s.TextColor(s.Hex("#ef4444")))
		out.Children(func() {
			ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
				d.icons.show("logout")
				ui.Text(locales.SignOut())
			})
		})
	})
}

// drawerMenu sama dengan sidebar desktop, termasuk grup dropdown.
func (d *dashboard) drawerMenu() {
	d.item(navItem{icon: "grid", label: locales.Home(), page: "Dashboard"}, d.home)
	d.group("spark", locales.WhatsNew(), d.newsOpen, func() {
		d.web("win", "App", "App")
		d.item(navItem{icon: "pad", label: locales.Game(), page: "Game", badge: "game-"}, d.gated(d.openNews))
	})
	section(locales.Tools())
	d.group("pad", locales.Game(), d.gamesOpen, func() {
		ui.Dynamic(func() {
			locked := !d.state.Get().License.Active
			for _, x := range [][2]string{{"pick", "Minecraft"}, {"blocks", "Roblox"}, {"user", "Arcade"}, {"mon", "Steam"}} {
				d.item(navItem{icon: x[0], label: x[1], page: x[1], lock: locked}, func() { d.openPage(x[1]) })
			}
		})
	})
	d.item(navItem{icon: "zap", label: locales.Actions(), page: "Aksi & Event"}, d.gated(func() { d.openPage("Aksi & Event") }))
	d.item(navItem{icon: "bell", label: "Alert", page: "Alert"}, d.gated(d.openAlerts))
	section("Audio")
	d.item(navItem{icon: "live", label: "Text To Speech", page: "Suara & Tes"}, d.gated(d.openTools))
}

// section: judul kelompok menu seperti di desktop.
func section(text string) {
	ui.Text(text).Style(s.Shrink(0), s.FontSize(12), s.Padding(10, 14, 4, 14), kit.Muted())
}

func (d *dashboard) drawerFooter() {
	kit.Divider()
	d.web("card", locales.MyPlan(), "Paketku")
	d.web("dev", locales.Devices(), "Perangkat")
	d.boxed("gift", locales.Invite(), kit.Paint(func(p kit.Palette) s.Attr {
		return s.Of(s.Background(p.AccentBG), s.BorderColor(p.Accent), s.BorderStyle(s.Dashed))
	}), d.gated(func() {
		d.drawer.Set(false)
		d.openPage("Undangan")
	}))
	d.updateButton()
}

func (d *dashboard) bottomNav() {
	ui.Dynamic(func() {
		ui.Row().Style(s.Shrink(0), s.Padding(4), s.Gap(4),
			kit.Paint(func(p kit.Palette) s.Attr { return s.Background(p.Panel) })).Children(func() {
			d.navButton("grid", locales.Home(), "Dashboard")
			d.navButton("pad", locales.FavoriteGames(), "Favorit")
			d.navButton("zap", locales.Actions(), "Aksi & Event")
			d.navButton("gear", locales.Preferences(), "Preferensi")
		})
	})
}

func (d *dashboard) navButton(icon, label, page string) {
	active := d.current.Get() == page
	b := ui.Button("").Label(label).OnClick(func() {
		d.game.Set(nil)
		d.current.Set(page)
	})
	b.Style(kit.Ghost, s.Grow(1), s.Width(0), s.MinHeight(52), s.Padding(4), s.Justify(s.Center),
		kit.Paint(func(p kit.Palette) s.Attr {
			if active {
				return s.TextColor(p.Accent)
			}
			return s.TextColor(p.Muted)
		}))
	b.Children(func() {
		ui.Column().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
			d.icons.show(icon)
			ui.Text(label).Style(s.FontSize(11))
		})
	})
}

func (d *dashboard) homePage() {
	ui.ScrollView().Style(s.Grow(1), s.Padding(12), s.Gap(12), s.Align(s.Stretch)).Children(func() {
		pageTitle(locales.Home())
		d.connectCard()
		d.recentGames()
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
		ui.Show(ui.NewMemo(func() bool { return busy(d.tiktok.Get().State) }), func() {
			d.connectButton(locales.Disconnect())
		}, func() {
			d.connectButton(locales.Connect())
		})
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

// dialogFrame menampilkan popup di atas latar. Panel menutupi seluruh layar,
// jadi ketukan di luar kartu tidak menutup dialog; hanya tombol ×.
func dialogFrame(backdrop, panel ui.Element, look []s.Attr, body func()) {
	backdrop.Style(s.Align(s.Stretch), s.Justify(s.Start), s.Padding(0))
	panel.Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Padding(72, 16, 16, 16))
	panel.Children(func() {
		ui.Column().Style(look...).Children(body)
	})
}

// closeTop menaruh tombol × di bawah status bar.
const closeTop = 48

// dialogPlace membuat dialog satu layar penuh, jadi tidak ada area luar
// yang bisa menutupnya. Menutup hanya lewat tombol ×.
func dialogPlace(backdrop, panel ui.Element) {
	backdrop.Style(s.Align(s.Stretch), s.Justify(s.Start), s.Padding(0))
	panel.Style(s.Width(s.Fill), s.MaxWidth(s.Fill), s.Height(s.Fill), s.Radius(0), s.BorderWidth(0), s.Padding(48, 20, 20, 20))
}

// pageTitle: judul halaman dengan garis bawah seperti desktop.
func pageTitle(text string) {
	ui.Column().Style(s.Shrink(0), s.Gap(8), s.Align(s.Stretch)).Children(func() {
		ui.Text(text).Style(s.FontSize(22), s.FontWeight(s.Bold))
		kit.Divider()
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
			d.icons.show("next")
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

// showGame membuka detail tanpa meninggalkan tab Favorit.
func (d *dashboard) showGame(id string) {
	d.openGame(id)
	if d.current.Peek() != "Favorit" {
		d.current.Set("Arcade")
	}
}
