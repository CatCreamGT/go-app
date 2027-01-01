package chattts

import (
	"testing"
	"time"
)

func TestQueue(t *testing.T) {
	c := Default()
	c.Enabled, c.MaxQueue = true, 2
	q, now := &Queue{}, time.Now()
	if q.Add(c, Message{Name: "Budi", Text: "halo"}, "bilang", now) {
		t.Fatal("tanpa prefix harus ditolak")
	}
	if !q.Add(c, Message{Name: "Budi", Text: ".halo [laughcry] 😀"}, "bilang", now) || q.Add(c, Message{Name: "Ani", Text: ".HALO"}, "bilang", now) {
		t.Fatal("dedupe")
	}
	q.Add(c, Message{Name: "A", Text: ".dua"}, "bilang", now)
	q.Add(c, Message{Name: "A", Text: ".tiga"}, "bilang", now)
	if got, _ := q.Next(); got.Text != "A bilang: dua" {
		t.Fatal(got)
	}
}

func TestAllowed(t *testing.T) {
	c := Default()
	c.Enabled, c.PrefixOnly, c.Everyone, c.Moderators = true, false, false, true
	c.Allowed, c.Ignored = []string{"@Budi"}, []string{"judi"}
	q, now := &Queue{}, time.Now()
	if q.Add(c, Message{UID: "ani", Text: "a"}, "bilang", now) {
		t.Fatal("penonton biasa harus ditolak")
	}
	if !q.Add(c, Message{UID: "budi", Text: "b"}, "bilang", now) || !q.Add(c, Message{UID: "m", Text: "c", Moderator: true}, "bilang", now) {
		t.Fatal("daftar kustom dan moderator harus lolos")
	}
	if q.Add(c, Message{UID: "budi", Text: "main JUDI, yuk"}, "bilang", now) {
		t.Fatal("kata diabaikan")
	}
}
