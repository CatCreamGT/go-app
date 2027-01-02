// Package license mengurus sesi Supabase dan status langganan.
// Logikanya sama dengan core/license.js di app lama.
package license

import (
	"bytes"
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"rolive/internal/secret"
)

const (
	refreshEvery = 10 * time.Minute
	day          = 24 * time.Hour
	// Batas pakai tanpa internet sejak status terakhir ditandatangani server.
	offlineLimit = 7 * day
)

var voucher = regexp.MustCompile(`^RL-[A-F0-9]{12}$`)

type View struct {
	SignedIn  bool   `json:"signedIn"`
	Email     string `json:"email"`
	Active    bool   `json:"active"`
	Plan      string `json:"plan"`
	ExpiresAt int64  `json:"expiresAt"`
	// DeviceFull: akun sudah mencapai batas perangkat.
	DeviceFull bool `json:"deviceFull"`
}

type Config struct {
	File      string // token disimpan di sini, status di File+".cache"
	URL       string
	AnonKey   string
	PublicKey []byte // PEM Ed25519
}

type signed struct {
	Data string `json:"data"`
	Sig  string `json:"sig"`
}

type claims struct {
	Email      string `json:"email"`
	Plan       string `json:"plan"`
	ExpiresAt  int64  `json:"expiresAt"`
	IssuedAt   int64  `json:"issuedAt"`
	Device     string `json:"device"`
	DeviceFull bool   `json:"deviceFull"`
}

type Store struct {
	device string // ID perangkat ini, tetap walau logout
	first  chan struct{}
	cfg    Config
	key    ed25519.PublicKey
	client *http.Client
	op     sync.Mutex // satu operasi jaringan pada satu waktu
	access string     // hanya dipakai saat memegang op

	mu    sync.Mutex // melindungi field di bawah
	token string
	c     claims
}

// DefaultFile adalah lokasi sesi di folder konfigurasi pengguna.
func DefaultFile() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "rolive-go", "session")
}

// NewStore membaca sesi dan status tersimpan, tanpa memakai jaringan.
func NewStore(cfg Config) *Store {
	s := &Store{cfg: cfg, client: &http.Client{Timeout: 8 * time.Second}}
	if block, _ := pem.Decode(cfg.PublicKey); block != nil {
		if k, err := x509.ParsePKIXPublicKey(block.Bytes); err == nil {
			s.key, _ = k.(ed25519.PublicKey)
		}
	}
	s.device = deviceID(cfg.File + ".device")
	if raw, err := os.ReadFile(cfg.File); err == nil {
		if plain, err := secret.Unprotect(raw); err == nil {
			s.token = string(plain)
		}
	}
	if s.token != "" {
		var sg signed
		if raw, err := os.ReadFile(cfg.File + ".cache"); err == nil && json.Unmarshal(raw, &sg) == nil {
			_ = s.apply(sg) // cache tidak sah diabaikan
		}
	}
	return s
}

// Start memperbarui status di latar belakang, sekarang lalu berkala.
func (s *Store) Start() {
	first := make(chan struct{})
	s.first = first
	go func() {
		for i := 0; ; i++ {
			_ = s.Refresh()
			if i == 0 {
				close(first)
			}
			time.Sleep(refreshEvery)
		}
	}()
}

// Wait menunggu pemeriksaan sesi pertama selesai, paling lama selama limit.
func (s *Store) Wait(limit time.Duration) {
	if s == nil || s.first == nil {
		return
	}
	select {
	case <-s.first:
	case <-time.After(limit):
	}
}

func (s *Store) View() View {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UnixMilli()
	// Toleransi 1 hari untuk jam komputer yang kurang pas.
	active := s.c.ExpiresAt > now && now > s.c.IssuedAt-day.Milliseconds() &&
		now-s.c.IssuedAt < offlineLimit.Milliseconds()
	return View{SignedIn: s.token != "", Email: s.c.Email, Active: active, Plan: s.c.Plan, ExpiresAt: s.c.ExpiresAt, DeviceFull: s.c.DeviceFull}
}

// apply hanya menerima status bertanda tangan server, jadi cache tidak bisa dipalsukan.
func (s *Store) apply(sg signed) error {
	data, err1 := base64.StdEncoding.DecodeString(sg.Data)
	sig, err2 := base64.StdEncoding.DecodeString(sg.Sig)
	if err1 != nil || err2 != nil || s.key == nil || !ed25519.Verify(s.key, data, sig) {
		return errors.New("Tanda tangan lisensi tidak valid")
	}
	var c claims
	if err := json.Unmarshal(data, &c); err != nil {
		return err
	}
	// Status milik perangkat lain (cache yang disalin) ditolak.
	if c.Device != s.device {
		return errors.New("Lisensi bukan untuk perangkat ini")
	}
	s.mu.Lock()
	s.c = c
	s.mu.Unlock()
	return nil
}

