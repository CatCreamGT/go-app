// Location: internal/tiktok/live.go
package tiktok

import (
	"os"
	"strconv"

	"github.com/steampoweredtaco/gotiktoklive"

	"rolive/internal/events"
)

// NewDialer membuat Dialer gotiktoklive. signKey dibaca tiap kali menyambung,
// jadi key baru langsung dipakai tanpa menjalankan ulang app.
func NewDialer(signKey func() string) Dialer {
	return func(username string) (<-chan Message, func(), error) {
		return dial(username, signKey())
	}
}

// dial menyambung ke TikTok LIVE. EULER_KEY dipakai kalau key di app kosong.
func dial(username, key string) (<-chan Message, func(), error) {
	var opts []gotiktoklive.TikTokLiveOption
	if key == "" {
		key = os.Getenv("EULER_KEY")
	}
	if key != "" {
		opts = append(opts, gotiktoklive.SigningApiKey(key))
	}
	client, err := gotiktoklive.NewTikTok(opts...)
	if err != nil {
		return nil, nil, err
	}
	live, err := client.TrackUser(username)
	if err != nil {
		return nil, nil, err
	}
	out := make(chan Message, 100)
	done := make(chan struct{})
	go func() {
		defer close(out)
		seen := map[int64]bool{}
		for raw := range live.Events {
			if h, ok := raw.(interface{ IsHistory() bool }); ok && h.IsHistory() {
				continue
			}
			m, id := convert(raw)
			if id != 0 {
				if seen[id] {
					continue
				}
				if len(seen) > 5000 {
					clear(seen)
				}
				seen[id] = true
			}
			select {
			case out <- m:
			case <-done:
				// Terus kuras live.Events agar library tidak macet saat menutup.
			}
		}
	}()
	return out, func() { close(done); live.Close() }, nil
}

func convert(raw any) (Message, int64) {
	switch e := raw.(type) {
	case gotiktoklive.ChatEvent:
		ev := from("chat", e.User)
		ev.Message = e.Comment
		return Message{Event: &ev}, e.MessageID
	case gotiktoklive.GiftEvent:
		// Gift beruntun diteruskan juga saat masih berjalan (isFinal false).
		ev := from("gift", e.User)
		ev.GiftName, ev.GiftID = e.Name, strconv.FormatInt(e.ID, 10)
		ev.Count = max(1, e.RepeatCount)
		ev.Diamonds = e.Diamonds * ev.Count
		ev.IsFinal = e.Type != 1 || e.RepeatEnd
		return Message{Event: &ev}, e.MessageID
	case gotiktoklive.LikeEvent:
		ev := from("like", e.User)
		ev.Count = e.Likes
		return Message{Event: &ev}, e.MessageID
	case gotiktoklive.UserEvent:
		if e.Event == gotiktoklive.USER_FOLLOW {
			ev := from("follow", e.User)
			return Message{Event: &ev}, e.MessageID
		}
	case gotiktoklive.ViewersEvent:
		n := e.Viewers
		return Message{Viewers: &n}, 0
	}
	return Message{}, 0
}

func from(kind string, u *gotiktoklive.User) events.Event {
	ev := events.Event{Type: kind, IsFinal: true}
	if u == nil {
		return ev
	}
	// Username dari library berisi ID angka, jadi nama tampil diambil dari Nickname.
	ev.SenderUID, ev.Sender = u.Username, u.Nickname
	if u.ID != 0 {
		ev.SenderUID = strconv.FormatInt(u.ID, 10)
	}
	if p := u.ProfilePicture; p != nil && len(p.Urls) > 0 {
		ev.Avatar = p.Urls[0]
	}
	return ev
}
