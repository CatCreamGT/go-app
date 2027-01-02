package gotiktoklive

import (
	"encoding/json"
	"fmt"
)

// ListedGift adalah satu gift dari daftar gift room.
type ListedGift struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Coins int    `json:"diamond_count"`
	Image struct {
		URLs []string `json:"url_list"`
	} `json:"image"`
}

// GiftList mengambil daftar gift room ini. Request ini tidak ditandatangani,
// jadi TikTok bisa saja menolak atau mengirim daftar kosong.
func (l *Live) GiftList() ([]ListedGift, error) {
	params := copyMap(defaultGETParams)
	params["room_id"] = l.ID
	body, _, err := l.t.sendRequest(&reqOptions{Endpoint: urlGiftInfo, Query: params}, nil)
	if err != nil {
		return nil, err
	}
	var rsp struct {
		Status int `json:"status_code"`
		Data   struct {
			Gifts []ListedGift `json:"gifts"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &rsp); err != nil {
		return nil, fmt.Errorf("jawaban tidak bisa dibaca (%d byte): %w", len(body), err)
	}
	if rsp.Status != 0 || len(rsp.Data.Gifts) == 0 {
		return nil, fmt.Errorf("daftar kosong, status_code %d, %d byte", rsp.Status, len(body))
	}
	return rsp.Data.Gifts, nil
}
