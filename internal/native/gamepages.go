package native

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"rolive/locales"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/netimage"
)

type gameForm struct {
	id    string
	texts map[string]*ui.Signal[string]
	bools map[string]*ui.Signal[bool]
}

type News struct {
	Title, Body string
	TitleEn     string `json:"title_en"`
	BodyEn      string `json:"body_en"`
	Image       string `json:"image_url"`
	Game        string `json:"game_id"`
	Published   string `json:"published_at"`
}

func (d *dashboard) gamePage(body func()) {
	ui.ScrollView().Style(s.Grow(1), s.Padding(24, 28, 40), s.Gap(20), s.Align(s.Stretch)).Children(func() {
		page := d.current.Peek()
		title, note := page, ""
		switch page {
		case "Game":
			title, note = "Berita game", "Game baru, peta, penyesuaian, dan perbaikan."
		case "Suara & Tes":
			title, note = "Text-to-Speech", "Atur suara dan AI untuk live kamu."
		case "Preferensi":
			title, note = "Pengaturan umum", "Kelola akun TikTok dan tampilan aplikasi kamu"
		case "Arcade":
			title, note = "Game", "Mini game web ringan yang jalan di jendelanya sendiri."
		}
		ui.Dynamic(func() {
			d.state.Get() // follow the language
			pageHead(d.translate(title), d.translate(note))
		})
		body()
	})
}

