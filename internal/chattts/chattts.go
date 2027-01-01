// Package chattts menyaring dan mengantre komentar yang akan dibacakan.
package chattts

import (
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
)

type Config struct {
	Enabled    bool   `json:"enabled"`
	PrefixOnly bool   `json:"prefixOnly"`
	Prefix     string `json:"prefix"`
	SayName    bool   `json:"sayName"`
	SkipEmoji  bool   `json:"skipEmoji"`
	Dedupe     bool   `json:"dedupe"`
	MaxQueue   int    `json:"maxQueue"`
	MaxLength  int    `json:"maxLength"`

	Everyone    bool     `json:"everyone"`
	Followers   bool     `json:"followers"`
	Moderators  bool     `json:"moderators"`
	Subscribers bool     `json:"subscribers"`
	Gifters     bool     `json:"gifters"`
	Allowed     []string `json:"allowed"`
	Ignored     []string `json:"ignored"`
}

type Message struct {
	UID, Name, Text                         string
	Follower, Moderator, Subscriber, Gifter bool
}

func (c Config) allows(m Message) bool {
	return c.Everyone || c.Followers && m.Follower || c.Moderators && m.Moderator ||
		c.Subscribers && m.Subscriber || c.Gifters && m.Gifter ||
		slices.Contains(c.Allowed, strings.ToLower(m.UID))
}

func (c Config) ignores(text string) bool {
	words := " " + strings.Join(strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	}), " ") + " "
	return slices.ContainsFunc(c.Ignored, func(w string) bool { return strings.Contains(words, " "+w+" ") })
}

func list(values []string, trim string) []string {
	out := []string{}
	for _, v := range values {
		v = strings.ToLower(strings.Trim(strings.TrimSpace(v), trim))
		if v != "" && len(v) <= 40 && len(out) < 100 && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}

const repeatWindow = 30 * time.Second

func Default() Config {
	return Config{Everyone: true, Allowed: []string{}, Ignored: []string{}, PrefixOnly: true, Prefix: ".", SayName: true, SkipEmoji: true, Dedupe: true, MaxQueue: 25, MaxLength: 100}
}

// Normalize menjaga nilai tetap dalam batas.
func (c Config) Normalize() Config {
	def := Default()
	prefix := []rune(strings.TrimSpace(c.Prefix))
	c.Prefix = string(prefix[:min(len(prefix), 3)])
	if c.Prefix == "" {
		c.Prefix = def.Prefix
	}
	if c.MaxQueue <= 0 {
		c.MaxQueue = def.MaxQueue
	}
	if c.MaxLength <= 0 {
		c.MaxLength = def.MaxLength
	}
	c.MaxQueue, c.MaxLength = min(c.MaxQueue, 100), min(c.MaxLength, 200)
	c.Allowed, c.Ignored = list(c.Allowed, "@"), list(c.Ignored, "")
	return c
}

var code = regexp.MustCompile(`\[[A-Za-z]+\]`)

func clean(s string) string {
	s = code.ReplaceAllString(s, " ")
	s = strings.Map(func(r rune) rune {
		if unicode.Is(unicode.So, r) || unicode.Is(unicode.Sk, r) && r > 127 || r == 0x200d || r == 0xfe0f {
			return ' '
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

type Item struct{ Name, Text string }

type Queue struct {
	items []Item
	seen  map[string]time.Time
}

// Add menambah komentar. Kalau antrean penuh, yang paling lama dibuang.
func (q *Queue) Add(c Config, m Message, said string, now time.Time) bool {
	if !c.Enabled {
		return false
	}
	c = c.Normalize()
	if !c.allows(m) || c.ignores(m.Text) {
		return false
	}
	name, message := m.Name, m.Text
	if c.PrefixOnly {
		rest, ok := strings.CutPrefix(message, c.Prefix)
		if !ok {
			return false
		}
		message = rest
	}
	if c.SkipEmoji {
		message, name = clean(message), clean(name)
	}
	message = strings.TrimSpace(message)
	if message == "" {
		return false
	}
	if r := []rune(message); len(r) > c.MaxLength {
		message = string(r[:c.MaxLength])
	}
	if c.Dedupe {
		if q.seen == nil {
			q.seen = map[string]time.Time{}
		}
		for k, at := range q.seen {
			if now.Sub(at) >= repeatWindow {
				delete(q.seen, k)
			}
		}
		key := strings.ToLower(message)
		if _, ok := q.seen[key]; ok {
			return false
		}
		q.seen[key] = now
	}
	if c.SayName && name != "" {
		message = name + " " + said + ": " + message
	}
	q.items = append(q.items, Item{m.Name, message})
	if extra := len(q.items) - c.MaxQueue; extra > 0 {
		q.items = q.items[extra:]
	}
	return true
}

func (q *Queue) Next() (Item, bool) {
	if len(q.items) == 0 {
		return Item{}, false
	}
	first := q.items[0]
	q.items = q.items[1:]
	return first, true
}

func (q *Queue) Clear() { q.items = nil }
