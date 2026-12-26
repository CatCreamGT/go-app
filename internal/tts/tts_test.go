package tts

import (
	"encoding/binary"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
)

func TestSpeak(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		c, err := (&websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}).Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer c.Close()
		c.ReadMessage()
		if _, ssml, _ := c.ReadMessage(); !strings.Contains(string(ssml), "a &lt;b") {
			t.Errorf("SSML: %s", ssml)
		}
		head := "Path:audio\r\n"
		msg := binary.BigEndian.AppendUint16(nil, uint16(len(head)))
		c.WriteMessage(websocket.BinaryMessage, append(msg, head+"MP3"...))
		c.WriteMessage(websocket.TextMessage, []byte("Path:turn.end\r\n\r\n{}"))
	}))
	defer srv.Close()
	e := New()
	e.url = "ws" + strings.TrimPrefix(srv.URL, "http")
	for range 2 {
		audio, err := e.Preset("a <b 😀", "ardi", 0, 100)
		if err != nil || string(audio) != "MP3" {
			t.Fatal(string(audio), err)
		}
	}
	if calls != 1 {
		t.Error("cache tidak dipakai")
	}
}
