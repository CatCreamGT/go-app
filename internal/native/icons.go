// Location: internal/native/icons.go
package native

import (
	_ "embed"
	"regexp"
	"rolive/internal/native/kit"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var symbol = regexp.MustCompile(`(?s)<symbol id="([a-z]+)" viewBox="([^"]+)">(.*?)</symbol>`)

//go:embed images/atlas.png
var atlasPNG []byte

var atlas, _ = ui.DecodeBitmap(atlasPNG)

type iconColor func(kit.Palette) s.Color

func textColor(p kit.Palette) s.Color   { return p.Text }
func mutedColor(p kit.Palette) s.Color  { return p.Muted }
func accentColor(p kit.Palette) s.Color { return p.Accent }
func whiteColor(kit.Palette) s.Color    { return s.Hex("#ffffff") }

func goldColor(kit.Palette) s.Color { return s.Hex("#ffc83d") }

type icons struct {
	svgs map[string]*ui.SVG
}

func loadIcons(sprite []byte) icons {
	set := icons{map[string]*ui.SVG{}}
	for _, m := range symbol.FindAllSubmatch(sprite, -1) {
		doc := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="` + string(m[2]) + `" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">` + string(m[3]) + `</svg>`
		if svg, err := ui.ParseSVG([]byte(doc)); err == nil {
			set.svgs[string(m[1])] = svg
		}
	}
	if up, err := ui.ParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M6 15l6-6 6 6"/></svg>`)); err == nil {
		set.svgs["chevup"] = up
	}
	for id, path := range map[string]string{"logout": "M9 21H5a2 2 0 01-2-2V5a2 2 0 012-2h4M16 17l5-5-5-5M21 12H9", "next": "M9 5l7 7-7 7"} {
		if svg, err := ui.ParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="` + path + `"/></svg>`)); err == nil {
			set.svgs[id] = svg
		}
	}
	return set
}

// show menampilkan ikon dari atlas; kalau tidak ada di atlas, pakai SVG.
func (set icons) show(id string, color ...iconColor) {
	pos, ok := atlasTiles[id]
	if !ok || atlas == nil {
		if svg, ok := set.svgs[id]; ok {
			ui.Icon(svg).Style(s.Width(18), s.Height(18), s.Shrink(0))
		}
		return
	}
	pick := iconColor(textColor)
	if len(color) > 0 {
		pick = color[0]
	}
	// 4 px tepi tile dipotong supaya ikon tidak terlalu kecil.
	src := ui.Rect{X: float32(pos[0]*64 + 4), Y: float32(pos[1]*64 + 4), W: 56, H: 56}
	ui.Dynamic(func() {
		tint := pick(kit.Colors())
		ui.Box().Style(s.Width(20), s.Height(20), s.Shrink(0)).Draw(func(p *ui.Painter, r ui.Rect) {
			p.ImageRegion(atlas, src, r, ui.ImageOptions{Tint: tint})
		})
	})
}
