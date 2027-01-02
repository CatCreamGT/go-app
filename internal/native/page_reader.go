// Location: internal/native/page_reader.go
package native

import (
	"rolive/locales"
	"strconv"
	"strings"

	"rolive/internal/chattts"
	"rolive/internal/native/icons"
	"rolive/internal/native/kit"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type readerForm struct {
	enabled, prefixOnly, sayName, skipEmoji, dedupe *ui.Signal[bool]
	prefix                                          *ui.Signal[string]
	maxQueue, maxLength                             *ui.Signal[int]
	everyone, followers, moderators                 *ui.Signal[bool]
	subscribers, gifters                            *ui.Signal[bool]
	allowed, ignored                                *ui.Signal[string]
}

func newReaderForm() *readerForm {
	return &readerForm{enabled: ui.NewSignal(false), prefixOnly: ui.NewSignal(true), sayName: ui.NewSignal(true),
		skipEmoji: ui.NewSignal(true), dedupe: ui.NewSignal(true), prefix: ui.NewSignal("."),
		maxQueue: ui.NewSignal(25), maxLength: ui.NewSignal(100),
		everyone: ui.NewSignal(true), followers: ui.NewSignal(false), moderators: ui.NewSignal(false),
		subscribers: ui.NewSignal(false), gifters: ui.NewSignal(false), allowed: ui.NewSignal(""), ignored: ui.NewSignal("")}
}

func (d *dashboard) loadReader() {
	c := d.state.Peek().Settings.Reader.Normalize()
	f := d.readerForm
	f.enabled.Set(c.Enabled)
	f.prefixOnly.Set(c.PrefixOnly)
	f.sayName.Set(c.SayName)
	f.skipEmoji.Set(c.SkipEmoji)
	f.dedupe.Set(c.Dedupe)
	f.prefix.Set(c.Prefix)
	f.maxQueue.Set(c.MaxQueue)
	f.maxLength.Set(c.MaxLength)
	f.everyone.Set(c.Everyone)
	f.followers.Set(c.Followers)
	f.moderators.Set(c.Moderators)
	f.subscribers.Set(c.Subscribers)
	f.gifters.Set(c.Gifters)
	f.allowed.Set(strings.Join(c.Allowed, ", "))
	f.ignored.Set(strings.Join(c.Ignored, ", "))
}

func (d *dashboard) saveReader() {
	f := d.readerForm
	c := chattts.Config{Enabled: f.enabled.Peek(), PrefixOnly: f.prefixOnly.Peek(), Prefix: f.prefix.Peek(),
		SayName: f.sayName.Peek(), SkipEmoji: f.skipEmoji.Peek(), Dedupe: f.dedupe.Peek(),
		MaxQueue: f.maxQueue.Peek(), MaxLength: f.maxLength.Peek(),
		Everyone: f.everyone.Peek(), Followers: f.followers.Peek(), Moderators: f.moderators.Peek(),
		Subscribers: f.subscribers.Peek(), Gifters: f.gifters.Peek(),
		Allowed: strings.Split(f.allowed.Peek(), ","), Ignored: strings.Split(f.ignored.Peek(), ",")}.Normalize()
	d.tools.showRules.Set(false)
	if !c.Enabled {
		d.stopReading()
	}
	d.putSettings(map[string]any{"reader": c}, func() {
		d.toast("", locales.TtsRules(), locales.TtsSettingsSaved())
	})
}

func chip(label string, selected func() bool, pick func()) {
	ui.Button(label).OnClick(pick).Style(kit.Ghost, s.Padding(6, 14), s.Radius(8), s.BorderWidth(1),
		kit.Paint(func(p kit.Palette) s.Attr {
			if selected() {
				return s.Of(s.BorderColor(p.Accent), s.TextColor(p.Accent))
			}
			return s.BorderColor(p.Line)
		}))
}

func numberChips(value *ui.Signal[int], values ...int) {
	ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
		for _, v := range values {
			chip(strconv.Itoa(v), func() bool { return value.Get() == v }, func() { value.Set(v) })
		}
	})
}

var glyphs = icons.Load(nil)

func sectionHead(icon, title, hint string) {
	ui.Row().Style(s.Gap(12), s.Align(s.Center), s.Grow(1), s.Shrink(0)).Children(func() {
		ui.Column().Style(s.Width(36), s.Height(36), s.Radius(10), s.Shrink(0), s.Align(s.Center), s.Justify(s.Center),
			kit.Paint(func(p kit.Palette) s.Attr { return s.Background(p.Accent.Alpha(0.16)) })).Children(func() {
			glyphs.Sized(icon, 18, icons.Accent)
		})
		ui.Column().Style(s.Grow(1), s.Width(0), s.Gap(2)).Children(func() {
			ui.Text(title).Style(s.FontSize(15), s.FontWeight(s.Bold))
			ui.Text(hint).Style(s.FontSize(12), kit.Muted())
		})
	})
}

