package game

import (
	"encoding/json"
	"testing"

	"rolive/internal/events"
	"rolive/internal/settings"
)

func TestAction(t *testing.T) {
	var m Manifest
	raw := `{"actions":[{"id":"vip","default":{"minDiamonds":1}},{"id":"permit","default":{"gift":"Doughnut","minDiamonds":100}}],
	"settings":[{"id":"modal","type":"number","default":100,"max":500}]}`
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		t.Fatal(err)
	}
	gift := func(name string, d int, final bool) events.Event {
		return events.Event{Type: "gift", GiftName: name, Diamonds: d, IsFinal: final}
	}
	for _, x := range []struct {
		e    events.Event
		want string
	}{{gift("Rose", 1, true), "vip"}, {gift("doughnut", 30, true), "permit"}, {gift("X", 200, true), "permit"}, {gift("Rose", 1, false), ""}} {
		if got := m.Action(nil, x.e); got != x.want {
			t.Errorf("%+v: %q", x.e, got)
		}
	}
	if m.Values(settings.Values{"modal": float64(900)})["modal"] != float64(500) {
		t.Error("batas max diabaikan")
	}
}
