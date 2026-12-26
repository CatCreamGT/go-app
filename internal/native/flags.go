package native

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"rolive/internal/native/kit"
)

var flags = map[string]*ui.SVG{
	"id": mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 30 30"><path d="M0 0h30v15H0z" fill="#e70011"/><path d="M0 15h30v15H0z" fill="#ffffff"/></svg>`),
	"en": mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="15 0 30 30"><path d="M0 0h60v30H0z" fill="#012169"/><path d="M0 0l60 30M60 0L0 30" stroke="#ffffff" stroke-width="6"/><path d="M0 0l60 30M60 0L0 30" stroke="#C8102E" stroke-width="3"/><path d="M30 0v30M0 15h60" stroke="#ffffff" stroke-width="10"/><path d="M30 0v30M0 15h60" stroke="#C8102E" stroke-width="6"/></svg>`),
}

func mustSVG(doc string) *ui.SVG {
	svg, err := ui.ParseSVG([]byte(doc))
	if err != nil {
		panic(err)
	}
	return svg
}

func flag(lang string) {
	svg, ok := flags[lang]
	if !ok {
		svg = flags["id"]
	}
	ui.Box().Style(s.Width(20), s.Height(20), s.Shrink(0), s.Radius(99),
		kit.Paint(func(p kit.Palette) s.Attr { return s.Of(s.BorderWidth(1), s.BorderColor(p.Line)) })).Children(func() {
		ui.Image(svg).Fit(ui.Cover).Style(s.Width(18), s.Height(18), s.Radius(99))
	})
}
