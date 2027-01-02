// Location: internal/native/api/client.go
package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/cookiejar"
	"rolive/internal/actions"
	"rolive/internal/chattts"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

type Game struct {
	ID, Name, Version, Type, URL, Entry string
	Description, Thumb                  string
	DescriptionEn                       string `json:"description_en"`
	Locked                              bool
	Category                            string
	Aspect                              string
	Developer                           string
	Platforms                           []string
	Tags                                []string
	Settings                            []GameSetting
	Actions                             []GameAction
	Capabilities                        struct{ VoicePresets []string }
}

type GameSetting struct {
	ID, Label, Hint, Type string
	LabelEn               string `json:"label_en"`
	HintEn                string `json:"hint_en"`
	Default               any
	Options               []struct {
		Value, Label string
		LabelEn      string `json:"label_en"`
	}
}

type GameAction struct {
	ID, Label string
	LabelEn   string `json:"label_en"`
	Default   GiftRow
}

type GiftRow struct {
	Gift        string `json:"gift"`
	MinDiamonds int    `json:"minDiamonds"`
	Enabled     bool   `json:"enabled"`
}

type Update struct {
	Status, Version, Error, Notes string
	Percent                       int
}

type VoiceRole struct {
	ID, Label string
	Defs      map[string]string
}

type State struct {
	VoiceCatalog struct {
		Roles   []VoiceRole
		Presets []struct{ ID, Label, Lang string }
	}
	Version string
	Update  Update
	Games   []Game
	License struct {
		SignedIn, Active bool
		Email, Plan      string
		ExpiresAt        int64
		DeviceFull       bool
	}
	Settings struct {
		Reader  chattts.Config
		Actions actions.Config
		Tiktok  struct {
			Username      string
			HasSignApiKey bool
		}
		AI struct {
			Provider, Model, Endpoint string
			HasApiKey                 bool
		}
		Voice        map[string]any
		Mapping      map[string]map[string]GiftRow
		GameSettings map[string]map[string]any
	}
}

type TikTok struct {
	State, Detail, Username string
	Viewers                 int
}

type Event struct {
	Type, Sender, Message, GiftName string
	SenderUID                       string
	Follower, Moderator             bool
	Subscriber, Gifter              bool
	Count                           int
	Diamonds                        int
	IsFinal, Sim                    bool
	Avatar, GiftImage               string
}

type Message struct {
	T      string
	Status struct{ Tiktok TikTok }
	Ev     Event
	Update json.RawMessage
}

type Client struct {
	base string
	http *http.Client
}

func NewClient(base string) *Client {
	jar, _ := cookiejar.New(nil)
	return &Client{base: base, http: &http.Client{Jar: jar, Timeout: 30 * time.Second}}
}

func (c *Client) State() (s State, err error) {
	res, err := c.http.Get(c.base + "/")
	if err != nil {
		return s, err
	}
	res.Body.Close()
	res, err = c.http.Get(c.base + "/api/state")
	if err != nil {
		return s, err
	}
	defer res.Body.Close()
	return s, json.NewDecoder(res.Body).Decode(&s)
}

func (c *Client) File(path string) ([]byte, error) {
	res, err := c.http.Get(c.base + path)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, errors.New(res.Status)
	}
	return io.ReadAll(io.LimitReader(res.Body, 4<<20))
}

func (c *Client) Post(path string, body any) error {
	return c.send(http.MethodPost, path, body)
}

func (c *Client) Put(path string, body any) error {
	return c.send(http.MethodPut, path, body)
}

// Fetch posts body and returns the raw answer, such as audio or JSON.
func (c *Client) Fetch(path string, body any) ([]byte, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	res, err := c.http.Post(c.base+path, "application/json", bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 16<<20))
	if err == nil && res.StatusCode >= 300 {
		var fault struct{ Error string }
		if json.Unmarshal(data, &fault); fault.Error == "" {
			fault.Error = res.Status
		}
		err = errors.New(fault.Error)
	}
	return data, err
}

func (c *Client) send(method, path string, body any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(method, c.base+path, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode < 300 {
		return nil
	}
	var fail struct{ Error string }
	if json.NewDecoder(res.Body).Decode(&fail) != nil || fail.Error == "" {
		fail.Error = "Permintaan gagal"
	}
	return errors.New(fail.Error)
}

func (c *Client) Listen(handle func(Message)) {
	url := "ws" + strings.TrimPrefix(c.base, "http") + "/ws"
	for ; ; time.Sleep(time.Second) {
		conn, _, err := websocket.DefaultDialer.Dial(url, nil)
		if err != nil {
			continue
		}
		for {
			var m Message
			if conn.ReadJSON(&m) != nil {
				break
			}
			handle(m)
		}
		conn.Close()
	}
}

// Base adalah alamat server lokal.
func (c *Client) Base() string { return c.base }

type Note struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Text  string `json:"text"`
	Time  int64  `json:"time"`
	Read  bool   `json:"read"`
}

type UIState struct {
	Favs       []string `json:"favs"`
	Recent     []string `json:"recent"`
	Notes      []Note   `json:"notes"`
	KnownGames []string `json:"knownGames"`
	KnownNews  []string `json:"knownNews"`
	KnownSub   string   `json:"knownSub"`
}

func (c *Client) UI() (u UIState) {
	if raw, err := c.File("/api/ui"); err == nil {
		_ = json.Unmarshal(raw, &u)
	}
	return u
}
