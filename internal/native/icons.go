// Location: internal/native/icons.go
package native

import (
	"regexp"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var symbol = regexp.MustCompile(`(?s)<symbol id="([a-z]+)" viewBox="([^"]+)">(.*?)</symbol>`)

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

func (set icons) show(id string) {
	if svg, ok := set.svgs[id]; ok {
		ui.Icon(svg).Style(s.Width(18), s.Height(18), s.Shrink(0))
	}
}
