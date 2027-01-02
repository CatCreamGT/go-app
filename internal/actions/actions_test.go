package actions

import (
	"testing"
	"time"
)

func profile(events ...Trigger) Profile {
	for i := range events {
		events[i].Actions = []string{"a"}
	}
	return Profile{Actions: []Action{{ID: "a", Name: "A", Speak: true, Text: "Hai {nama}"}}, Events: events}
}

func TestGift(t *testing.T) {
	g, now := Engine{}, time.Now()
	p := profile(Trigger{ID: "n", Type: "gift", Gift: "Lion", Cooldown: 5}, Trigger{ID: "d", Type: "gift", MinDiamonds: 10})
	e := Event{Type: "gift", Gift: "lion", Diamonds: 500}
	if len(g.Match(p, e, now)) != 0 {
		t.Fatal("unfinished streak fired")
	}
	e.Final = true
	if len(g.Match(p, e, now)) != 1 {
		t.Fatal("named gift should fire once")
	}
	if len(g.Match(p, e, now.Add(time.Second))) != 0 {
		t.Fatal("cooldown ignored")
	}
	if len(g.Match(p, Event{Type: "gift", Gift: "Rose", Diamonds: 10, Final: true}, now)) != 1 {
		t.Fatal("diamond rule")
	}
}

func TestLikeFollowChat(t *testing.T) {
	g, now := Engine{}, time.Now()
	p := profile(Trigger{ID: "l", Type: "like", Likes: 100}, Trigger{ID: "f", Type: "follow", Cooldown: 60}, Trigger{ID: "c", Type: "chat", Keyword: "!boss"})
	if len(g.Match(p, Event{Type: "like", Count: 60}, now)) != 0 || len(g.Match(p, Event{Type: "like", Count: 60}, now)) != 1 {
		t.Fatal("likes should accumulate")
	}
	f := Event{Type: "follow", UID: "x"}
	if len(g.Match(p, f, now)) != 1 || len(g.Match(p, f, now)) != 0 {
		t.Fatal("follow cooldown per user")
	}
	f.UID = "y"
	if len(g.Match(p, f, now)) != 1 {
		t.Fatal("other user blocked")
	}
	if len(g.Match(p, Event{Type: "chat", Message: "!BOSS now"}, now)) != 1 || len(g.Match(p, Event{Type: "chat", Message: "x !boss"}, now)) != 0 {
		t.Fatal("command match")
	}
}

func TestNormalize(t *testing.T) {
	c := Config{Profiles: []Profile{{Actions: []Action{{ID: "a", Name: "A"}}, Events: []Trigger{{ID: "1", Type: "bogus"}, {ID: "2", Type: "follow", Actions: []string{"a", "gone"}}}}}}.Normalize()
	if e := c.Current().Events; len(e) != 1 || len(e[0].Actions) != 1 {
		t.Fatal(e)
	}
}
