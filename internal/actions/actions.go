package actions

import (
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	MaxActions = 10
	MaxEvents  = 20
	MaxQueue   = 25
)

type Action struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Sound bool   `json:"sound"`
	File  string `json:"file"`
	Speak bool   `json:"speak"`
	Text  string `json:"text"`
	Voice string `json:"voice"`
}

type Trigger struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	Gift        string `json:"gift"`
	MinDiamonds int    `json:"minDiamonds"`
	Likes       int    `json:"likes"`
	Keyword     string `json:"keyword"`
	Cooldown    int    `json:"cooldown"`
	Disabled    bool   `json:"disabled"`

	Who          string   `json:"who"`
	Users        string   `json:"users"`
	MaxDiamonds  int      `json:"maxDiamonds"`
	UserCooldown int      `json:"userCooldown"`
	Actions      []string `json:"actions"`
	WaitCombo    bool     `json:"waitCombo"`
}

type Profile struct {
	Name    string    `json:"name"`
	Actions []Action  `json:"actions"`
	Events  []Trigger `json:"events"`
}

type Config struct {
	Profiles []Profile `json:"profiles"`
}

type Event struct {
	Type, UID, Message, Gift string
	Count, Diamonds          int
	Final, Sim               bool

	Follower, Moderator, Subscriber, Gifter bool
}

func Default() Config {
	return Config{Profiles: []Profile{{Name: "Default", Actions: []Action{}, Events: []Trigger{}}}}
}

func (c Config) Current() Profile {
	if len(c.Profiles) == 0 {
		return Default().Profiles[0]
	}
	return c.Profiles[0]
}

func cut(s string, limit int) string {
	r := []rune(strings.TrimSpace(s))
	return string(r[:min(len(r), limit)])
}

func clamp(n, lo, hi int) int { return max(lo, min(n, hi)) }

func (c Config) Normalize() Config {
	p := c.Current()
	out := Default()
	next := &out.Profiles[0]
	ids := map[string]bool{}
	for _, a := range p.Actions {
		a.ID, a.Name, a.Text = cut(a.ID, 40), cut(a.Name, 40), cut(a.Text, 200)
		if a.ID == "" || a.Name == "" || ids[a.ID] || len(next.Actions) >= MaxActions {
			continue
		}
		ids[a.ID] = true
		next.Actions = append(next.Actions, a)
	}
	seen := map[string]bool{}
	for _, t := range p.Events {
		t.ID, t.Gift, t.Keyword = cut(t.ID, 40), cut(t.Gift, 40), cut(t.Keyword, 40)
		if t.ID == "" || seen[t.ID] || len(next.Events) >= MaxEvents || !slices.Contains([]string{"gift", "follow", "like", "chat", "share", "join"}, t.Type) {
			continue
		}
		seen[t.ID] = true
		t.MinDiamonds = clamp(t.MinDiamonds, 0, 1_000_000)
		t.Likes = clamp(t.Likes, 1, 100_000)
		t.Cooldown = clamp(t.Cooldown, 0, 3600)
		t.UserCooldown = clamp(t.UserCooldown, 0, 3600)
		t.MaxDiamonds = clamp(t.MaxDiamonds, 0, 1_000_000)
		t.Users = cut(t.Users, 400)
		a := []string{"", "followers", "mods", "subscribers", "gifters", "user"}
		if !slices.Contains(a, t.Who) {
			t.Who = ""
		}
		t.Actions = slices.DeleteFunc(slices.Clone(t.Actions), func(id string) bool { return !ids[id] })
		next.Events = append(next.Events, t)
	}
	return out
}

func (p Profile) Find(id string) (Action, bool) {
	i := slices.IndexFunc(p.Actions, func(a Action) bool { return a.ID == id })
	if i < 0 {
		return Action{}, false
	}
	return p.Actions[i], true
}

func (a Action) Say(name, gift string) string {
	return strings.TrimSpace(strings.NewReplacer("{nama}", name, "{name}", name, "{gift}", gift).Replace(a.Text))
}

