// Location: internal/native/game_news.go
package native

import (
	"encoding/json"
	"fmt"
	"net/http"
	"rolive/internal/native/kit"
	"slices"
	"strings"
	"time"

	"rolive/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/netimage"
)

type News struct {
	Title, Body string
	TitleEn     string `json:"title_en"`
	BodyEn      string `json:"body_en"`
	Image       string `json:"image_url"`
	Game        string `json:"game_id"`
	Published   string `json:"published_at"`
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
				ui.Text(locales.NewsFailed()).Style(kit.Muted())
				return
			case items == nil:
				ui.Text(locales.Loading()).Style(kit.Muted())
				return
			case len(items) == 0:
				ui.Text(locales.NoNews()).Style(kit.Muted())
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
				ui.Column().Style(kit.Card, s.Shrink(0), s.Gap(8), s.Align(s.Start)).Children(func() {
					if strings.HasPrefix(n.Image, "https://") {
						netimage.Image(n.Image).Style(s.Width(420), s.Height(236), s.Radius(10))
					}
					ui.Text(title).Style(s.FontWeight(s.Bold))
					ui.Text(body).Style(kit.Muted())
					if slices.ContainsFunc(d.state.Get().Games, func(g Game) bool { return g.ID == n.Game }) {
						ui.Button(locales.ViewGame()).OnClick(d.gated(func() { d.openGame(n.Game) }))
					}
				})
			}
		})
	})
}
