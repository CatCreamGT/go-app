// Package tts membuat suara lewat layanan Edge TTS.
package tts

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"

	"github.com/gorilla/websocket"
)

const (
	token    = "6A5AA1D4EAFF4E9FB37E23D68491D6F4"
	endpoint = "wss://speech.platform.bing.com/consumer/speech/synthesize/readaloud/edge/v1"
	version  = "143.0.3650.96"
	maxText  = 220
	maxCache = 60
	maxAudio = 2 << 20
	attempts = 3
	backoff  = 500 * time.Millisecond
)

var percent = regexp.MustCompile(`^[+-]\d{1,2}%$`)

type Engine struct {
	url   string
	skew  atomic.Int64  // selisih jam server (time.Duration)
	slots chan struct{} // membatasi sintesis yang berjalan bersamaan
	mu    sync.Mutex    // melindungi cache
	cache map[string][]byte
	order []string
}

func New() *Engine {
	return &Engine{url: endpoint, cache: map[string][]byte{}, slots: make(chan struct{}, 2)}
}

// Preset membuat suara dengan preset karakter, ditambah kecepatan dan volume
// pilihan pengguna.
func (e *Engine) Preset(text, id string, speed, volume int) ([]byte, error) {
	p, ok := find(id)
	if !ok {
		return nil, errors.New("suara tidak dikenal")
	}
	base, _ := strconv.Atoi(strings.TrimSuffix(p.rate, "%"))
	rate := fmt.Sprintf("%+d%%", max(-99, min(base+speed, 99)))
	return e.speak(text, p.voice, rate, p.pitch, max(0, min(volume, 100)))
}

// Speak mengembalikan audio MP3.
func (e *Engine) Speak(text, voice, rate, pitch string) ([]byte, error) {
	return e.speak(text, voice, rate, pitch, 100)
}

func (e *Engine) speak(text, voice, rate, pitch string, volume int) ([]byte, error) {
	if !slices.Contains([]string{ardi, gadis, guy, jenny}, voice) {
		return nil, errors.New("suara tidak dikenal")
	}
	if !percent.MatchString(rate) {
		rate = "+0%"
	}
	if !percent.MatchString(pitch) {
		pitch = "+0%"
	}
	if text = speakable(text); text == "" {
		return nil, errors.New("teks kosong")
	}
	key := strings.Join([]string{voice, rate, pitch, strconv.Itoa(volume), text}, "|")

	if audio, ok := e.cached(key); ok {
		return audio, nil
	}
	// Satu teks yang macet tidak boleh menahan semua antrean di belakangnya.
	e.slots <- struct{}{}
	defer func() { <-e.slots }()
	audio, err := e.retry(text, voice, rate, pitch, volume)
	if err != nil {
		return nil, err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, ok := e.cache[key]; ok {
		return audio, nil
	}
	e.cache[key] = audio
	if e.order = append(e.order, key); len(e.order) > maxCache {
		delete(e.cache, e.order[0])
		e.order = e.order[1:]
	}
	return audio, nil
}

func (e *Engine) cached(key string) ([]byte, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	audio, ok := e.cache[key]
	return audio, ok
}

// retry mengulang dengan koneksi baru, karena server atau jaringan kadang memutus.
func (e *Engine) retry(text, voice, rate, pitch string, volume int) (audio []byte, err error) {
	for i := 1; i <= attempts; i++ {
		if audio, err = e.synth(text, voice, rate, pitch, volume); err == nil {
			return audio, nil
		}
		log.Printf("[TTS] gagal (%d/%d): %v", i, attempts, err)
		if i < attempts {
			time.Sleep(time.Duration(i) * backoff)
		}
	}
	return nil, err
}

// speakable membuang emoji, simbol, dan karakter kontrol.
func speakable(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.So, r) || r == '\u200d' || r == '\ufe0f' {
			return ' '
		}
		return r
	}, s)
	r := []rune(strings.Join(strings.Fields(s), " "))
	return string(r[:min(len(r), maxText)])
}

func id() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

