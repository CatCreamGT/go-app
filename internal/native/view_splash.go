package native

import (
	"bytes"
	"encoding/binary"
	"math"
	"rolive/internal/native/kit"

	"github.com/egoist/mygo/audio"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const sampleRate = 44100

// note is one tone of a chime, sliding from one frequency to another.
type note struct{ from, to, start, length, gain float64 }

var (
	opening = []note{{180, 900, .05, .6, .05}, {659.25, 659.25, .55, .9, .12}, {880, 880, .68, 1, .1}, {1318.5, 1318.5, .95, .7, .04}}
	closing = []note{{880, 880, .05, .5, .09}, {700, 200, .1, .5, .06}, {440, 440, .2, .7, .08}}
)

// wave renders the notes as a mono 16-bit WAV file.
func wave(notes []note) []byte {
	end := 0.0
	for _, n := range notes {
		end = max(end, n.start+n.length)
	}
	mix := make([]float64, int(end*sampleRate))
	for _, n := range notes {
		phase, first := 0.0, int(n.start*sampleRate)
		count := int(n.length * sampleRate)
		for i := range count {
			at := float64(i) / float64(count)
			phase += 2 * math.Pi * n.from * math.Pow(n.to/n.from, at) / sampleRate
			envelope := min(1, float64(i)/(0.02*sampleRate)) * math.Pow(1-at, 2)
			if first+i < len(mix) {
				mix[first+i] += math.Sin(phase) * n.gain * envelope
			}
		}
	}
	samples := make([]int16, len(mix))
	for i, v := range mix {
		samples[i] = int16(max(-1, min(1, v)) * math.MaxInt16)
	}
	var out bytes.Buffer
	size := uint32(len(samples) * 2)
	for _, part := range []any{[]byte("RIFF"), 36 + size, []byte("WAVEfmt "), uint32(16), uint16(1), uint16(1),
		uint32(sampleRate), uint32(sampleRate * 2), uint16(2), uint16(16), []byte("data"), size, samples} {
		_ = binary.Write(&out, binary.LittleEndian, part)
	}
	return out.Bytes()
}

func chime(notes []note) {
	go func() {
		if sound, err := audio.DecodeSound(wave(notes)); err == nil {
			sound.Play()
		}
	}()
}

func (d *dashboard) splashView() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(14),
		kit.Paint(func(p kit.Palette) s.Attr { return s.Of(s.Background(p.BG), s.TextColor(p.Text)) })).Children(func() {
		if d.logo != nil {
			ui.Image(d.logo).Fit(ui.Contain).Style(s.Width(120), s.Height(120))
		}
		ui.Text(d.translate("Memuat...")).Style(s.FontSize(32), s.FontWeight(s.Bold))
		ui.Spinner()
	})
}
