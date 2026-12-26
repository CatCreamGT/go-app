package native

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"rolive/internal/native/kit"
	"strconv"
	"strings"
	"time"
	"unicode"

	"rolive/locales"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const codeLength = 8

type loginForm struct {
	open, sent, busy   *ui.Signal[bool]
	email, code, fault *ui.Signal[string]
	wait               *ui.Signal[int]
	round              *ui.Signal[int]
}

func newLoginForm() loginForm {
	return loginForm{ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false),
		ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(0), ui.NewSignal(0)}
}

func (d *dashboard) countdown(seconds int) {
	round := d.login.round.Peek() + 1
	d.login.round.Set(round)
	d.login.wait.Set(seconds)
	go func() {
		for left := seconds - 1; left >= 0; left-- {
			time.Sleep(time.Second)
			d.ctx.Post(func() {
				if d.login.round.Peek() == round {
					d.login.wait.Set(left)
				}
			})
		}
	}()
}

func digits(text string) string {
	out := strings.Map(func(r rune) rune {
		if r < unicode.MaxASCII && unicode.IsDigit(r) {
			return r
		}
		return -1
	}, text)
	return out[:min(len(out), codeLength)]
}

// supabase calls the auth API. The anon key is public.
func (d *dashboard) supabase(path string, body any) (refresh string, err error) {
	var auth struct{ URL, AnonKey string }
	if err := json.Unmarshal(d.auth, &auth); err != nil {
		return "", err
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequest(http.MethodPost, auth.URL+"/auth/v1/"+path, bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	req.Header.Set("apikey", auth.AnonKey)
	req.Header.Set("Content-Type", "application/json")
	res, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return "", errors.New(locales.TryAgain())
	}
	defer res.Body.Close()
	var reply struct {
		Msg         string `json:"msg"`
		Description string `json:"error_description"`
		Refresh     string `json:"refresh_token"`
	}
	_ = json.NewDecoder(res.Body).Decode(&reply)
	if res.StatusCode >= 300 {
		message := reply.Msg
		if message == "" {
			message = reply.Description
		}
		if message == "" {
			message = locales.TryAgain()
		}
		return "", errors.New(message)
	}
	return reply.Refresh, nil
}

// submit runs task off the UI and done back on it when the task succeeds.
func (d *dashboard) submit(task func() error, done func()) {
	d.login.busy.Set(true)
	d.login.fault.Set("")
	d.async(task, func(err error) {
		d.login.busy.Set(false)
		if err != nil {
			d.login.fault.Set(d.translate(err.Error()))
			return
		}
		done()
	})
}

func (d *dashboard) sendCode() {
	email := strings.TrimSpace(d.login.email.Peek())
	if email == "" || d.login.busy.Peek() {
		return
	}
	d.submit(func() error {
		_, err := d.supabase("otp", map[string]any{"email": email, "create_user": true})
		return err
	}, func() {
		d.login.sent.Set(true)
		d.countdown(60)
	})
}

func (d *dashboard) verifyCode() {
	email, code := strings.TrimSpace(d.login.email.Peek()), digits(d.login.code.Peek())
	if len(code) != codeLength || d.login.busy.Peek() {
		return
	}
	d.submit(func() error {
		refresh, err := d.supabase("verify", map[string]any{"type": "email", "email": email, "token": code})
		if err != nil {
			return err
		}
		if err := d.client.Post("/api/license/session", map[string]string{"refreshToken": refresh}); err != nil {
			return err
		}
		d.load()
		return nil
	}, func() {
		d.login.open.Set(false)
		d.resetLogin()
	})
}

func (d *dashboard) resetLogin() {
	d.login.sent.Set(false)
	d.login.code.Set("")
	d.login.fault.Set("")
}

// loginDialog mirrors the React AuthGate dialog.
func (d *dashboard) loginDialog() {
	ui.DialogBase(d.login.open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.6)))
		look := []s.Attr{s.Width(360), s.MaxWidth(s.Fill), s.Padding(24), s.Gap(12), s.Radius(12), s.BorderWidth(1), s.Align(s.Stretch),
			kit.Paint(func(p kit.Palette) s.Attr {
				return s.Of(s.Background(p.Card), s.BorderColor(p.Line), s.TextColor(p.Text))
			})}
		dialogFrame(backdrop, panel, look, func() {
			ui.Text(locales.SignIn()).Style(s.FontSize(21), s.FontWeight(s.Bold))
			ui.Text(locales.LoginNote()).Style(s.FontSize(14))
			ui.Dynamic(func() {
				ui.Column().Style(s.Gap(12), s.Align(s.Stretch)).Children(d.loginFields)
			})
			x := ui.Button("×").Label(locales.Close()).OnClick(func() { d.login.open.Set(false) })
			x.Style(kit.Ghost, s.Position(s.Absolute), s.Top(10), s.Right(10), s.Padding(0, 6), s.FontSize(22))
		})
	})
}

