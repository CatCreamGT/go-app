package tiktok

import (
	"log"

	"github.com/steampoweredtaco/gotiktoklive"

	"rolive/internal/gifts"
)

// fetchGifts mengambil daftar gift room dan menyimpannya ke katalog.
func fetchGifts(live *gotiktoklive.Live) {
	list, err := live.GiftList()
	if err != nil {
		log.Println("daftar gift gagal diambil:", err)
		return
	}
	entries := make([]gifts.Entry, 0, len(list))
	for _, g := range list {
		entries = append(entries, gifts.Entry{ID: g.ID, Name: g.Name, Coins: g.Coins, Icon: picture(g.Image.URLs)})
	}
	log.Printf("daftar gift diterima: %d gift, contoh %q %d coin %s", len(entries), entries[0].Name, entries[0].Coins, entries[0].Icon)
	if err := gifts.Merge(entries); err != nil {
		log.Println("katalog gift gagal disimpan:", err)
	}
}
