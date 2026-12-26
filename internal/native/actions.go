// Location: internal/native/actions.go
package native

import (
	"maps"

	"rolive/locales"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func busy(state string) bool {
	return state == "live" || state == "connecting" || state == "reconnecting"
}

func (d *dashboard) load() {
	got, err := d.client.State()
	saved := d.client.UI()
	thumbs := map[string]*ui.Bitmap{}
	for _, g := range got.Games {
		if g.Thumb == "" {
			continue
		}
		if raw, err := d.client.File("/games/" + g.ID + "/" + g.Thumb); err == nil {
			if bitmap, err := ui.DecodeBitmap(raw); err == nil {
				thumbs[g.ID] = bitmap
			}
		}
	}
	d.ctx.Post(func() {
		d.thumbs.Set(thumbs)
		if err != nil {
			d.fail(err.Error())
			return
		}
		d.state.Set(got)
		d.applyLook()
		d.update.Set(got.Update)
		d.favorites.Set(saved.Favs)
		d.recent.Set(saved.Recent)
		d.notes.Set(saved.Notes)
		lang, _ := got.Settings.Voice["lang"].(string)
		if lang == "" {
			lang = "id"
		}
		mygo.App.SetLocale(lang)
		d.checkGames(saved.KnownGames, got.Games)
		d.notifyUpdate(got.Update)
		if d.name.Peek() == "" {
			d.name.Set(got.Settings.Tiktok.Username)
		}
	})
}

func (d *dashboard) signedIn() bool {
	if d.state.Peek().License.SignedIn {
		return true
	}
	d.login.open.Set(true)
	return false
}

func (d *dashboard) connect() {
	if !d.signedIn() {
		return
	}
	path, body := "/api/tiktok/connect", map[string]string{"username": d.name.Peek()}
	if busy(d.tiktok.Peek().State) {
		path, body = "/api/tiktok/disconnect", map[string]string{}
	} else if d.name.Peek() == "" {
		d.toast("", locales.Warning(), locales.UsernameFirst())
		return
	}
	go func() {
		if err := d.client.Post(path, body); err != nil {
			d.ctx.Post(func() { d.fail(err.Error()) })
		}
	}()
}

func (d *dashboard) send(path string) {
	go func() {
		if err := d.client.Post(path, map[string]string{}); err != nil {
			d.ctx.Post(func() { d.fail(err.Error()) })
		} else if path == "/api/update/check" {
			d.ctx.Post(func() {
				if d.update.Peek().Status == "latest" {
					d.toast("", locales.Info(), locales.UpToDate())
				}
			})
		}
	}()
}

func (d *dashboard) gated(action func()) func() {
	return func() {
		if d.signedIn() {
			action()
		}
	}
}

func (d *dashboard) logout() {
	d.send("/api/license/logout")
}

func (d *dashboard) setLang(lang string) {
	voice := maps.Clone(d.state.Peek().Settings.Voice)
	if voice == nil {
		voice = map[string]any{}
	}
	voice["lang"] = lang
	mygo.App.SetLocale(lang)
	go func() {
		err := d.client.Put("/api/settings", map[string]any{"voice": voice})
		if err == nil {
			d.load()
		}
		d.ctx.Post(func() {
			if err != nil {
				d.fail(err.Error())
				return
			}
			d.toast("", locales.Success(), locales.Saved())
		})
	}()
}