var headers = http.Header{
	"User-Agent":    {"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/143.0.0.0 Safari/537.36 Edg/143.0.0.0"},
	"Origin":        {"chrome-extension://jdiccldimpdaibmpdkjnbmckianbfold"},
	"Pragma":        {"no-cache"},
	"Cache-Control": {"no-cache"},
}

// handshake menambah cookie muid acak, seperti yang dikirim browser Edge.
func handshake() http.Header {
	h := headers.Clone()
	h.Set("Cookie", "muid="+strings.ToUpper(id())+";")
	return h
}

func (e *Engine) address() string {
	return e.url + "?TrustedClientToken=" + token + "&Sec-MS-GEC=" + secToken(time.Now().Add(time.Duration(e.skew.Load()))) +
		"&Sec-MS-GEC-Version=2-" + version + "&ConnectionId=" + id()
}

func (e *Engine) synth(text, voice, rate, pitch string, volume int) ([]byte, error) {
	dialer := websocket.Dialer{HandshakeTimeout: 5 * time.Second, Proxy: http.ProxyFromEnvironment}
	conn, res, err := dialer.Dial(e.address(), handshake())
	// Jam komputer meleset membuat token ditolak (403): ikuti jam server, coba sekali lagi.
	if err != nil && res != nil && res.StatusCode == http.StatusForbidden {
		if server, perr := http.ParseTime(res.Header.Get("Date")); perr == nil {
			e.skew.Store(int64(time.Until(server)))
			conn, res, err = dialer.Dial(e.address(), handshake())
		}
	}
	if err != nil {
		if res != nil {
			return nil, fmt.Errorf("Edge TTS menolak (HTTP %d)", res.StatusCode)
		}
		return nil, fmt.Errorf("tidak bisa menyambung ke Edge TTS: %w", err)
	}
	defer conn.Close()
	// Batas tunggu balasan, supaya koneksi macet tetap diulang.
	conn.SetReadDeadline(time.Now().Add(8 * time.Second))
	conn.SetWriteDeadline(time.Now().Add(4 * time.Second))
	conn.SetReadLimit(maxAudio)

	config := "Content-Type:application/json; charset=utf-8\r\nPath:speech.config\r\n\r\n" +
		`{"context":{"synthesis":{"audio":{"metadataoptions":{"sentenceBoundaryEnabled":"false","wordBoundaryEnabled":"false"},"outputFormat":"audio-24khz-48kbitrate-mono-mp3"}}}}`
	var safe bytes.Buffer
	xml.EscapeText(&safe, []byte(text))
	ssml := "X-RequestId:" + id() + "\r\nContent-Type:application/ssml+xml\r\nPath:ssml\r\n\r\n" +
		"<speak version='1.0' xmlns='http://www.w3.org/2001/10/synthesis' xmlns:mstts='https://www.w3.org/2001/mstts' xml:lang='" + voice[:5] + "'>" +
		"<voice name='" + voice + "'><prosody pitch='" + pitch + "' rate='" + rate + "' volume='" + fmt.Sprintf("%+d%%", volume-100) + "'>" + safe.String() +
		"</prosody></voice></speak>"
	for _, msg := range []string{config, ssml} {
		if err := conn.WriteMessage(websocket.TextMessage, []byte(msg)); err != nil {
			return nil, err
		}
	}

	var audio []byte
	first := true
	for {
		kind, data, err := conn.ReadMessage()
		if err != nil {
			return nil, fmt.Errorf("Edge TTS terputus: %w", err)
		}
		if first {
			first = false
			conn.SetReadDeadline(time.Now().Add(8 * time.Second))
		}
		if kind == websocket.TextMessage && bytes.Contains(data, []byte("Path:turn.end")) {
			if len(audio) == 0 {
				return nil, errors.New("audio kosong")
			}
			return audio, nil
		}
		// Pesan biner: 2 byte panjang header, header, lalu audio.
		if kind == websocket.BinaryMessage && len(data) >= 2 {
			n := 2 + int(binary.BigEndian.Uint16(data))
			if n <= len(data) && bytes.Contains(data[2:n], []byte("Path:audio")) {
				if audio = append(audio, data[n:]...); len(audio) > maxAudio {
					return nil, errors.New("audio terlalu besar")
				}
			}
		}
	}
}
