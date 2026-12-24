// Package ai memanggil API chat bergaya OpenAI. Aturannya sama dengan core/ai.js.
package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	groqURL    = "https://api.groq.com/openai/v1/chat/completions"
	maxPending = 6
	workers    = 2
	maxRetry   = 2
	maxWait    = 3 * time.Second
)

type Config struct{ Provider, Model, Endpoint, APIKey string }

type Client struct {
	config  func() Config
	slots   chan struct{}
	mu      sync.Mutex
	pending int
	blocked time.Time
}

func New(config func() Config) *Client {
	return &Client{config: config, slots: make(chan struct{}, workers)}
}

func (c *Client) Provider() string { return c.config().Provider }

// Complete mengembalikan string kosong kalau penyedia = lokal.
func (c *Client) Complete(system, user string) (string, error) {
	cfg := c.config()
	if cfg.Provider == "lokal" {
		return "", nil
	}
	c.mu.Lock()
	if left := time.Until(c.blocked); left > 0 {
		c.mu.Unlock()
		return "", fmt.Errorf("AI kena batas, coba lagi %d dtk", int(left.Seconds())+1)
	}
	if c.pending >= maxPending+workers {
		c.mu.Unlock()
		return "", errors.New("AI sibuk")
	}
	c.pending++
	c.mu.Unlock()
	c.slots <- struct{}{}
	defer func() {
		<-c.slots
		c.mu.Lock()
		c.pending--
		c.mu.Unlock()
	}()

	for attempt := 0; ; attempt++ {
		text, status, retryAfter, err := once(cfg, system, user)
		if status != http.StatusTooManyRequests {
			return text, err
		}
		wait := retryAfter
		if wait == 0 {
			wait = time.Duration(attempt+1) * 1500 * time.Millisecond
		}
		if attempt < maxRetry && wait <= maxWait {
			time.Sleep(wait)
			continue
		}
		c.mu.Lock()
		c.blocked = time.Now().Add(min(max(wait, 5*time.Second), time.Minute))
		c.mu.Unlock()
		return "", err
	}
}

func cut(s string, n int) string {
	r := []rune(s)
	return string(r[:min(len(r), n)])
}

var cgnat = []netip.Prefix{netip.MustParsePrefix("100.64.0.0/10"), netip.MustParsePrefix("198.18.0.0/15"), netip.MustParsePrefix("0.0.0.0/8")}

func private(ip netip.Addr) bool {
	ip = ip.Unmap()
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() || ip.IsLinkLocalUnicast() || ip.IsMulticast() {
		return true
	}
	for _, p := range cgnat {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}

// endpoint memeriksa URL dan membuat client HTTP yang sesuai.
func endpoint(cfg Config) (string, *http.Client, error) {
	raw := cfg.Endpoint
	if cfg.Provider == "groq" {
		raw = groqURL
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return "", nil, errors.New("Endpoint AI tidak valid")
	}
	host := strings.ToLower(u.Hostname())
	loopback := host == "localhost" || host == "127.0.0.1" || host == "::1"
	if loopback && cfg.Provider != "custom" {
		return "", nil, errors.New("Endpoint loopback hanya boleh untuk provider kustom")
	}
	if !loopback && u.Scheme != "https" {
		return "", nil, errors.New("Endpoint AI remote harus memakai HTTPS")
	}
	dialer := &net.Dialer{}
	if !loopback {
		// Diperiksa saat menyambung, jadi DNS tidak bisa ditukar setelah pemeriksaan.
		dialer.Control = func(_, address string, _ syscall.RawConn) error {
			ap, err := netip.ParseAddrPort(address)
			if err != nil || private(ap.Addr()) {
				return errors.New("Endpoint AI tidak boleh mengarah ke jaringan privat")
			}
			return nil
		}
	}
	return raw, &http.Client{
		Transport:     &http.Transport{DialContext: dialer.DialContext, DisableKeepAlives: true},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}, nil
}

func once(cfg Config, system, user string) (string, int, time.Duration, error) {
	target, client, err := endpoint(cfg)
	if err != nil {
		return "", 0, 0, err
	}
	model := strings.ToLower(cfg.Model)
	body := map[string]any{"model": cfg.Model, "temperature": 0.8, "max_tokens": 160,
		"messages": []map[string]string{
			{"role": "system", "content": cut(system, 2000)},
			{"role": "user", "content": cut(user, 600)},
		}}
	if strings.Contains(model, "gpt-oss") || strings.Contains(model, "reasoning") {
		body["max_tokens"] = 700
	}
	if strings.Contains(model, "gpt-oss") {
		body["reasoning_effort"] = "low"
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return "", 0, 0, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 9*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(raw))
	if err != nil {
		return "", 0, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	if cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	}
	res, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", 0, 0, errors.New("AI terlalu lama menjawab")
		}
		return "", 0, 0, fmt.Errorf("AI tidak bisa dihubungi: %w", errors.Unwrap(err))
	}
	defer res.Body.Close()
	var out struct {
		Choices []struct {
			Message struct{ Content string } `json:"message"`
		} `json:"choices"`
		Error json.RawMessage `json:"error"`
	}
	decodeErr := json.NewDecoder(io.LimitReader(res.Body, 256<<10)).Decode(&out)
	if res.StatusCode/100 != 2 {
		var e struct{ Message string }
		_ = json.Unmarshal(out.Error, &e)
		seconds, _ := strconv.ParseFloat(res.Header.Get("Retry-After"), 64)
		what := fmt.Sprintf("HTTP %d", res.StatusCode)
		switch res.StatusCode {
		case 401, 403:
			what = fmt.Sprintf("API key ditolak (%d)", res.StatusCode)
		case 429:
			what = "Kena batas rate (429)"
		}
		return "", res.StatusCode, time.Duration(seconds * float64(time.Second)),
			errors.New(what + ": " + cut(e.Message, 200))
	}
	if decodeErr != nil || len(out.Choices) == 0 || out.Choices[0].Message.Content == "" {
		return "", res.StatusCode, 0, errors.New("Jawaban kosong")
	}
	return cut(strings.TrimSpace(out.Choices[0].Message.Content), 600), res.StatusCode, 0, nil
}