type httpError struct {
	status  int
	message string
}

func (e *httpError) Error() string { return e.message }

func (s *Store) call(path string, body, out any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, s.cfg.URL+path, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("apikey", s.cfg.AnonKey)
	req.Header.Set("Content-Type", "application/json")
	if s.access != "" {
		req.Header.Set("Authorization", "Bearer "+s.access)
	}
	res, err := s.client.Do(req)
	if err != nil {
		return errors.New("Server lisensi tidak bisa dihubungi")
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	if err != nil {
		return err
	}
	if res.StatusCode/100 != 2 {
		var e struct {
			Message     string `json:"message"`
			Msg         string `json:"msg"`
			Description string `json:"error_description"`
		}
		_ = json.Unmarshal(b, &e)
		msg := e.Message
		for _, m := range []string{e.Msg, e.Description, fmt.Sprintf("HTTP %d", res.StatusCode)} {
			if msg == "" {
				msg = m
			}
		}
		return &httpError{res.StatusCode, msg}
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(b, out)
}

func (s *Store) setToken(token string) {
	s.mu.Lock()
	s.token = token
	s.mu.Unlock()
}

// reset membuang status langganan yang tersimpan.
func (s *Store) reset() {
	s.access = ""
	s.mu.Lock()
	s.c = claims{}
	s.mu.Unlock()
	_ = os.Remove(s.cfg.File + ".cache")
}

func (s *Store) clear() error {
	s.setToken("")
	s.reset()
	if err := os.Remove(s.cfg.File); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (s *Store) save() error {
	out, err := secret.Protect([]byte(s.token))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.cfg.File), 0o700); err != nil {
		return err
	}
	return os.WriteFile(s.cfg.File, out, 0o600)
}

// sync dipanggil saat memegang op.
func (s *Store) sync() error {
	if s.token == "" {
		return nil
	}
	s.access = ""
	var session struct {
		Refresh string `json:"refresh_token"`
		Access  string `json:"access_token"`
		User    struct {
			Email string `json:"email"`
		} `json:"user"`
	}
	err := s.call("/auth/v1/token?grant_type=refresh_token", map[string]string{"refresh_token": s.token}, &session)
	if err != nil {
		var he *httpError
		if errors.As(err, &he) && he.status >= 400 && he.status < 500 && he.status != 429 {
			_ = s.clear()
		}
		return err
	}
	s.setToken(session.Refresh)
	s.access = session.Access
	s.mu.Lock()
	s.c.Email = session.User.Email
	s.mu.Unlock()
	if err := s.save(); err != nil {
		return err
	}
	// Jenis perangkat untuk ikon di halaman Perangkat. Dijalankan setelah
	// pendaftaran, dan gagalnya tidak mengganggu login.
	defer func() {
		body := map[string]string{"p_id": s.device, "p_platform": runtime.GOOS}
		if err := s.call("/rest/v1/rpc/set_device_platform", body, nil); err != nil {
			log.Println("lisensi: gagal menyimpan jenis perangkat:", err)
		}
	}()
	// Gagal membaca langganan tidak membatalkan login; cache lama tetap dipakai.
	var sg signed
	if err := s.call("/functions/v1/license", map[string]string{"deviceId": s.device, "deviceName": deviceName()}, &sg); err != nil {
		log.Println("lisensi: gagal membaca langganan:", err)
	} else if err := s.apply(sg); err != nil {
		log.Println("lisensi:", err)
	} else if raw, err := json.Marshal(sg); err == nil {
		_ = os.WriteFile(s.cfg.File+".cache", raw, 0o600)
	}
	return nil
}

func (s *Store) Refresh() error {
	s.op.Lock()
	defer s.op.Unlock()
	return s.sync()
}

// SetSession memakai refresh token hasil login dari UI.
func (s *Store) SetSession(token string) error {
	if token == "" || len(token) > 500 {
		return errors.New("Sesi tidak valid")
	}
	s.op.Lock()
	defer s.op.Unlock()
	s.reset()
	s.setToken(token)
	return s.sync()
}

func (s *Store) Logout() error {
	s.op.Lock()
	defer s.op.Unlock()
	return s.clear()
}

// Redeem menukar kode voucher.
func (s *Store) Redeem(code string) error {
	code = strings.ToUpper(strings.TrimSpace(code))
	if !voucher.MatchString(code) {
		return errors.New("Format kode tidak valid")
	}
	s.op.Lock()
	defer s.op.Unlock()
	if err := s.sync(); err != nil {
		return err
	}
	if s.access == "" {
		return errors.New("Sesi habis. Klik Keluar lalu masuk lagi.")
	}
	if err := s.call("/rest/v1/rpc/redeem_voucher", map[string]string{"p_code": code}, nil); err != nil {
		return err
	}
	return s.sync()
}
