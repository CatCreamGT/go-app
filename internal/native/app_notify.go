package native

import (
	"fmt"
	"log"
	"regexp"
	"rolive/internal/native/kit"
	"slices"
	"strings"
	"time"

	"rolive/locales"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var tag = regexp.MustCompile(`<[^>]*>`)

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
	go systemNotify(id, title, text)
	d.saveUI(map[string]any{"notes": d.notes.Peek()})
}

// systemNotify menampilkan notifikasi bawaan Windows atau Android.
func systemNotify(id, title, text string) {
	if err := mygo.NewNotification(mygo.NotificationOptions{ID: id, Title: title, Body: text}).Show(); err != nil {
		log.Println("notifikasi:", err)
	}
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
			d.notify("game-"+g.ID, locales.NewGame(g.Name), d.description(g))
		}
	}
	if len(ids) > 0 && !slices.Equal(known, ids) {
		d.saveUI(map[string]any{"knownGames": ids})
	}
}

// checkPlan mengingatkan sisa langganan 7, 3, 1 hari, dan saat habis.
// known menyimpan peringatan terakhir supaya tidak berulang.
func (d *dashboard) checkPlan(known string) {
	l := d.state.Peek().License
	if !l.SignedIn || l.ExpiresAt == 0 {
		return
	}
	left := time.Until(time.UnixMilli(l.ExpiresAt))
	stage, title := -1, ""
	switch {
	case left <= 0:
		stage, title = 0, d.translate("Langganan sudah habis")
	case !l.Active:
		return
	case left <= 24*time.Hour:
		stage, title = 1, d.translate("Langganan tinggal 1 hari")
	case left <= 3*24*time.Hour:
		stage, title = 3, d.translate("Langganan tinggal 3 hari")
	case left <= 7*24*time.Hour:
		stage, title = 7, d.translate("Langganan tinggal 7 hari")
	default:
		return
	}
	id := fmt.Sprintf("sub-%d-%d", l.ExpiresAt, stage)
	if id == known {
		return
	}
	d.notify(id, title, d.translate("Perpanjang supaya game tetap bisa dimainkan."))
	d.saveUI(map[string]any{"knownSub": id})
}

// liveLost memberi notifikasi saat koneksi TikTok LIVE putus.
func (d *dashboard) liveLost(text string) {
	d.notify(fmt.Sprintf("live-%d", time.Now().UnixMilli()), d.translate("TikTok LIVE terputus"), text)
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
		d.liveLost(locales.TtLost())
	case now == "error" && before == "live":
		d.liveLost(d.translate(t.Detail))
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
				title.Style(s.TextColor(kit.Red))
			}
			if t.Description != "" {
				ui.Text(t.Description).Style(s.FontSize(12), kit.Muted())
			}
		})
	})
}
