// Location: internal/native/view_feed.go
package native

import (
	"fmt"
	"rolive/internal/native/icons"
	"rolive/internal/native/kit"
	"slices"
	"strings"

	"rolive/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/netimage"
	_ "golang.org/x/image/webp" // foto profil TikTok sering berformat webp
)

const feedLimit = 50

type row struct {
	Key int
	Event
}

func describe(e Event) string {
	switch e.Type {
	case "chat":
		return e.Message
	case "gift":
		return locales.SentGift(e.GiftName, fmt.Sprint(e.Count))
	case "follow":
		return locales.Followed()
	}
	return fmt.Sprintf("like x%d", e.Count)
}

func (d *dashboard) push(e Event) {
	d.readAloud(e)
	d.runEvent(e)
	if e.Type == "join" {
		return
	}
	if e.Type == "like" {
		d.likes.Update(func(n int) int { return n + e.Count })
	}
	d.seq++
	next := slices.Insert(slices.Clone(d.feed.Peek()), 0, row{d.seq, e})
	d.feed.Set(next[:min(len(next), feedLimit)])
}

func (d *dashboard) activity() {
	ui.Column().Style(kit.Card, s.Height(380), s.Shrink(0), s.Align(s.Stretch), s.Gap(14)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Shrink(0), s.FontSize(13), s.FontWeight(s.Bold), kit.Muted()).Children(func() {
			d.icons.Show("live", icons.Muted)
			ui.Text(locales.Activity()).Style(s.Grow(1))
			ui.Text(locales.NewestFirst()).Style(s.FontSize(12), s.Padding(5, 10), s.Radius(8),
				kit.Paint(func(p kit.Palette) s.Attr { return s.Background(p.Line) }))
		})
		ui.Show(ui.NewMemo(func() bool { return len(d.feed.Get()) == 0 }), func() {
			ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text(locales.NoActivity()).Style(s.FontSize(13), kit.Muted())
			})
		}, func() {
			ui.ScrollView().Style(s.Grow(1), s.Gap(8), s.Align(s.Stretch)).Children(func() {
				ui.For(d.feed, func(r row) int { return r.Key }, feedRow)
			})
		})
	})
}

func feedRow(r row) {
	ui.Row().Style(s.Gap(12), s.Shrink(0), s.Align(s.Center), s.Padding(8, 12), s.Radius(10),
		kit.Paint(func(p kit.Palette) s.Attr { return s.Background(p.Panel) })).Children(func() {
		ui.Row().Style(s.Width(32), s.Height(32), s.Shrink(0), s.Radius(99), s.Align(s.Center), s.Justify(s.Center),
			s.FontSize(13), s.FontWeight(s.Bold), kit.Muted(),
			kit.Paint(func(p kit.Palette) s.Attr { return s.Background(p.Line) })).Children(func() {
			if letters := []rune(r.Sender); len(letters) > 0 {
				ui.Text(strings.ToUpper(string(letters[0])))
			}
			if strings.HasPrefix(r.Avatar, "https://") {
				netimage.Image(r.Avatar).Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Width(32), s.Height(32), s.Radius(99))
			}
		})
		ui.Column().Style(s.Shrink(1), s.Gap(2)).Children(func() {
			// Username tampil utama; nama tampilan (sering penuh emoji) di bawahnya.
			name := r.SenderUID
			if name == "" {
				name = r.Sender
			}
			ui.Text("@" + name).Style(s.FontWeight(s.Bold))
			if r.Sender != name {
				ui.Text(r.Sender).Style(s.FontSize(11), kit.Muted())
			}
		})
		ui.Row().Style(s.Grow(1), s.Justify(s.End)).Children(func() {
			text := ui.Text(describe(r.Event))
			if r.Type == "chat" {
				text.Style(s.Grow(1))
			}
			if r.Type == "gift" && strings.HasPrefix(r.GiftImage, "https://") {
				netimage.Image(r.GiftImage).Style(s.Width(24), s.Height(24), s.Margin(0, 0, 0, 8))
			}
		})
	})
}
