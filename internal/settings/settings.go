// Location: internal/settings/settings.go
// Package settings menyimpan pengaturan app ke file JSON.
package settings

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"rolive/internal/actions"
	"rolive/internal/chattts"
	"rolive/internal/secret"
)

type Values = map[string]any

var (
	idRe     = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)
	presetRe = regexp.MustCompile(`^[a-z0-9_-]{1,40}$`) // id preset memakai garis bawah
	userRe   = regexp.MustCompile(`^[A-Za-z0-9_.]{2,24}$`)
)

// Action adalah pemetaan satu gift ke satu aksi game.
type Action struct {
	Gift        string `json:"gift"`
	MinDiamonds int    `json:"minDiamonds"`
	Enabled     bool   `json:"enabled"`
}

type Voice struct {
	Lang     string            `json:"lang"`
	Roles    map[string]string `json:"roles"`
	Fallback bool              `json:"fallback"`
	// Default dipakai semua karakter di semua game. Kosong = ikut karakter.
	Default string `json:"default"`
	Random  bool   `json:"random"` // tiap ucapan memakai suara berbeda
	Speed   int    `json:"speed"`  // tambahan kecepatan, persen
	Volume  int    `json:"volume"` // 0 sampai 100
}

// AI adalah pengaturan penyedia AI. APIKey tersimpan terenkripsi.
type AI struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Endpoint string `json:"endpoint"`
	APIKey   []byte `json:"apiKey,omitempty"`
}

const (
	defaultModel    = "llama-3.1-8b-instant"
	defaultEndpoint = "http://localhost:11434/v1/chat/completions"
	maxAIKey        = 300
	maxSignKey      = 200
)

// data adalah isi file pengaturan.
type data struct {
	Username     string                       `json:"username"`
	SignKey      []byte                       `json:"signKey,omitempty"` // Euler Stream, terenkripsi
	AI           AI                           `json:"ai"`
	Voice        Voice                        `json:"voice"`
	Reader       chattts.Config               `json:"reader"`
	Actions      actions.Config               `json:"actions"`
	Mapping      map[string]map[string]Action `json:"mapping"`
	GameSettings map[string]Values            `json:"gameSettings"`
}

func defaults() data {
	return data{
		AI:           AI{Provider: "lokal", Model: defaultModel, Endpoint: defaultEndpoint},
		Voice:        Voice{Lang: "id", Roles: map[string]string{}, Fallback: true, Volume: 100},
		Reader:       chattts.Default(),
		Actions:      actions.Default(),
		Mapping:      map[string]map[string]Action{},
		GameSettings: map[string]Values{},
	}
}

type Store struct {
	mu   sync.Mutex
	file string
	d    data
}

// DefaultFile berada di folder konfigurasi user.
func DefaultFile() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "rolive-go", "settings.json")
}

// NewStore memuat file. File rusak dipindah ke .bak agar tidak tertimpa.
func NewStore(file string) *Store {
	s := &Store{file: file, d: defaults()}
	raw, err := os.ReadFile(file)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			log.Println("pengaturan tidak terbaca:", err)
		}
		return s
	}
	d := defaults()
	if err := json.Unmarshal(raw, &d); err != nil {
		log.Println("pengaturan rusak, disimpan sebagai .bak:", err)
		if err := os.Rename(file, file+".bak"); err != nil {
			log.Println("gagal membuat .bak:", err)
		}
		return s
	}
	s.d = d.normalize()
	return s
}

// normalize mengganti map null dengan map kosong.
func (d data) normalize() data {
	def := defaults()
	if d.Voice.Roles == nil {
		d.Voice.Roles = def.Voice.Roles
	}
	if d.Mapping == nil {
		d.Mapping = def.Mapping
	}
	if d.GameSettings == nil {
		d.GameSettings = def.GameSettings
	}
	return d
}

// View mengembalikan bentuk yang dipakai UI.
func (s *Store) View() Values {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.view()
}

func (s *Store) view() Values {
	d := s.d.clone()
	return Values{
		"tiktok":       Values{"username": d.Username, "hasSignApiKey": len(d.SignKey) > 0},
		"ai":           Values{"provider": d.AI.Provider, "model": d.AI.Model, "endpoint": d.AI.Endpoint, "hasApiKey": len(d.AI.APIKey) > 0},
		"voice":        d.Voice,
		"reader":       d.Reader,
		"actions":      d.Actions,
		"mapping":      d.Mapping,
		"gameSettings": d.GameSettings,
	}
}

