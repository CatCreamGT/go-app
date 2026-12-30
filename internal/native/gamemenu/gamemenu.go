package gamemenu

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"rolive/internal/native/icons"
	"rolive/internal/native/kit"
	"rolive/locales"

	"github.com/egoist/mygo"
	style "github.com/egoist/mygo/style"
)

//go:embed menu.js
var menuJS string

func iconURIs() map[string]string {
	out := map[string]string{}
	for _, id := range []string{"rolive", "pad", "chat", "sync", "logout", "next"} {
		out[id] = icons.DataURI(id)
	}
	return out
}

func themeJSON() string {
	dark, id := kit.IsDark.Get(), kit.AccentID.Get()
	p, a := kit.PaletteFor(dark, id), kit.AccentOf(id)
	hex := func(c style.Color) string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }
	out, _ := json.Marshal(map[string]string{
		"card": hex(p.Card), "line": hex(p.Line), "text": hex(p.Text), "muted": hex(p.Muted),
		"from": a.GradFrom, "to": a.GradTo,
	})
	return string(out)
}

func menuText() map[string]string {
	out := map[string]string{}
	for _, key := range []string{
		"menuLabel", "menuGame", "menuHelp", "menuHelpText", "menuReload",
		"menuLeave", "menuResume", "menuCancel", "menuLeaveTitle", "menuLeaveAsk",
	} {
		out[key] = locales.Catalog.Say(key, nil)
	}
	return out
}

func Attach(base string, win *mygo.Window) {
	mygo.SetOrientations(mygo.OrientationAny)
	mygo.SystemBars.SetHidden(true)
	win.OnClosed(func() {
		mygo.SystemBars.SetHidden(false)
		mygo.SetOrientations(mygo.OrientationPortrait)
	})

	exit := base + "/__close"
	win.Page().OnWillNavigate(func(e *mygo.NavigateEvent) {
		if e.URL == exit {
			e.PreventDefault()
			win.Hide()
			win.Close()
		}
	})
	win.Page().OnDOMReady(func() {
		cfg, _ := json.Marshal(map[string]any{
			"exit": exit, "icons": iconURIs(), "theme": json.RawMessage(themeJSON()), "text": menuText(),
		})
		go win.Page().Eval("(" + menuJS + ")(" + string(cfg) + ")")
	})
}