func tile() s.Attr {
	return s.Of(s.Padding(8, 12), s.Radius(10), s.Shrink(0), kit.Paint(func(p kit.Palette) s.Attr { return s.Background(p.BG) }))
}

func toggleRow(value *ui.Signal[bool], title, hint string) {
	ui.Row().Style(tile(), s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Width(0), s.Gap(1)).Children(func() {
			ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Bold))
			if hint != "" {
				ui.Text(hint).Style(s.FontSize(11), kit.Muted())
			}
		})
		ui.Switch(value, "").Label(title)
	})
}

func chipTile(title string, value *ui.Signal[int], values ...int) {
	ui.Row().Style(tile(), s.Gap(10), s.Align(s.Center), s.Wrap(true)).Children(func() {
		ui.Text(title).Style(s.Grow(1), s.FontSize(13), s.FontWeight(s.Bold))
		numberChips(value, values...)
	})
}

func rulePanel(icon, title, hint string, body func()) {
	ui.Column().Style(s.Grow(1), s.Basis(330), s.Padding(14), s.Gap(8), s.Radius(14), s.BorderWidth(1), s.Align(s.Stretch),
		kit.Paint(func(p kit.Palette) s.Attr { return s.BorderColor(p.Line) })).Children(func() {
		ui.Row().Style(s.Shrink(0), s.Margin(0, 0, 4, 0)).Children(func() { sectionHead(icon, title, hint) })
		body()
	})
}

func label(text string) {
	ui.Text(text).Style(s.FontSize(12), kit.Muted(), s.Margin(4, 0, 0, 0))
}

func (d *dashboard) readerRules() {
	f := d.readerForm
	ui.ScrollView().Style(s.MaxHeight(440), s.Gap(12), s.Align(s.Stretch)).Children(func() {
		toggleRow(f.enabled, locales.TtsReadCommentsAloud(), locales.TtsViewerCommentsAreReadAloud())
		ui.Row().Style(s.Gap(14), s.Wrap(true), s.Shrink(0), s.Align(s.Stretch)).Children(func() {
			rulePanel("users", locales.TtsAllowedUsers(), locales.TtsChooseWhoCanTriggerThe(), func() {
				toggleRow(f.everyone, locales.TtsEveryone(), locales.TtsIgnoresTheFiltersBelow())
				label(locales.TtsWhenOffMatchingAnyOne())
				toggleRow(f.followers, "Followers", "")
				toggleRow(f.moderators, "Moderator", "")
				toggleRow(f.subscribers, "Subscribers", "")
				toggleRow(f.gifters, locales.TtsGifters(), "")
				label(locales.TtsAlwaysAllowedUsernamesCommaSeparated())
				field(f.allowed, "budi, ani")
			})
			rulePanel("chat", locales.TtsChatFilter(), locales.TtsWhichMessagesAreRead(), func() {
				ui.Row().Style(s.Gap(8), s.Wrap(true), s.Shrink(0)).Children(func() {
					chip(locales.TtsAllComments(), func() bool { return !f.prefixOnly.Get() }, func() { f.prefixOnly.Set(false) })
					chip(locales.TtsPrefixOnly(), func() bool { return f.prefixOnly.Get() }, func() { f.prefixOnly.Set(true) })
				})
				ui.Row().Style(s.Gap(8), s.Wrap(true), s.Shrink(0)).Children(func() {
					for _, p := range []string{".", "/", "!", "#"} {
						chip(p, func() bool { return f.prefix.Get() == p }, func() { f.prefix.Set(p) })
					}
				})
				toggleRow(f.sayName, locales.TtsSayTheName(), "")
				toggleRow(f.skipEmoji, locales.TtsSkipEmoji(), locales.TtsIncludingCodesLikeLaughcry())
				label(locales.TtsIgnoredWordsCommaSeparated())
				field(f.ignored, "judi, slot")
				label(locales.TtsAntiSpam())
				toggleRow(f.dedupe, locales.TtsDonTRepeatTheSame(), "")
				chipTile(locales.TtsMaxQueue(), f.maxQueue, 10, 25, 50)
				chipTile(locales.TtsMaxLength(), f.maxLength, 50, 100, 200)
			})
		})
	})
	d.iconed(ui.PrimaryButton(""), "check", locales.TtsSave(), icons.White).OnClick(d.gated(d.saveReader)).Style(s.AlignSelf(s.End), s.Padding(8, 28))
}