func (d data) clone() data {
	var out data
	raw, err := json.Marshal(d)
	if err == nil {
		err = json.Unmarshal(raw, &out)
	}
	if err != nil {
		return defaults()
	}
	return out.normalize()
}

// ErrInvalid menandai kesalahan input, bukan kesalahan disk.
var ErrInvalid = errors.New("data tidak valid")

// Update memvalidasi, menyimpan ke disk, baru mengganti isi memori.
func (s *Store) Update(patch map[string]json.RawMessage) (Values, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.d.clone()
	if err := next.apply(patch); err != nil {
		return nil, errors.Join(ErrInvalid, err)
	}
	if err := write(s.file, next); err != nil {
		return nil, err
	}
	s.d = next
	return s.view(), nil
}

func (d *data) apply(patch map[string]json.RawMessage) error {
	if raw, ok := patch["tiktok"]; ok {
		var t struct {
			Username        *string `json:"username"`
			SignAPIKey      string  `json:"signApiKey"`
			ClearSignAPIKey bool    `json:"clearSignApiKey"`
		}
		if err := json.Unmarshal(raw, &t); err != nil {
			return err
		}
		if t.Username != nil {
			name := strings.TrimPrefix(strings.TrimSpace(*t.Username), "@")
			if name != "" && !userRe.MatchString(name) {
				return errors.New("username TikTok tidak valid")
			}
			d.Username = name
		}
		if t.ClearSignAPIKey {
			d.SignKey = nil
		}
		if key := strings.TrimSpace(t.SignAPIKey); key != "" {
			enc, err := sealKey(key, maxSignKey)
			if err != nil {
				return err
			}
			d.SignKey = enc
		}
	}
	if raw, ok := patch["ai"]; ok {
		if err := d.applyAI(raw); err != nil {
			return err
		}
	}
	if raw, ok := patch["voice"]; ok {
		var v struct {
			Lang     *string           `json:"lang"`
			Fallback *bool             `json:"fallback"`
			Roles    map[string]string `json:"roles"`
			Default  *string           `json:"default"`
			Random   *bool             `json:"random"`
			Speed    *int              `json:"speed"`
			Volume   *int              `json:"volume"`
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			return err
		}
		if v.Lang != nil {
			if *v.Lang != "id" && *v.Lang != "en" {
				return errors.New("bahasa tidak dikenal")
			}
			d.Voice.Lang = *v.Lang
		}
		if v.Fallback != nil {
			d.Voice.Fallback = *v.Fallback
		}
		if v.Default != nil {
			if *v.Default != "" && !presetRe.MatchString(*v.Default) {
				return errors.New("suara tidak valid")
			}
			d.Voice.Default = *v.Default
		}
		if v.Random != nil {
			d.Voice.Random = *v.Random
		}
		if v.Speed != nil {
			d.Voice.Speed = max(-50, min(*v.Speed, 50))
		}
		if v.Volume != nil {
			d.Voice.Volume = max(0, min(*v.Volume, 100))
		}
		for role, preset := range v.Roles {
			switch {
			case !idRe.MatchString(role):
				return errors.New("nama karakter tidak valid")
			case preset == "":
				delete(d.Voice.Roles, role)
			case !presetRe.MatchString(preset):
				return errors.New("suara tidak valid")
			default:
				d.Voice.Roles[role] = preset
			}
		}
	}
	if raw, ok := patch["reader"]; ok {
		next := d.Reader
		if err := json.Unmarshal(raw, &next); err != nil {
			return err
		}
		d.Reader = next.Normalize()
	}
	if raw, ok := patch["actions"]; ok {
		var next actions.Config
		if err := json.Unmarshal(raw, &next); err != nil {
			return err
		}
		d.Actions = next.Normalize()
	}
	if raw, ok := patch["mapping"]; ok {
		var m map[string]map[string]struct {
			Gift        string `json:"gift"`
			MinDiamonds int    `json:"minDiamonds"`
			Enabled     *bool  `json:"enabled"`
		}
		if err := json.Unmarshal(raw, &m); err != nil {
			return err
		}
		d.Mapping = map[string]map[string]Action{}
		for game, actions := range m {
			if !idRe.MatchString(game) {
				return errors.New("id game tidak valid")
			}
			d.Mapping[game] = map[string]Action{}
			for id, a := range actions {
				if !idRe.MatchString(id) {
					return errors.New("id aksi tidak valid")
				}
				gift := []rune(strings.TrimSpace(a.Gift))
				d.Mapping[game][id] = Action{
					Gift:        string(gift[:min(len(gift), 40)]),
					MinDiamonds: max(0, min(a.MinDiamonds, 1_000_000)),
					Enabled:     a.Enabled == nil || *a.Enabled,
				}
			}
		}
	}
	if raw, ok := patch["gameSettings"]; ok {
		var g map[string]Values
		if err := json.Unmarshal(raw, &g); err != nil {
			return err
		}
		for game, values := range g {
			if !idRe.MatchString(game) {
				return errors.New("id game tidak valid")
			}
			if d.GameSettings[game] == nil {
				d.GameSettings[game] = Values{}
			}
			for k, v := range values {
				switch v.(type) {
				case string, float64, bool:
					d.GameSettings[game][k] = v
				default:
					return errors.New("nilai pengaturan game tidak valid")
				}
			}
		}
	}
	return nil
}

