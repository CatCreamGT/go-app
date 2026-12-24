// Package game berisi aturan game: pemetaan gift ke aksi dan nilai pengaturan.
package game

import (
	"strings"

	"rolive/internal/events"
	"rolive/internal/settings"
)

// Manifest adalah bagian manifest.json yang dipakai server.
type Manifest struct {
	Actions []struct {
		ID      string `json:"id"`
		Default struct {
			Gift        string `json:"gift"`
			MinDiamonds int    `json:"minDiamonds"`
		} `json:"default"`
	} `json:"actions"`
	Settings []struct {
		ID      string   `json:"id"`
		Type    string   `json:"type"`
		Default any      `json:"default"`
		Min     *float64 `json:"min"`
		Max     *float64 `json:"max"`
		Options []struct {
			Value string `json:"value"`
		} `json:"options"`
	} `json:"settings"`
}

// Action memilih aksi untuk satu gift. Nama gift didahulukan dari jumlah diamond.
func (m Manifest) Action(user map[string]settings.Action, e events.Event) string {
	if e.Type != "gift" || !e.IsFinal {
		return ""
	}
	best, bestScore := "", -1
	for _, a := range m.Actions {
		row := settings.Action{Gift: a.Default.Gift, MinDiamonds: a.Default.MinDiamonds, Enabled: true}
		if r, ok := user[a.ID]; ok {
			row = r
		}
		byName := row.Gift != "" && strings.EqualFold(row.Gift, e.GiftName)
		byDiamonds := row.MinDiamonds > 0 && e.Diamonds >= row.MinDiamonds
		if !row.Enabled || (!byName && !byDiamonds) {
			continue
		}
		score := row.MinDiamonds
		if byName {
			score = 1_000_000_000
		}
		if score > bestScore {
			best, bestScore = a.ID, score
		}
	}
	return best
}

// Values mengisi setiap pengaturan yang dideklarasikan, dengan batas min/max.
func (m Manifest) Values(saved settings.Values) settings.Values {
	out := settings.Values{}
	for _, d := range m.Settings {
		v := d.Default
		switch s := saved[d.ID]; d.Type {
		case "boolean":
			if b, ok := s.(bool); ok {
				v = b
			}
		case "select":
			for _, o := range d.Options {
				if s == o.Value {
					v = s
				}
			}
		default:
			if n, ok := s.(float64); ok {
				if d.Min != nil {
					n = max(n, *d.Min)
				}
				if d.Max != nil {
					n = min(n, *d.Max)
				}
				v = n
			}
		}
		out[d.ID] = v
	}
	return out
}
