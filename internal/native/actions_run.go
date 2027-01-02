package native

import (
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"rolive/internal/actions"

	"github.com/egoist/mygo/audio"
)

const maxSound = 5 << 20

type actionJob struct {
	action     actions.Action
	name, gift string
}

type actionRunner struct {
	mu     sync.Mutex
	engine actions.Engine
	queue  []actionJob
	busy   bool
}

func (d *dashboard) runEvent(e Event) {
	d.actions.run.mu.Lock()
	hit := d.actions.run.engine.Match(d.state.Peek().Settings.Actions.Current(), actions.Event{Type: e.Type, UID: e.SenderUID,
		Message: e.Message, Gift: e.GiftName, Count: e.Count, Diamonds: e.Diamonds, Final: e.IsFinal, Sim: e.Sim,
		Follower: e.Follower, Moderator: e.Moderator, Subscriber: e.Subscriber, Gifter: e.Gifter}, time.Now())
	d.actions.run.mu.Unlock()
	for _, a := range hit {
		d.enqueue(actionJob{a, e.Sender, e.GiftName})
	}
}

func (d *dashboard) enqueue(job actionJob) {
	r := &d.actions.run
	r.mu.Lock()
	defer r.mu.Unlock()
	r.queue = append(r.queue, job)
	if extra := len(r.queue) - actions.MaxQueue; extra > 0 {
		r.queue = r.queue[extra:]
	}
	if !r.busy {
		r.busy = true
		go d.drainActions()
	}
}

func (d *dashboard) drainActions() {
	r := &d.actions.run
	preset := "ardi"
	if isEnglish() {
		preset = "guy"
	}
	for {
		r.mu.Lock()
		if len(r.queue) == 0 {
			r.busy = false
			r.mu.Unlock()
			return
		}
		job := r.queue[0]
		r.queue = r.queue[1:]
		r.mu.Unlock()
		if job.action.Sound && job.action.File != "" {
			data, err := os.ReadFile(filepath.Join(soundDir(), filepath.Base(job.action.File)))
			if err == nil {
				err = d.playSound(data)
			}
			if err != nil {
				log.Println("putar suara:", err)
			}
		}
		if text := job.action.Say(job.name, job.gift); job.action.Speak && text != "" {
			request := map[string]any{"preset": preset, "text": text}
			if job.action.Voice != "" {
				request["preset"], request["preview"] = job.action.Voice, true
			}
			data, err := d.client.Fetch("/api/tts", request)
			if err == nil {
				err = d.playSound(data)
			}
			if err != nil {
				log.Println("ucapkan teks:", err)
			}
		}
	}
}

func (d *dashboard) playSound(data []byte) error {
	sound, err := audio.DecodeSound(data)
	if err != nil {
		return err
	}
	d.playback.Lock()
	defer d.playback.Unlock()
	player := sound.Play()
	defer player.Close()
	deadline := time.Now().Add(min(sound.Duration(), 30*time.Second) + time.Second)
	for time.Now().Before(deadline) {
		time.Sleep(100 * time.Millisecond)
		if !player.Playing() && player.Position() > 0 {
			break
		}
	}
	return player.Err()
}

func soundDir() string {
	base, err := os.UserConfigDir()
	if err != nil {
		base = os.TempDir()
	}
	return filepath.Join(base, "rolive-go", "sounds")
}

func importSound(source string) (string, error) {
	in, err := os.Open(source)
	if err != nil {
		return "", err
	}
	defer in.Close()
	data, err := io.ReadAll(io.LimitReader(in, maxSound+1))
	if err != nil {
		return "", err
	}
	if len(data) > maxSound {
		return "", errors.New("audio terlalu besar")
	}
	if _, err := audio.DecodeSound(data); err != nil {
		return "", err
	}
	if err := os.MkdirAll(soundDir(), 0o700); err != nil {
		return "", err
	}
	base := strings.TrimSuffix(filepath.Base(source), filepath.Ext(source))
	name := strconv.FormatInt(time.Now().UnixMilli(), 36) + "-" + base + ".mp3"
	return name, os.WriteFile(filepath.Join(soundDir(), name), data, 0o600)
}

func soundLabel(file string) string {
	if file == "" {
		return ""
	}
	_, name, ok := strings.Cut(file, "-")
	if !ok {
		return file
	}
	return name
}
