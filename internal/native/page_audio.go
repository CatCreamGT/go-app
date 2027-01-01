// Location: internal/native/page_audio.go
package native

import (
	"os"
	"path/filepath"
	"rolive/locales"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"rolive/internal/native/icons"
	"rolive/internal/native/kit"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	historyLimit = 50
	mp3Limit     = 220
)

type spoken struct{ At, Name, Text string }

type mp3Form struct {
	voice, text *ui.Signal[string]
	busy        *ui.Signal[bool]
}

func newMP3Form() *mp3Form {
	return &mp3Form{voice: ui.NewSignal(""), text: ui.NewSignal(""), busy: ui.NewSignal(false)}
}

func (d *dashboard) loadVoice() {
	for _, p := range d.state.Peek().VoiceCatalog.Presets {
		if d.mp3.voice.Peek() == "" && p.Lang == d.voiceLang() {
			d.mp3.voice.Set(p.Label)
		}
	}
}

func (d *dashboard) historyCard() {
	ui.Column().Style(kit.Card, s.Shrink(0), s.Gap(12), s.Align(s.Stretch)).Children(func() {
		ui.Row().Style(s.Gap(12), s.Wrap(true), s.Align(s.Center), s.Shrink(0)).Children(func() {
			sectionHead("clock", locales.TtsTtsHistory(), locales.TtsLatestMessagesReadAloud())
			ui.Row().Style(s.Width(260), s.Gap(8), s.Align(s.Center)).Children(func() {
				d.icons.Sized("search", 18, icons.Muted)
				field(d.historyFilter, locales.TtsSearchNameOrMessage()).Style(s.Grow(1), s.Width(0))
			})
		})
		ui.ScrollView().Style(s.MaxHeight(220), s.MinHeight(80), s.Gap(8), s.Align(s.Stretch)).Children(func() {
			ui.Dynamic(func() {
				query, found := strings.ToLower(d.historyFilter.Get()), false
				for _, item := range d.history.Get() {
					if !strings.Contains(strings.ToLower(item.Name+" "+item.Text), query) {
						continue
					}
					found = true
					ui.Row().Style(tile(), s.Gap(10)).Children(func() {
						ui.Text(item.At).Style(s.FontSize(12), kit.Muted())
						ui.Text(item.Text).Style(s.Grow(1), s.Width(0))
					})
				}
				if !found {
					ui.Text(locales.TtsNoMessagesReadYet()).Style(kit.Muted(), s.AlignSelf(s.Center), s.Margin(28, 0))
				}
			})
		})
	})
}

func (d *dashboard) mp3Card() {
	labels := []string{}
	for _, p := range d.state.Peek().VoiceCatalog.Presets {
		labels = append(labels, p.Label)
	}
	ui.Column().Style(kit.Card, s.Shrink(0), s.Gap(12), s.Align(s.Stretch)).Children(func() {
		ui.Row().Style(s.Shrink(0)).Children(func() {
			sectionHead("tts", locales.TtsCreateMp3Audio(), locales.TtsTurnTextIntoAudioAnd())
		})
		ui.Row().Style(s.Gap(10), s.Wrap(true), s.Align(s.End), s.Shrink(0)).Children(func() {
			ui.Column().Style(s.Width(200), s.Gap(4), s.Align(s.Stretch)).Children(func() {
				label(d.translate("Suara"))
				ui.Select(d.mp3.voice, labels).Label(d.translate("Suara"))
			})
			ui.Column().Style(s.Grow(1), s.Basis(260), s.Gap(4), s.Align(s.Stretch)).Children(func() {
				ui.Dynamic(func() {
					label(locales.TtsText() + "  " + strconv.Itoa(utf8.RuneCountInString(d.mp3.text.Get())) + "/" + strconv.Itoa(mp3Limit))
				})
				field(d.mp3.text, locales.TtsTypeTheTextToTurn())
			})
			button := ui.ButtonBase().Label(locales.TtsCreateMp3()).OnClick(d.gated(d.makeMP3))
			button.Style(kit.GradientFill(), s.TextColor(kit.White), s.Radius(8), s.Padding(9, 18), s.Gap(8), s.Align(s.Center))
			button.Children(func() {
				d.icons.Sized("download", 18, icons.White)
				ui.Text(locales.TtsCreateMp3())
			})
		})
	})
}

func (d *dashboard) makeMP3() {
	text := strings.TrimSpace(d.mp3.text.Peek())
	preset := ""
	for _, p := range d.state.Peek().VoiceCatalog.Presets {
		if p.Label == d.mp3.voice.Peek() {
			preset = p.ID
		}
	}
	if text == "" || preset == "" || d.mp3.busy.Peek() {
		return
	}
	if utf8.RuneCountInString(text) > mp3Limit {
		d.fail(locales.TtsTextIsTooLong())
		return
	}
	d.mp3.busy.Set(true)
	saved := ""
	d.async(func() error {
		data, err := d.client.Fetch("/api/tts", map[string]any{"preset": preset, "text": text, "preview": true})
		if err != nil {
			return err
		}
		dir, err := os.MkdirTemp("", "rolive-mp3")
		if err != nil {
			return err
		}
		defer os.RemoveAll(dir)
		name := "rolive-" + time.Now().Format("20060102-150405") + ".mp3"
		file := filepath.Join(dir, name)
		if err := os.WriteFile(file, data, 0o600); err != nil {
			return err
		}
		saved, err = mygo.Dialog.SaveCopy(file, name)
		return err
	}, func(err error) {
		d.mp3.busy.Set(false)
		if err != nil {
			d.fail(err.Error())
		} else if saved != "" {
			d.toast("", locales.TtsCreateMp3Audio(), locales.TtsAudioSaved())
		}
	})
}
