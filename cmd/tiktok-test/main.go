// Alat uji: apakah Go bisa membaca TikTok LIVE?
// Pakai: go run ./cmd/tiktok-test nama_akun
package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/steampoweredtaco/gotiktoklive"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("Pakai: go run ./cmd/tiktok-test nama_akun")
	}
	name := strings.TrimPrefix(os.Args[1], "@")

	// EULER_KEY opsional, sama fungsinya dengan signApiKey di app Electron.
	var opts []gotiktoklive.TikTokLiveOption
	if key := os.Getenv("EULER_KEY"); key != "" {
		opts = append(opts, gotiktoklive.SigningApiKey(key))
	}

	fmt.Println("Menyambung ke @" + name + " ...")
	tiktok, err := gotiktoklive.NewTikTok(opts...)
	if err != nil {
		log.Fatal("Gagal menyiapkan: ", err)
	}
	live, err := tiktok.TrackUser(name)
	if err != nil {
		log.Fatal("Gagal tersambung: ", err)
	}
	defer live.Close()

	start := time.Now()
	fmt.Println("Tersambung. Tekan Ctrl+C untuk berhenti.")
	seen := map[int64]bool{} // chat/gift yang sudah diproses, agar tidak dobel
	duplicate := func(id int64) bool {
		if id == 0 {
			return false
		}
		if len(seen) > 5000 {
			clear(seen)
		}
		if seen[id] {
			return true
		}
		seen[id] = true
		return false
	}
	for event := range live.Events {
		// Pesan lama yang dikirim ulang saat baru tersambung dilewati.
		if h, ok := event.(interface{ IsHistory() bool }); ok && h.IsHistory() {
			continue
		}
		now := time.Now().Format("15:04:05")
		switch e := event.(type) {
		case gotiktoklive.ChatEvent:
			if e.User != nil && !duplicate(e.MessageID) {
				fmt.Printf("%s CHAT  %s: %s\n", now, e.User.Username, e.Comment)
			}
		case gotiktoklive.GiftEvent:
			// Gift beruntun (Type 1) dihitung sekali, saat selesai.
			if e.User != nil && (e.Type != 1 || e.RepeatEnd) && !duplicate(e.MessageID) {
				fmt.Printf("%s GIFT  %s: %s x%d (%d koin)\n", now, e.User.Username, e.Name, e.RepeatCount, e.Diamonds)
			}
		case gotiktoklive.LikeEvent:
			if e.User != nil && !duplicate(e.MessageID) {
				fmt.Printf("%s LIKE  %s: %d\n", now, e.User.Username, e.Likes)
			}
		case gotiktoklive.ViewersEvent:
			fmt.Printf("%s PENONTON %d\n", now, e.Viewers)
		}
	}
	fmt.Println("Koneksi terputus setelah", time.Since(start).Round(time.Second))
}
