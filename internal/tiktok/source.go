// Package tiktok mengelola koneksi TikTok LIVE: status, coba ulang, dan event.
package tiktok

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sync"
	"time"

	"rolive/internal/events"
)

const (
	maxRetry  = 5
	maxBuffer = 200
)

// Message adalah satu kejadian dari koneksi: event atau jumlah penonton.
type Message struct {
	Event   *events.Event
	Viewers *int
}

// Dialer membuka koneksi. Channel ditutup saat koneksi putus.
type Dialer func(username string) (<-chan Message, func(), error)

type Status struct {
	State    string `json:"state"` // idle, connecting, live, reconnecting, error
	Username string `json:"username"`
	Detail   string `json:"detail"`
	Viewers  *int   `json:"viewers"`
}

type Item struct {
	events.Event
	Seq int64 `json:"seq"`
}

type Source struct {
	// OnEvent dipanggil untuk tiap event bersih. Isi sebelum Connect; jangan memblokir.
	OnEvent func(events.Event)

	dial   Dialer
	wait   func(attempt int) time.Duration
	mu     sync.Mutex
	status Status
	cancel context.CancelFunc
	items  []Item
	seq    int64
}

func New(dial Dialer) *Source {
	return &Source{dial: dial, status: Status{State: "idle"}, wait: func(n int) time.Duration {
		return min(30*time.Second, time.Second<<n)
	}}
}

// Connect memutus koneksi lama lalu menyambung di latar belakang.
func (s *Source) Connect(username string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel != nil {
		s.cancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	s.status = Status{State: "connecting", Username: username}
	go s.run(ctx, username)
}

func (s *Source) Disconnect() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
	s.status = Status{State: "idle", Username: s.status.Username}
}

// Emit memasukkan event dari luar koneksi, misalnya simulasi.
func (s *Source) Emit(e events.Event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.add(Message{Event: &e})
}

// Since mengembalikan status dan event setelah nomor after.
func (s *Source) Since(after int64) (Status, []Item, int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if after > s.seq { // app baru dijalankan ulang
		after = 0
	}
	out := []Item{}
	for _, it := range s.items {
		if it.Seq > after {
			out = append(out, it)
		}
	}
	return s.status, out, s.seq
}

// update menjalankan fn hanya kalau koneksi ini masih yang terbaru.
func (s *Source) update(ctx context.Context, fn func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if ctx.Err() == nil {
		fn()
	}
}

func (s *Source) run(ctx context.Context, username string) {
	for attempt := 0; ctx.Err() == nil; {
		messages, stop, err := s.dial(username)
		if err == nil {
			attempt = 0
			s.update(ctx, func() { s.status = Status{State: "live", Username: username} })
			s.read(ctx, messages)
			stop()
		}
		if ctx.Err() != nil {
			return
		}
		why := "koneksi terputus"
		if err != nil {
			why = err.Error()
		}
		var ue *url.Error
		if errors.As(err, &ue) {
			why = "tidak bisa menghubungi TikTok: " + ue.Err.Error()
		}

		why = string([]rune(why)[:min(len([]rune(why)), 160)])
		if attempt++; attempt > maxRetry {
			s.update(ctx, func() { s.status = Status{State: "error", Username: username, Detail: why} })
			return
		}
		s.update(ctx, func() {
			s.status = Status{State: "reconnecting", Username: username,
				Detail: fmt.Sprintf("%s - coba lagi %d/%d", why, attempt, maxRetry)}
		})
		select {
		case <-ctx.Done():
			return
		case <-time.After(s.wait(attempt)):
		}
	}
}

func (s *Source) read(ctx context.Context, messages <-chan Message) {
	for {
		select {
		case <-ctx.Done():
			return
		case m, ok := <-messages:
			if !ok {
				return
			}
			s.update(ctx, func() { s.add(m) })
		}
	}
}

func (s *Source) add(m Message) {
	if m.Viewers != nil {
		s.status.Viewers = m.Viewers
	}
	if m.Event == nil {
		return
	}
	e, ok := events.Clean(*m.Event)
	if !ok {
		return
	}
	if s.OnEvent != nil {
		s.OnEvent(e)
	}
	s.seq++
	s.items = append(s.items, Item{Event: e, Seq: s.seq})
	if len(s.items) > maxBuffer {
		s.items = s.items[len(s.items)-maxBuffer:]
	}
}