// pageHead is the title of a page with the line under it.
func pageHead(title, note string) {
	ui.Column().Style(s.Shrink(0), s.Gap(6), s.Align(s.Stretch)).Children(func() {
		ui.Text(title).Style(s.FontSize(26), s.FontWeight(s.Bold))
		if note != "" {
			ui.Text(note).Style(muted())
		}
		ui.Box().Style(s.Height(1), s.Shrink(0), s.Margin(14, 0, 0, 0),
			paint(func(p palette) s.Attr { return s.Background(p.line) }))
	})
}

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
				row = GiftRow{a.Default.Gift, a.Default.MinDiamonds, true}
			}
			form.texts["gift."+a.ID] = ui.NewSignal(row.Gift)
			form.texts["min."+a.ID] = ui.NewSignal(strconv.Itoa(row.MinDiamonds))
			form.bools["on."+a.ID] = ui.NewSignal(row.Enabled)
		}
	}
	d.game.Set(form)
	d.current.Set("Arcade")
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
			if len(games) == 0 {
				ui.Text(locales.NoGames()).Style(muted())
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

// detail mirrors the React GameDetail.
func (d *dashboard) detail(g Game, form *gameForm) {
	ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Shrink(0), s.FontSize(13)).Children(func() {
		back := ui.Button("‹ " + locales.Games()).OnClick(func() { d.game.Set(nil) })
		back.Style(ghost, s.Padding(2, 4), s.FontWeight(s.Semibold), muted())
		ui.Text("/").Style(muted())
		ui.Text(g.Name).Style(s.FontWeight(s.Bold))
	})
	ui.Row().Style(card, s.Padding(16), s.Shrink(0), s.Gap(20), s.Align(s.Center)).Children(func() {
		ui.Box().Style(s.Width(400), s.Height(225), s.Radius(10), s.Align(s.Center), s.Justify(s.Center),
			paint(func(p palette) s.Attr { return s.Background(p.accentBg) })).Children(func() {
			if bitmap := d.thumbs.Get()[g.ID]; bitmap != nil {
				ui.Image(bitmap).Fit(ui.Cover).Style(s.Width(400), s.Height(225), s.Radius(10))
			} else if g.Name != "" {
				ui.Text(string([]rune(g.Name)[0])).Style(s.FontSize(56), s.FontWeight(s.Bold))
			}
			color := s.Hex("#ffffff")
			if slices.Contains(d.favorites.Get(), g.ID) {
				color = s.Hex("#ffc83d")
			}
			star := ui.Button("★").Label("Favorit").OnClick(d.gated(func() { d.toggleFavorite(g.ID) }))
			star.Style(ghost, s.Position(s.Absolute), s.Top(8), s.Right(8), s.Width(30), s.Height(30), s.Padding(0),
				s.Radius(99), s.FontSize(15), s.Background(s.RGB(0, 0, 0).Alpha(0.38)), s.TextColor(color))
		})
		ui.Column().Style(s.Grow(1), s.Width(0), s.Gap(8), s.Align(s.Start)).Children(func() {
			ui.Text(g.Name).Style(s.FontSize(22), s.FontWeight(s.Bold))
			meta := locales.VersionWord() + " " + g.Version
			if g.Aspect != "" {
				meta += " · " + locales.Screen() + " " + g.Aspect
			}
			ui.Text(meta).Style(s.FontSize(13), muted())
			if len(g.Tags) > 0 {
				ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
					for _, tag := range g.Tags {
						ui.Text(d.translate(tag)).Style(s.FontSize(12), s.Padding(2, 10), s.Radius(99),
							paint(func(p palette) s.Attr { return s.Of(s.Background(p.accentBg), s.TextColor(p.accent)) }))
					}
				})
			}
			ui.Text(d.translate(g.Description)).Style(s.FontSize(14), muted())
			url := g.URL
			if g.Type != "roblox" {
				url = "/games/" + g.ID + "/" + g.Entry
			}
			ui.Row().Style(s.Gap(8), s.Wrap(true), s.Margin(6, 0, 0, 0)).Children(func() {
				if g.Locked {
					button(locales.SubscribeToPlay(), true, d.gated(d.subscribe))
					return
				}
				button(locales.StartGame(), true, d.gated(func() { d.launch(url) }))
				if g.Type == "web" {
					button(locales.OpenOverlay(), false, d.gated(func() { d.launch(url + "?overlay=1") }))
					button(locales.CopyObs(), false, d.gated(func() {
						mygo.Clipboard.WriteText(d.client.base + url + "?overlay=1")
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

// button is the React ".btn", blue when primary.
func button(label string, primary bool, action func()) ui.Element {
	b := ui.Button(label).OnClick(action)
	b.Style(s.Padding(9, 16), s.Radius(8), s.BorderWidth(1), s.FontWeight(s.Semibold))
	if primary {
		b.Style(ui.GradientFill(grad), s.TextColor(s.Hex("#ffffff")), s.BorderColor(s.RGB(0, 0, 0).Alpha(0)))
	} else {
		b.Style(paint(func(p palette) s.Attr {
			return s.Of(s.Background(p.card), s.BorderColor(p.line), s.TextColor(p.text))
		}))
	}
	return b
}

func (d *dashboard) cardTitle(icon, text string) {
	ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
		d.icons.show(icon)
		ui.Text(text).Style(title)
	})
}

func (d *dashboard) gameSettings(g Game, form *gameForm) {
	values := func() map[string]any {
		out := map[string]any{}
		for _, def := range g.Settings {
			key := "set." + def.ID
			switch def.Type {
			case "boolean":
				out[def.ID] = form.bools[key].Get()
			case "number":
				if n, err := strconv.ParseFloat(form.texts[key].Get(), 64); err == nil {
					out[def.ID] = n
				} else {
					out[def.ID] = def.Default
				}
			default:
				out[def.ID] = form.texts[key].Get()
			}
		}
		return out
	}
	ui.Column().Style(card, s.Shrink(0), s.Gap(10), s.Align(s.Stretch)).Children(func() {
		d.cardTitle("gear", locales.GameSettings())
		ui.Row().Style(s.Gap(14), s.Wrap(true), s.Align(s.Start)).Children(func() {
			for _, def := range g.Settings {
				key := "set." + def.ID
				if def.Type == "boolean" {
					continue
				}
				ui.Column().Style(s.Width(220), s.Grow(1), s.Gap(4), s.Align(s.Stretch)).Children(func() {
					ui.Text(d.translate(def.Label)).Style(s.FontSize(12), muted())
					if def.Type == "select" {
						options, names := []string{}, map[string]string{}
						for _, o := range def.Options {
							options = append(options, o.Value)
							names[o.Value] = d.translate(o.Label)
						}
						ui.SelectNamed(form.texts[key], options, func(v string) string { return names[v] })
					} else {
						field(form.texts[key], "")
					}
					if def.Hint != "" {
						ui.Text(d.translate(def.Hint)).Style(s.FontSize(12), muted())
					}
				})
			}
		})
		for _, def := range g.Settings {
			if def.Type == "boolean" {
				divider()
				ui.Switch(form.bools["set."+def.ID], d.translate(def.Label))
			}
		}
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			button(locales.SaveSettingsBtn(), true, d.gated(func() {
				d.saveSettings(map[string]any{"gameSettings": map[string]any{g.ID: values()}})
			}))
			button(locales.Restore(), false, d.gated(func() {
				for _, def := range g.Settings {
					key := "set." + def.ID
					if def.Type == "boolean" {
						form.bools[key].Set(def.Default == true)
					} else {
						form.texts[key].Set(fmt.Sprint(def.Default))
					}
				}
			}))
			ui.Dynamic(func() {
				saved := maps.Clone(d.state.Get().Settings.GameSettings[g.ID])
				for _, def := range g.Settings {
					base, ok := saved[def.ID]
					if !ok {
						base = def.Default
					}
					if fmt.Sprint(values()[def.ID]) != fmt.Sprint(base) {
						ui.Text(locales.Unsaved()).Style(s.FontSize(12), s.TextColor(s.Hex("#f59e0b")))
						return
					}
				}
			})
		})
		ui.Text(locales.SettingsNote()).Style(s.FontSize(11), muted())
	})
}

func (d *dashboard) gameGifts(g Game, form *gameForm) {
	ui.Column().Style(card, s.Shrink(0), s.Gap(10), s.Align(s.Stretch)).Children(func() {
		d.cardTitle("gift", locales.ActionsGifts())
		for i, a := range g.Actions {
			if i > 0 {
				divider()
			}
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(d.translate(a.Label)).Style(s.Grow(1))
				field(form.texts["gift."+a.ID], locales.GiftName()).Style(s.Width(150))
				field(form.texts["min."+a.ID], "diamond").Style(s.Width(90))
				ui.Switch(form.bools["on."+a.ID], "")
			})
		}
		ui.Row().Children(func() {
			button(locales.SaveGifts(), true, d.gated(func() {
				mapping := maps.Clone(d.state.Peek().Settings.Mapping)
				if mapping == nil {
					mapping = map[string]map[string]GiftRow{}
				}
				rows := map[string]GiftRow{}
				for _, a := range g.Actions {
					least, _ := strconv.Atoi(form.texts["min."+a.ID].Peek())
					rows[a.ID] = GiftRow{form.texts["gift."+a.ID].Peek(), least, form.bools["on."+a.ID].Peek()}
				}
				mapping[g.ID] = rows
				d.saveSettings(map[string]any{"mapping": mapping})
			}))
		})
	})
}

func (d *dashboard) openNews() {
	d.current.Set("Game")
	d.news.Set(nil)
	d.newsFailed.Set(false)
	var auth struct{ URL, AnonKey string }
	_ = json.Unmarshal(d.auth, &auth)
	go func() {
		items := []News{}
		req, err := http.NewRequest(http.MethodGet, auth.URL+"/rest/v1/game_news?select=*&order=published_at.desc&limit=50", nil)
		if err == nil {
			req.Header.Set("apikey", auth.AnonKey)
			var res *http.Response
			if res, err = (&http.Client{Timeout: 15 * time.Second}).Do(req); err == nil {
				defer res.Body.Close()
				if res.StatusCode >= 300 {
					err = fmt.Errorf("HTTP %d", res.StatusCode)
				} else {
					err = json.NewDecoder(res.Body).Decode(&items)
				}
			}
		}
		d.ctx.Post(func() {
			if err != nil {
				d.newsFailed.Set(true)
				return
			}
			d.news.Set(items)
		})
	}()
}

func (d *dashboard) gameNews() {
	d.gamePage(func() {
		ui.Dynamic(func() {
			items := d.news.Get()
			switch {
			case d.newsFailed.Get():
				ui.Text(locales.NewsFailed()).Style(muted())
				return
			case items == nil:
				ui.Text(locales.Loading()).Style(muted())
				return
			case len(items) == 0:
				ui.Text(locales.NoNews()).Style(muted())
				return
			}
			en := d.state.Get().Settings.Voice["lang"] == "en"
			day := ""
			for _, n := range items {
				if len(n.Published) >= 10 && n.Published[:10] != day {
					day = n.Published[:10]
					if at, err := time.Parse("2006-01-02", day); err == nil {
						ui.Text(at.Format("02/01/2006")).Style(s.FontWeight(s.Bold))
					}
				}
				title, body := n.Title, n.Body
				if en && n.TitleEn != "" {
					title = n.TitleEn
				}
				if en && n.BodyEn != "" {
					body = n.BodyEn
				}
				ui.Column().Style(card, s.Shrink(0), s.Gap(8), s.Align(s.Start)).Children(func() {
					if strings.HasPrefix(n.Image, "https://") {
						netimage.Image(n.Image).Style(s.Width(420), s.Height(236), s.Radius(10))
					}
					ui.Text(title).Style(s.FontWeight(s.Bold))
					ui.Text(body).Style(muted())
					if slices.ContainsFunc(d.state.Get().Games, func(g Game) bool { return g.ID == n.Game }) {
						ui.Button(locales.ViewGame()).OnClick(d.gated(func() { d.openGame(n.Game) }))
					}
				})
			}
		})
	})
}

func (d *dashboard) soon(title string) {
	ui.ScrollView().Style(s.Grow(1), s.Padding(24, 28, 40), s.Align(s.Stretch)).Children(func() {
		ui.Column().Style(card, s.MinHeight(320), s.Shrink(0), s.Gap(10), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			d.badge("spark", 48, s.Of(ui.GradientFill(grad), s.TextColor(s.Hex("#ffffff"))))
			ui.Text(d.translate(title)).Style(s.FontSize(26), s.FontWeight(s.Bold))
			ui.Text(locales.ComingSoon()).Style(muted())
		})
	})
}
