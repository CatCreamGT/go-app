// Location: internal/server/games.go
package server

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"path"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"rolive/internal/events"
	"rolive/internal/game"
	"rolive/internal/gifts"
	"rolive/internal/tts"
)

var gameID = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)

type client struct {
	game string
	out  chan any
}

// hub menyimpan halaman game yang sedang tersambung.
type hub struct {
	mu      sync.Mutex
	clients map[*client]bool
}

// send tidak menunggu: client yang macet kehilangan pesan, bukan menahan live.
func send(c *client, msg any) {
	select {
	case c.out <- msg:
	default:
	}
}

func (s *server) manifest(id string) (game.Manifest, bool) {
	var m game.Manifest
	if !gameID.MatchString(id) {
		return m, false
	}
	raw, err := fs.ReadFile(s.Web, path.Join("games", id, "manifest.json"))
	return m, err == nil && json.Unmarshal(raw, &m) == nil
}

// dispatch meneruskan event ke semua game, plus aksi kalau gift-nya cocok.
func (s *server) dispatch(e events.Event) {
	if e.Type == "gift" && !e.Sim {
		gifts.Save(e.GiftName, e.GiftImage)
	}
	mapping := s.Settings.Mapping()
	s.hub.mu.Lock()
	defer s.hub.mu.Unlock()
	for c := range s.hub.clients {
		send(c, map[string]any{"t": "event", "ev": e})
		if m, ok := s.manifest(c.game); ok {
			if id := m.Action(mapping[c.game], e); id != "" {
				send(c, map[string]any{"t": "action", "id": id, "ev": e})
			}
		}
	}
}

func (s *server) gameValues(c *client) {
	if m, ok := s.manifest(c.game); ok && len(m.Settings) > 0 {
		send(c, map[string]any{"t": "gamesettings", "game": c.game,
			"values": m.Values(s.Settings.Game(c.game))})
	}
}

// settingsChanged mengirim nilai baru ke game yang sedang jalan.
func (s *server) settingsChanged() {
	s.hub.mu.Lock()
	defer s.hub.mu.Unlock()
	for c := range s.hub.clients {
		s.gameValues(c)
	}
}

// speechLang adalah bahasa NPC: mengikuti suara default kalau dipilih,
// kalau tidak mengikuti bahasa tampilan.
func (s *server) speechLang() string {
	v := s.Settings.Voice()
	if lang := tts.Lang(v.Default); lang != "" {
		return lang
	}
	return v.Lang
}

func (s *server) status() map[string]any {
	v, lang := s.Settings.Voice(), s.speechLang()
	out := map[string]any{"ai": map[string]any{"provider": s.ai.Provider()}, "voice": map[string]any{
		"lang": lang, "roles": tts.ResolveRoles(v.Roles, lang), "fallback": v.Fallback}}
	if s.Live != nil {
		out["tiktok"], _, _ = s.Live.Since(0)
	}
	return out
}

// ws melayani lobby dan SDK game. Upgrader bawaan menolak Origin dari situs lain.
func (s *server) ws(w http.ResponseWriter, r *http.Request) {
	conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
	if err != nil {
		return
	}
	c := &client{out: make(chan any, 100)}
	s.hub.mu.Lock()
	s.hub.clients[c] = true
	s.hub.mu.Unlock()
	done := make(chan struct{})

	go func() { // satu-satunya penulis
		defer conn.Close()
		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		var last map[string]any
		license := s.License.View()
		// update := s.updateState()
		var update UpdateState
		for {
			var msg any
			if now := s.status(); !reflect.DeepEqual(now, last) {
				last = now
				if conn.WriteJSON(map[string]any{"t": "status", "status": now}) != nil {
					return
				}
			}
			// Lobby memuat ulang datanya saat status langganan berubah.
			if now := s.License.View(); now != license {
				license = now
				if conn.WriteJSON(map[string]any{"t": "license"}) != nil {
					return
				}
			}
			if now := s.updateState(); now != update {
				update = now
				if conn.WriteJSON(map[string]any{"t": "update", "update": now}) != nil {
					return
				}
			}
			select {
			case <-done:
				return
			case <-tick.C:
				continue
			case msg = <-c.out:
			}
			if conn.WriteJSON(msg) != nil {
				return
			}
		}
	}()

	defer func() {
		s.hub.mu.Lock()
		delete(s.hub.clients, c)
		s.hub.mu.Unlock()
		close(done)
		conn.Close()
	}()
	conn.SetReadLimit(8 << 10)
	for {
		var m struct {
			T    string       `json:"t"`
			Game string       `json:"game"`
			ID   int          `json:"id"`
			Ev   events.Event `json:"ev"`

			System string `json:"system"`
			User   string `json:"user"`
		}
		if err := conn.ReadJSON(&m); err != nil {
			return
		}
		switch m.T {
		case "hello":
			s.hub.mu.Lock()
			c.game = m.Game
			s.gameValues(c)
			s.hub.mu.Unlock()
		case "simulate":
			s.simulate(m.Ev)
		case "ai":
			// Di goroutine sendiri agar pesan lain tidak ikut menunggu.
			go s.askAI(c, m.ID, m.System, m.User)
		}
	}
}

// simulate memproses event uji lewat jalur yang sama dengan event asli,
// sehingga muncul di game dan di feed aplikasi.
func (s *server) simulate(e events.Event) bool {
	if e.SenderUID == "" {
		e.SenderUID = e.Sender
	}
	e.Sim = true
	e.IsFinal = true
	e, ok := events.Clean(e)
	if !ok {
		return false
	}
	if s.Live != nil {
		s.Live.Emit(e)
	} else {
		s.dispatch(e)
	}
	return true
}

const englishNote = "\n\nLANGUAGE: Write every spoken line and any free text in casual, natural English, ignoring any instruction above to use Indonesian. " +
	"Keep JSON keys and fixed decision words exactly as specified above, unchanged."

func (s *server) askAI(c *client, id int, system, user string) {
	if s.speechLang() == "en" {
		system += englishNote
	}
	text, err := s.ai.Complete(system, user)
	switch {
	case err != nil:
		send(c, map[string]any{"t": "ai", "id": id, "ok": false, "error": err.Error()})
	case text == "": // lokal: null membuat game memakai aturan sendiri
		send(c, map[string]any{"t": "ai", "id": id, "ok": true, "text": nil})
	default:
		send(c, map[string]any{"t": "ai", "id": id, "ok": true, "text": text})
	}
}

// gameFiles menyajikan /games/<id>/..., dengan kunci langganan.
func (s *server) gameFiles(w http.ResponseWriter, r *http.Request) {
	id, file, _ := strings.Cut(strings.TrimPrefix(path.Clean(r.URL.Path), "/games/"), "/")
	for _, g := range s.Games.List(s.License.View().Active) {
		if g["id"] != id {
			continue
		}
		if g["locked"] == true && file != g["thumb"] {
			fail(w, http.StatusForbidden, "Game ini perlu berlangganan")
			return
		}
		connect := "connect-src 'self' blob: " + strings.Replace(s.BaseURL, "http://", "ws://", 1)
		w.Header().Set("Content-Security-Policy", "script-src 'self'; object-src 'none'; base-uri 'none'; "+connect)
		// FileServer mengalihkan .../index.html ke folder, dan folder menyajikan index.html.
		s.files.ServeHTTP(w, r)
		return
	}
	http.NotFound(w, r)
}
