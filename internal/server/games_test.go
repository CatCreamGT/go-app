package server

import (
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gorilla/websocket"

	"rolive/internal/games"
	"rolive/internal/license"
	"rolive/internal/settings"
)

func TestGameSocket(t *testing.T) {
	web := fstest.MapFS{"games/gerbang-kota/manifest.json": {Data: []byte(`{"id":"gerbang-kota","actions":[{"id":"vip","default":{"minDiamonds":1}}]}`)}}
	srv := httptest.NewServer(New(Config{Web: web, Games: games.NewStore(web),
		Settings: settings.NewStore(filepath.Join(t.TempDir(), "s.json")),
		License:  license.NewStore(license.Config{File: filepath.Join(t.TempDir(), "session")})}))
	defer srv.Close()
	c, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http")+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.WriteJSON(map[string]any{"t": "hello", "game": "gerbang-kota"})
	c.WriteJSON(map[string]any{"t": "simulate", "ev": map[string]any{"type": "gift", "sender": "A", "giftName": "Rose", "diamonds": 1}})
	got := ""
	for got != "status event action " {
		var m struct{ T string }
		if err := c.ReadJSON(&m); err != nil {
			t.Fatal(got, err)
		}
		got += m.T + " "
		if len(got) > 40 {
			t.Fatal(got)
		}
	}
}
