package gamemenu

import (
	"log"
	"net/url"
	"strconv"
	"strings"

	"rolive/internal/native/api"
	"rolive/internal/native/giftart"
	"rolive/internal/native/kit"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type action struct {
	label, gift string
	diamonds    int
}

type info struct {
	name, description string
	thumb             *ui.Bitmap
	actions           []action
}

func load(page string) (*info, error) {
	u, err := url.Parse(page)
	if err != nil {
		return nil, err
	}
	id, _, _ := strings.Cut(strings.TrimPrefix(u.Path, "/games/"), "/")
	client := api.NewClient(u.Scheme + "://" + u.Host)
	state, err := client.State()
	if err != nil {
		return nil, err
	}
	for _, g := range state.Games {
		if g.ID != id {
			continue
		}
		lang, _ := state.Settings.Voice["lang"].(string)
		pick := func(id, en string) string {
			if lang == "en" && en != "" {
				return en
			}
			return id
		}
		out := &info{name: g.Name, description: pick(g.Description, g.DescriptionEn)}
		if raw, err := client.File("/games/" + g.ID + "/" + g.Thumb); err == nil {
			out.thumb, _ = ui.DecodeBitmap(raw)
		}
		for _, a := range g.Actions {
			row := api.GiftRow{Gift: a.Default.Gift, MinDiamonds: a.Default.MinDiamonds, Enabled: true}
			if saved, ok := state.Settings.Mapping[g.ID][a.ID]; ok {
				row = saved
			}
			if row.Enabled {
				out.actions = append(out.actions, action{pick(a.Label, a.LabelEn), row.Gift, row.MinDiamonds})
			}
		}
		return out, nil
	}
	return nil, nil
}

func (m *menu) refresh() {
	go func() {
		got, err := load(m.url)
		if err != nil {
			log.Println("menu game:", err)
			return
		}
		m.ctx.Post(func() { m.info.Set(got) })
	}()
}

func (m *menu) gameTab() {
	g := m.info.Get()
	if g == nil {
		ui.Text(m.title.Get())
		return
	}
	ui.Row().Style(s.Gap(12), s.Shrink(0), s.Align(s.Center)).Children(func() {
		if g.thumb != nil {
			ui.Image(g.thumb).Fit(ui.Cover).Style(s.Width(56), s.Height(56), s.Radius(10), s.Shrink(0))
		}
		ui.Column().Style(s.Grow(1), s.Width(0), s.Gap(2)).Children(func() {
			ui.Text(g.name).Style(s.FontSize(18), s.FontWeight(s.Bold))
			ui.Text(g.description).Style(kit.Muted(), s.FontSize(13))
		})
	})
	ui.Row().Style(s.Gap(10), s.Shrink(0), s.Wrap(true), s.Align(s.Stretch)).Children(func() {
		for _, a := range g.actions {
			actionCard(a)
		}
	})
}

func actionCard(a action) {
	ui.Row().Style(s.Grow(1), s.Basis(260), s.Gap(10), s.Padding(10), s.Radius(12), s.Align(s.Center),
		s.Background(s.RGBA(128, 128, 128, 0.12))).Children(func() {
		giftart.Show(a.gift, 44)
		ui.Column().Style(s.Grow(1), s.Width(0), s.Gap(2)).Children(func() {
			ui.Text(a.label).Style(s.FontWeight(s.Bold))
			detail := a.gift
			if a.diamonds > 0 {
				if detail != "" {
					detail += "  •  "
				}
				detail += strconv.Itoa(a.diamonds) + " diamond"
			}
			ui.Text(detail).Style(kit.Muted(), s.FontSize(13))
		})
	})
}
