// Location: internal/native/app_account_check.go
package native

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"rolive/internal/native/kit"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	validAccount   = regexp.MustCompile(`^[A-Za-z0-9_.]{2,24}$`)
	accountFound   = map[string]bool{}
	accountChecked = ui.NewSignal(0)
	accountAsked   = map[string]time.Time{}
)

func lookupAccount(name string) (bool, error) {
	client := http.Client{Timeout: 10 * time.Second}
	res, err := client.Get("https://www.tiktok.com/oembed?url=" + url.QueryEscape("https://www.tiktok.com/@"+name))
	if err != nil {
		return false, err
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
		var got struct {
			AuthorURL string `json:"author_url"`
		}
		err = json.NewDecoder(res.Body).Decode(&got)
		return got.AuthorURL != "", err
	case http.StatusBadRequest, http.StatusNotFound:
		return false, nil
	}
	return false, errors.New("TikTok: " + res.Status)
}

func (d *dashboard) checkAccount(name string) {
	if _, done := accountFound[name]; done || !validAccount.MatchString(name) {
		return
	}
	if time.Since(accountAsked[name]) < time.Minute {
		return
	}
	accountAsked[name] = time.Now()
	var found bool
	d.async(func() (err error) {
		found, err = lookupAccount(name)
		return err
	}, func(err error) {
		if err != nil {
			return
		}
		accountFound[name] = found
		accountChecked.Set(accountChecked.Peek() + 1)
	})
}

func (d *dashboard) accountBadge() {
	ui.Dynamic(func() {
		tk := d.tiktok.Get()
		name := strings.TrimPrefix(tk.Username, "@")
		if name == "" {
			name = strings.TrimPrefix(d.state.Get().Settings.Tiktok.Username, "@")
		}
		if name == "" {
			return
		}
		live := tk.State == "live"
		if !live {
			d.checkAccount(name)
			accountChecked.Get()
			if !accountFound[name] {
				return
			}
		}
		label := "@" + name
		if live {
			label += " " + d.translate("tersambung")
		}
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Row().Style(s.Width(18), s.Height(18), s.Shrink(0), s.Radius(99), s.Align(s.Center), s.Justify(s.Center),
				s.Background(kit.GreenText), s.TextColor(kit.White)).Children(func() {
				ui.Text("✓").Style(s.FontSize(12), s.FontWeight(s.Bold))
			})
			ui.Text(label).Style(s.FontWeight(s.Bold), s.TextColor(kit.GreenText))
		})
	})
}
