// Package events membersihkan event live ke format yang dipakai UI dan game.
package events

import (
	"regexp"
	"strings"
	"time"
)

// Event sama bentuknya dengan hasil core/events.js di app lama.
type Event struct {
	Type      string  `json:"type"` // chat, gift, like, follow
	SenderUID string  `json:"senderUid"`
	Sender    string  `json:"sender"`
	Avatar    string  `json:"avatar"`
	Timestamp int64   `json:"timestamp"`
	Sim       bool    `json:"sim"`
	Profile   Profile `json:"profile"`
	Message   string  `json:"message,omitempty"`
	GiftName  string  `json:"giftName,omitempty"`
	GiftID    string  `json:"giftId,omitempty"`
	GiftImage string  `json:"giftImage,omitempty"`
	Count     int     `json:"count,omitempty"`
	Diamonds  int     `json:"diamonds,omitempty"` // total, bukan per gift
	IsFinal   bool    `json:"isFinal"`

	Follower   bool `json:"follower,omitempty"`
	Moderator  bool `json:"moderator,omitempty"`
	Subscriber bool `json:"subscriber,omitempty"`
	Gifter     bool `json:"gifter,omitempty"`
}

type Profile struct {
	UniqueID string `json:"uniqueId"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}

var (
	junk = regexp.MustCompile(`[\x00-\x1f<>]`)
	bad  = regexp.MustCompile(`(?i)\b(anjing|bangsat|kontol|memek|babi|tolol)\b`)
)

func text(s string, limit int) string {
	s = bad.ReplaceAllString(junk.ReplaceAllString(s, " "), "***")
	r := []rune(strings.Join(strings.Fields(s), " "))
	return string(r[:min(len(r), limit)])
}

// Clean mengembalikan false kalau event tidak layak diteruskan.
func Clean(e Event) (Event, bool) {
	if e.SenderUID == "" {
		return e, false
	}
	if e.Sender = text(e.Sender, 30); e.Sender == "" {
		e.Sender = e.SenderUID
	}
	if !strings.HasPrefix(e.Avatar, "https://") || len(e.Avatar) > 500 {
		e.Avatar = ""
	}
	if e.Timestamp == 0 {
		e.Timestamp = time.Now().UnixMilli()
	}
	e.Profile = Profile{UniqueID: e.SenderUID, Nickname: e.Sender, Avatar: e.Avatar}
	switch e.Type {
	case "chat":
		e.Message = text(e.Message, 120)
		return e, e.Message != ""
	case "gift":
		if e.GiftName = text(e.GiftName, 40); e.GiftName == "" {
			e.GiftName = "Gift"
		}
		if !strings.HasPrefix(e.GiftImage, "https://") || len(e.GiftImage) > 500 {
			e.GiftImage = ""
		}
		e.Count = max(1, min(e.Count, 99999))
		e.Diamonds = max(0, min(e.Diamonds, 100_000_000))
	case "like":
		e.Count = max(1, min(e.Count, 9999))
	case "follow", "share", "join":
	default:
		return e, false
	}
	return e, true
}