func (d *dashboard) loginFields() {
	sent, busy := d.login.sent.Get(), d.login.busy.Get()
	email := field(d.login.email, "Email")
	email.OnSubmit(d.sendCode)
	email.Disabled(sent)
	email.Style(s.Padding(8, 10), s.Radius(8), s.BorderWidth(1),
		kit.Paint(func(p kit.Palette) s.Attr { return s.Of(s.Background(p.Panel), s.BorderColor(p.Line)) }))
	if sent {
		// The boxes fill with the theme's Surface; match them to the card.
		theme := *d.ctx.Theme()
		theme.Surface = kit.Colors().Card
		ui.Themed(&theme).Style(s.Align(s.Stretch), s.Background(kit.Colors().Card)).Children(func() {
			ui.Row().Style(s.Justify(s.Center)).Children(func() {
				code := ui.OneTimeCodeInput(d.login.code).Length(codeLength).OnSubmit(d.verifyCode)
				code.Label(locales.EmailCode()).AutoFocus()
				code.Style(s.Gap(6), s.Radius(6), s.FontSize(17),
					kit.Paint(func(p kit.Palette) s.Attr {
						return s.Of(s.Background(p.Card), s.BorderColor(p.Text), s.TextColor(p.Text))
					}))
			})
		})
		outline(locales.PasteCode(), busy, func() { d.login.code.Set(digits(mygo.Clipboard.ReadText())) })
	}
	if fault := d.login.fault.Get(); fault != "" {
		ui.Text(fault).Style(s.FontSize(14))
	}
	// Dynamic sendiri: kalau isi email dibaca di luar, tiap ketikan membuat ulang
	// input, fokus hilang, dan keyboard menutup.
	ui.Dynamic(func() {
		label, action := locales.SendCode(), d.sendCode
		ready := strings.TrimSpace(d.login.email.Get()) != ""
		if sent {
			label, action = locales.Verify(), d.verifyCode
			ready = len(d.login.code.Get()) == codeLength
		}
		if busy {
			label = locales.Processing()
		}
		off := busy || !ready
		submit := ui.Button(label).OnClick(action).Disabled(off)
		submit.Style(s.BorderWidth(0), s.Radius(8), s.Padding(10, 16), s.FontWeight(s.Bold),
			s.Background(s.Hex("#16a34a")), s.TextColor(s.Hex("#ffffff")))
		if off {
			submit.Style(s.Opacity(0.5))
		}
	})
	if sent {
		ui.Dynamic(func() {
			label, wait := locales.ChangeEmail(), d.login.wait.Get()
			if wait > 0 {
				label += " (" + strconv.Itoa(wait) + "s)"
			}
			outline(label, busy || wait > 0, d.resetLogin)
		})
	}
}

// outline is the React ".ghost" button.
func outline(label string, off bool, action func()) {
	b := ui.Button(label).OnClick(action).Disabled(off)
	b.Style(s.Radius(8), s.Padding(8, 14), s.BorderWidth(1), s.FontWeight(s.Semibold),
		kit.Paint(func(p kit.Palette) s.Attr { return s.Of(s.Background(p.Card), s.BorderColor(p.Line)) }))
}
