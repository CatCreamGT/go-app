package native

import (
	"encoding/json"
	"regexp"
	"rolive/internal/native/kit"
	"slices"
	"strings"
	"time"

	"rolive/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Note struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Text  string `json:"text"`
	Time  int64  `json:"time"`
	Read  bool   `json:"read"`
}

type UIState struct {
	Favs       []string `json:"favs"`
	Recent     []string `json:"recent"`
	Notes      []Note   `json:"notes"`
	KnownGames []string `json:"knownGames"`
}

var tag = regexp.MustCompile(`<[^>]*>`)

func (c *Client) UI() (u UIState) {
	if raw, err := c.File("/api/ui"); err == nil {
		_ = json.Unmarshal(raw, &u)
	}
	return u
}

func (d *dashboard) toast(kind, title, text string) {
	d.ctx.AddToast(ui.Toast{Title: title, Description: text, Type: kind})
}

func (d *dashboard) fail(msg string) { d.toast("error", locales.Failed(), d.translate(msg)) }

func (d *dashboard) notify(id, title, text string) {
	text = strings.TrimSpace(tag.ReplaceAllString(text, " "))
	notes := slices.Clone(d.notes.Peek())
	i := slices.IndexFunc(notes, func(n Note) bool { return n.ID == id })
	if i >= 0 && notes[i].Title == title {
		return
	}
	note := Note{ID: id, Title: title, Text: text, Time: time.Now().UnixMilli()}
	if i >= 0 {
		notes[i] = note
	} else {
		notes = append([]Note{note}, notes...)
	}
	d.notes.Set(notes[:min(len(notes), 50)])
	d.toast("", title, text)
	d.saveUI(map[string]any{"notes": d.notes.Peek()})
}

func (d *dashboard) notifyUpdate(u Update) {
	if u.Version == "" || (u.Status != "ready" && u.Status != "downloading") {
		return
	}
	title := locales.UpdateAvailable(u.Version)
	if u.Status == "ready" {
		title = locales.UpdateReady(u.Version)
	}
	d.notify("update-"+u.Version, title, u.Notes)
}

func (d *dashboard) checkGames(known []string, games []Game) {
	ids := []string{}
	for _, g := range games {
		ids = append(ids, g.ID)
		if known != nil && !slices.Contains(known, g.ID) {
			d.notify("game-"+g.ID, locales.NewGame(g.Name), description(g))
		}
	}
	if len(ids) > 0 && !slices.Equal(known, ids) {
		d.saveUI(map[string]any{"knownGames": ids})
	}
}

func (d *dashboard) saveUI(patch map[string]any) {
	go func() {
		_ = d.client.Put("/api/ui", patch)
	}()
}

func (d *dashboard) unread(prefix string) (n int) {
	for _, note := range d.notes.Get() {
		if !note.Read && strings.HasPrefix(note.ID, prefix) {
			n++
		}
	}
	return n
}

func (d *dashboard) announce(t TikTok) {
	now, before := t.State, d.tiktok.Peek().State
	if before == "" || now == before {
		return
	}
	switch {
	case now == "live":
		d.toast("", locales.Success(), locales.TtConnected()+" @"+t.Username)
	case now == "reconnecting" && before == "live":
		d.toast("", locales.Warning(), locales.TtLost())
	case now == "error":
		d.toast("error", locales.TtFailed(), d.translate(t.Detail))
	case now == "idle" && before != "error":
		d.toast("", locales.Info(), locales.TtOff())
	}
}

func toasts() {
	ui.ToastViewportBase(func(v ui.Element) {
		v.Style(s.Position(s.Absolute), s.Right(16), s.Bottom(16), s.Width(340), s.Gap(8), s.Align(s.Stretch))
	}, func(t ui.ToastParts) {
		t.Root.Style(s.Padding(12, 14), s.Gap(4), s.Radius(12), s.BorderWidth(1),
			kit.Paint(func(p kit.Palette) s.Attr {
				return s.Of(s.Background(p.Card), s.BorderColor(p.Line), s.TextColor(p.Text))
			}))
		t.Root.Children(func() {
			title := ui.Text(t.Title).Style(s.FontWeight(s.Bold))
			if t.Type == "error" {
				title.Style(s.TextColor(s.Hex("#ef4444")))
			}
			if t.Description != "" {
				ui.Text(t.Description).Style(s.FontSize(12), kit.Muted())
			}
		})
	})
}
