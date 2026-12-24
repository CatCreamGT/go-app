package tiktok

import (
	"errors"
	"testing"
	"time"

	"rolive/internal/events"
)

func waitState(t *testing.T, s *Source, want string) {
	t.Helper()
	for range 200 {
		if st, _, _ := s.Since(0); st.State == want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("status tidak menjadi " + want)
}

func TestSource(t *testing.T) {
	ch := make(chan Message)
	calls := 0
	s := New(func(string) (<-chan Message, func(), error) {
		calls++
		if calls == 1 {
			return nil, nil, errors.New("timeout")
		}
		return ch, func() {}, nil
	})
	s.wait = func(int) time.Duration { return time.Millisecond }
	s.Connect("abc")
	waitState(t, s, "live")
	ch <- Message{Event: &events.Event{Type: "chat", SenderUID: "1", Sender: "A", Message: "<halo>"}}
	ch <- Message{}
	_, items, last := s.Since(0)
	if len(items) != 1 || items[0].Message != "halo" || last != 1 {
		t.Fatalf("%+v", items)
	}
	s.Disconnect()
	waitState(t, s, "idle")
}

func TestGiveUp(t *testing.T) {
	s := New(func(string) (<-chan Message, func(), error) { return nil, nil, errors.New("offline") })
	s.wait = func(int) time.Duration { return time.Millisecond }
	s.Connect("abc")
	waitState(t, s, "error")
}
