package tts

import (
	"math/rand/v2"
	"slices"
)

// Preset dan Role sama dengan core/voices.js di app lama.
type Preset struct {
	ID    string `json:"id"`
	Lang  string `json:"lang"`
	Label string `json:"label"`
	voice string
	rate  string
	pitch string
}

type Role struct {
	ID      string            `json:"id"`
	Label   string            `json:"label"`
	LabelEn string            `json:"labelEn"`
	Defs    map[string]string `json:"defs"`
}

const (
	ardi  = "id-ID-ArdiNeural"
	gadis = "id-ID-GadisNeural"
	guy   = "en-US-GuyNeural"
	jenny = "en-US-JennyNeural"
)

var presets = []Preset{
	{"ardi", "id", "Ardi (pria)", ardi, "+0%", "+0%"},
	{"ardi_berat", "id", "Ardi berat", ardi, "-6%", "-18%"},
	{"ardi_ceria", "id", "Ardi ceria", ardi, "+8%", "+8%"},
	{"ardi_tegas", "id", "Ardi tegas", ardi, "+12%", "-8%"},
	{"gadis", "id", "Gadis (wanita)", gadis, "+0%", "+0%"},
	{"gadis_ceria", "id", "Gadis ceria", gadis, "+10%", "+10%"},
	{"guy", "en", "Guy (male)", guy, "+0%", "+0%"},
	{"guy_deep", "en", "Guy deep", guy, "-6%", "-18%"},
	{"guy_cheerful", "en", "Guy cheerful", guy, "+8%", "+8%"},
	{"guy_firm", "en", "Guy firm", guy, "+12%", "-8%"},
	{"jenny", "en", "Jenny (female)", jenny, "+0%", "+0%"},
	{"jenny_cheerful", "en", "Jenny cheerful", jenny, "+10%", "+10%"},
}

var roles = []Role{
	{"guard", "Penjaga gerbang", "Gate guard", map[string]string{"id": "ardi_berat", "en": "guy_deep"}},
	{"seller", "Penjual pentol", "Meatball seller", map[string]string{"id": "ardi_ceria", "en": "guy_cheerful"}},
	{"cop", "Polisi", "Police officer", map[string]string{"id": "ardi_tegas", "en": "guy_firm"}},
}

func Catalog() map[string]any {
	return map[string]any{"langs": []string{"id", "en"}, "presets": presets, "roles": roles}
}

func find(id string) (Preset, bool) {
	i := slices.IndexFunc(presets, func(p Preset) bool { return p.ID == id })
	if i < 0 {
		return Preset{}, false
	}
	return presets[i], true
}

// Options adalah pilihan suara pengguna, berlaku untuk semua game.
type Options struct {
	Default string
	Random  bool
	Speed   int
	Volume  int
}

// Choose menentukan preset untuk satu ucapan. Suara acak diambil dari bahasa
// suara default, atau bahasa preset yang diminta game.
func Choose(requested string, o Options) string {
	if _, ok := find(o.Default); ok {
		requested = o.Default
	}
	base, ok := find(requested)
	if !o.Random || !ok {
		return requested
	}
	var same []string
	for _, p := range presets {
		if p.Lang == base.Lang {
			same = append(same, p.ID)
		}
	}
	return same[rand.IntN(len(same))]
}

// Lang adalah bahasa preset, atau kosong kalau preset tidak dikenal.
func Lang(id string) string {
	p, _ := find(id)
	return p.Lang
}

// ResolveRoles memilih preset tiap karakter sesuai bahasa.
func ResolveRoles(saved map[string]string, lang string) map[string]string {
	if lang != "en" {
		lang = "id"
	}
	out := map[string]string{}
	for _, r := range roles {
		out[r.ID] = r.Defs[lang]
		if p, ok := find(saved[r.ID]); ok && p.Lang == lang {
			out[r.ID] = p.ID
		}
	}
	return out
}