func (d *data) applyAI(raw json.RawMessage) error {
	var p struct {
		Provider *string `json:"provider"`
		Model    string  `json:"model"`
		Endpoint string  `json:"endpoint"`
		APIKey   string  `json:"apiKey"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return err
	}
	if p.Provider != nil {
		switch *p.Provider {
		case "lokal":
			d.AI = AI{Provider: "lokal"}
			return nil
		case "groq":
			// Endpoint kustom dan key-nya tidak boleh terbawa ke penyedia lain.
			if d.AI.Provider != "groq" {
				d.AI.APIKey = nil
			}
			d.AI.Endpoint = ""
		case "custom":
			if d.AI.Provider != "custom" {
				d.AI.APIKey = nil
			}
			if d.AI.Endpoint == "" {
				d.AI.Endpoint = defaultEndpoint
			}
		default:
			return errors.New("penyedia AI tidak dikenal")
		}
		d.AI.Provider = *p.Provider
	}
	if m := strings.TrimSpace(p.Model); m != "" {
		if len(m) > 80 {
			return errors.New("nama model terlalu panjang")
		}
		d.AI.Model = m
	}
	if d.AI.Model == "" {
		d.AI.Model = defaultModel
	}
	if ep := strings.TrimSpace(p.Endpoint); ep != "" {
		u, err := url.Parse(ep)
		if err != nil || len(ep) > 300 || u.Host == "" || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") {
			return errors.New("endpoint AI tidak valid")
		}
		d.AI.Endpoint = ep
	}
	if key := strings.TrimSpace(p.APIKey); key != "" {
		enc, err := sealKey(key, maxAIKey)
		if err != nil {
			return err
		}
		d.AI.APIKey = enc
	}
	return nil
}

// sealKey memeriksa panjang API key lalu mengenkripsinya.
func sealKey(key string, limit int) ([]byte, error) {
	if len(key) > limit {
		return nil, errors.New("API key terlalu panjang")
	}
	return secret.Protect([]byte(key))
}

// SignKey mengembalikan API key Euler Stream terbuka, atau kosong.
func (s *Store) SignKey() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.d.SignKey) == 0 {
		return ""
	}
	plain, err := secret.Unprotect(s.d.SignKey)
	if err != nil {
		log.Println("key Euler tidak terbaca:", err)
		return ""
	}
	return string(plain)
}

// AIConfig mengembalikan pengaturan AI dengan API key terbuka.
func (s *Store) AIConfig() (provider, model, endpoint, key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a := s.d.AI
	if len(a.APIKey) > 0 {
		if plain, err := secret.Unprotect(a.APIKey); err == nil {
			key = string(plain)
		}
	}
	return a.Provider, a.Model, a.Endpoint, key
}

// write menulis ke file sementara lalu rename, agar file tidak setengah jadi.
func write(file string, d data) error {
	raw, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return err
	}
	tmp := file + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, file)
}

// Username mengembalikan username TikTok tersimpan.
func (s *Store) Username() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.d.Username
}

// Mapping mengembalikan salinan pemetaan gift.
func (s *Store) Mapping() map[string]map[string]Action {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.d.clone().Mapping
}

// Game mengembalikan salinan pengaturan tersimpan satu game.
func (s *Store) Game(id string) Values {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.d.clone().GameSettings[id]
}

// Voice mengembalikan salinan pengaturan suara.
func (s *Store) Voice() Voice {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.d.clone().Voice
}
