package tiktok

import (
	"testing"

	"github.com/steampoweredtaco/gotiktoklive"

	"rolive/internal/events"
)

func TestGiftImageDanAvatar(t *testing.T) {
	m, _ := convert(gotiktoklive.GiftEvent{ID: 1, Name: "Rose", Diamonds: 1, RepeatCount: 2,
		ImageURLs: []string{"https://x/rose.png"},
		User:      &gotiktoklive.User{ID: 7, Username: "Budi_1", Nickname: "a", ProfilePicture: &gotiktoklive.ProfilePicture{Urls: []string{"https://x/a.heic", "https://x/a.jpg"}}}})
	e, ok := events.Clean(*m.Event)
	if !ok || e.GiftImage != "https://x/rose.png" || e.Avatar != "https://x/a.jpg" || e.SenderUID != "budi_1" {
		t.Fatalf("%+v", e)
	}
}
