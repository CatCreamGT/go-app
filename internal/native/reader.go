// Location: internal/native/reader.go
package native

import (
	"log"
	"sync"
	"time"

	"rolive/internal/chattts"

	"github.com/egoist/mygo/audio"
)

type reader struct {
	mu      sync.Mutex
	queue   chattts.Queue
	busy    bool
	enabled bool
	player  *audio.Player
}

func (d *dashboard) readAloud(e Event) {
	cfg := d.state.Peek().Settings.Reader
	if e.Type != "chat" {
		return
	}
	said, preset := "bilang", "ardi"
	if isEnglish() {
		said, preset = "says", "guy"
	}
	r := &d.reader
	r.mu.Lock()
	defer r.mu.Unlock()
	r.enabled = cfg.Enabled
	if r.queue.Add(cfg, chattts.Message{UID: e.SenderUID, Name: e.Sender, Text: e.Message,
		Follower: e.Follower, Moderator: e.Moderator, Subscriber: e.Subscriber, Gifter: e.Gifter}, said, time.Now()) && !r.busy {
		r.busy = true
		go d.speakQueue(preset)
	}
}

func (d *dashboard) stopReading() {
	r := &d.reader
	r.mu.Lock()
	defer r.mu.Unlock()
	r.enabled = false
	r.queue.Clear()
	if r.player != nil {
		r.player.Stop()
	}
}

func (d *dashboard) speakQueue(preset string) {
	r := &d.reader
	for {
		r.mu.Lock()
		item, ok := r.queue.Next()
		if !ok || !r.enabled {
			r.busy = false
			r.mu.Unlock()
			return
		}
		r.mu.Unlock()
		if err := d.say(preset, item.Text); err != nil {
			log.Println("baca komentar:", err)
			continue
		}
		at := time.Now().Format("15:04")
		d.ctx.Post(func() {
			list := append([]spoken{{at, item.Name, item.Text}}, d.history.Peek()...)
			d.history.Set(list[:min(len(list), historyLimit)])
		})
	}
}

func (d *dashboard) say(preset, text string) error {
	data, err := d.client.Fetch("/api/tts", map[string]any{"preset": preset, "text": text})
	if err != nil {
		return err
	}
	sound, err := audio.DecodeSound(data)
	if err != nil {
		return err
	}
	r := &d.reader
	d.playback.Lock()
	defer d.playback.Unlock()
	r.mu.Lock()
	if !r.enabled {
		r.mu.Unlock()
		return nil
	}
	player := sound.Play()
	r.player = player
	r.mu.Unlock()
	defer player.Close()
	deadline := time.Now().Add(sound.Duration() + time.Second)
	for time.Now().Before(deadline) {
		time.Sleep(100 * time.Millisecond)
		r.mu.Lock()
		on := r.enabled
		r.mu.Unlock()
		if !on || !player.Playing() && player.Position() > 0 {
			break
		}
	}
	return player.Err()
}
