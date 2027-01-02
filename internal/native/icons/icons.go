// Location: internal/native/icons/icons.go
package icons

import (
	_ "embed"
	"regexp"
	"rolive/internal/native/kit"
	"rolive/resources"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var symbol = regexp.MustCompile(`(?s)<symbol id="([a-z]+)" viewBox="([^"]+)">(.*?)</symbol>`)
var atlas, _ = ui.DecodeBitmap(resources.IconApp)

type Color func(kit.Palette) s.Color

func Text(p kit.Palette) s.Color   { return p.Text }
func Muted(p kit.Palette) s.Color  { return p.Muted }
func Accent(p kit.Palette) s.Color { return p.Accent }
func White(kit.Palette) s.Color    { return kit.White }

func Gold(kit.Palette) s.Color { return kit.Gold }

type Set struct {
	svgs map[string]*ui.SVG
}

func Load(sprite []byte) Set {
	set := Set{map[string]*ui.SVG{}}
	for _, m := range symbol.FindAllSubmatch(sprite, -1) {
		doc := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="` + string(m[2]) + `" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">` + string(m[3]) + `</svg>`
		if svg, err := ui.ParseSVG([]byte(doc)); err == nil {
			set.svgs[string(m[1])] = svg
		}
	}
	if up, err := ui.ParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M6 15l6-6 6 6"/></svg>`)); err == nil {
		set.svgs["chevup"] = up
	}
	for id, path := range map[string]string{"phone": "M7 3h10a1 1 0 011 1v16a1 1 0 01-1 1H7a1 1 0 01-1-1V4a1 1 0 011-1zM11 18h2", "copy": "M9 9h11v11H9zM5 15H4V4h11v1", "grip": "M9 6h.01M9 12h.01M9 18h.01M15 6h.01M15 12h.01M15 18h.01", "play": "M7 5l12 7-12 7z", "edit": "M12 20h9M16.5 3.5a2.1 2.1 0 013 3L7 19l-4 1 1-4z", "trash": "M3 6h18M8 6V4h8v2M6 6l1 14h10l1-14M10 11v5M14 11v5", "logout": "M9 21H5a2 2 0 01-2-2V5a2 2 0 012-2h4M16 17l5-5-5-5M21 12H9", "search": "M11 4a7 7 0 100 14 7 7 0 000-14zM21 21l-5-5", "download": "M12 3v12M7 10l5 5 5-5M4 21h16", "clock": "M12 3a9 9 0 100 18 9 9 0 000-18zM12 7v5l3 2", "next": "M9 5l7 7-7 7", "check": "M4 12l5 5L20 6"} {
		if svg, err := ui.ParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="` + path + `"/></svg>`)); err == nil {
			set.svgs[id] = svg
		}
	}
	return set
}

// Show menampilkan ikon dari atlas; kalau tidak ada di atlas, pakai SVG.
func (set Set) Show(id string, color ...Color) {
	set.Sized(id, 20, color...)
}

func (set Set) Sized(id string, size float32, color ...Color) {
	pos, ok := atlasTiles[id]
	if !ok || atlas == nil {
		if svg, ok := set.svgs[id]; ok {
			pick := Color(Text)
			if len(color) > 0 {
				pick = color[0]
			}
			ui.Dynamic(func() {
				ui.Icon(svg).Style(s.Width(size), s.Height(size), s.Shrink(0), s.TextColor(pick(kit.Colors())))
			})
		}
		return
	}
	pick := Color(Text)
	if len(color) > 0 {
		pick = color[0]
	}
	// 4 px tepi tile dipotong supaya ikon tidak terlalu kecil.
	src := ui.Rect{X: float32(pos[0]*64 + 4), Y: float32(pos[1]*64 + 4), W: 56, H: 56}
	ui.Dynamic(func() {
		tint := pick(kit.Colors())
		ui.Box().Style(s.Width(size), s.Height(size), s.Shrink(0)).Draw(func(p *ui.Painter, r ui.Rect) {
			p.ImageRegion(atlas, src, r, ui.ImageOptions{Tint: tint})
		})
	})
}