type Engine struct {
	last  map[string]time.Time
	likes map[string]int
}

func keyword(want, message string) bool {
	want, message = strings.ToLower(want), strings.ToLower(strings.TrimSpace(message))
	if want == "" {
		return true
	}
	if strings.HasPrefix(want, "!") {
		words := strings.Fields(message)
		return len(words) > 0 && words[0] == want
	}
	return strings.Contains(message, want)
}

func gifts(events []Trigger, e Event) []Trigger {
	var named, counted []Trigger
	best := 0
	for _, t := range events {
		if t.Type != "gift" {
			continue
		}
		if t.Gift != "" && strings.EqualFold(t.Gift, e.Gift) {
			named = append(named, t)
		} else if t.MinDiamonds > 0 && e.Diamonds >= t.MinDiamonds && (t.MaxDiamonds == 0 || e.Diamonds <= t.MaxDiamonds) {
			if t.MinDiamonds > best {
				best, counted = t.MinDiamonds, nil
			}
			if t.MinDiamonds == best {
				counted = append(counted, t)
			}
		}
	}
	if len(named) > 0 {
		return named
	}
	return counted
}

func (g *Engine) Match(p Profile, e Event, now time.Time) []Action {
	if g.last == nil {
		g.last, g.likes = map[string]time.Time{}, map[string]int{}
	}
	p.Events = slices.DeleteFunc(slices.Clone(p.Events), func(t Trigger) bool { return t.Disabled || !e.Sim && !t.allows(e) })
	var hit []Trigger
	switch e.Type {
	case "gift":
		if e.Final {
			hit = gifts(p.Events, e)
		}
	default:
		for _, t := range p.Events {
			if t.Type != e.Type {
				continue
			}
			switch t.Type {
			case "gift":
				if t.WaitCombo && !e.Final && !e.Sim {
					continue
				}
			case "like":
				total := g.likes[t.ID] + max(e.Count, 1)
				every := max(t.Likes, 1)
				g.likes[t.ID] = total % every
				if total < every {
					continue
				}
			case "chat":
				if !keyword(t.Keyword, e.Message) {
					continue
				}
			}
			hit = append(hit, t)
		}
	}
	var out []Action
	for _, t := range hit {
		key := t.ID
		if t.Type == "follow" || t.Type == "share" || t.Type == "join" {
			key += "/" + e.UID
		}
		if at, ok := g.last[key]; ok && !e.Sim && now.Sub(at) < time.Duration(t.Cooldown)*time.Second {
			continue
		}
		person := "user/" + t.ID + "/" + e.UID
		if at, ok := g.last[person]; ok && !e.Sim && now.Sub(at) < time.Duration(t.UserCooldown)*time.Second {
			continue
		}
		if !e.Sim {
			g.last[key], g.last[person] = now, now
		}
		for _, id := range t.Actions {
			if a, ok := p.Find(id); ok {
				out = append(out, a)
			}
		}
	}
	return out
}

func (t Trigger) Summary() string {
	switch t.Type {
	case "gift":
		if t.Gift != "" {
			return "Gift " + t.Gift
		}
		return "Gift ≥ " + strconv.Itoa(t.MinDiamonds) + " diamond"
	case "follow":
		return "Follow"
	case "like":
		return strconv.Itoa(t.Likes) + " like"
	case "share":
		return "Share"
	case "join":
		return "Join"
	}
	if t.Keyword != "" {
		return t.Keyword
	}
	return "Chat"
}

func (t Trigger) allows(e Event) bool {
	switch t.Who {
	case "followers":
		return e.Follower
	case "mods":
		return e.Moderator
	case "subscribers":
		return e.Subscriber
	case "gifters":
		return e.Gifter
	case "user":
		return slices.ContainsFunc(strings.Split(t.Users, ","), func(name string) bool {
			return strings.EqualFold(strings.Trim(strings.TrimSpace(name), "@"), e.UID)
		})
	}
	return true
}
