// Location: internal/native/look.go
package native

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Warna aplikasi fitur pelanggan, skala tampilan gratis.

type accent struct {
	id, name         string
	dark, light      string // warna utama tiap tema
	darkBg, lightBg  string // latar lembut tiap tema
	gradFrom, gradTo string
}

// accents[0] adalah bawaan, dipakai juga oleh yang belum berlangganan.
var accents = []accent{
	{"safir", "Safir", "#3ea6ff", "#1a73d9", "#0f2237", "#e3effd", "#2a8cff", "#18c6f0"},
	{"aqua", "Aquamarine", "#14d1d1", "#0b8a8a", "#0a2a2c", "#def7f7", "#0eb5c4", "#22ddc8"},
	{"zamrud", "Zamrud", "#10c48f", "#08805c", "#0a2a21", "#def6ee", "#0aa678", "#2fd3a0"},
	{"hijau", "Hijau limau", "#35cc1f", "#23820f", "#132a0f", "#e6f7e2", "#27a815", "#5cd62b"},
	{"emas", "Emas", "#d9a11a", "#8f6800", "#2b220a", "#faf0d5", "#b07d00", "#dcaa1f"},
	{"amber", "Amber", "#ff8a1f", "#bd5700", "#301c0a", "#ffeeda", "#f26b00", "#ff9d2e"},
	{"merah", "Merah", "#ff5258", "#cc1f26", "#331216", "#fde4e5", "#e0242c", "#ff5a4d"},
	{"pink", "Merah muda", "#ff5c8d", "#cc2a5e", "#33121f", "#fde5ee", "#f0356f", "#ff6f9c"},
	{"fuchsia", "Fuchsia", "#ff45d3", "#b9159a", "#32102b", "#fde3f7", "#e01fbc", "#ff58c8"},
	{"ungu", "Ungu", "#a46bff", "#6b2fd6", "#211538", "#eee6fd", "#8040f0", "#b56bff"},
}

const (
	scaleMin     = 75
	scaleMax     = 150
	scaleStep    = 5
	scaleDefault = 100
	lockedDim    = 0.35
)

var (
	accentID  = ui.NewSignal("safir")
	zoomValue = ui.NewSignal(float64(scaleDefault))
)

func accentOf(id string) accent {
	for _, a := range accents {
		if a.id == id {
			return a
		}
	}
	return accents[0]
}

func paletteFor(dark bool, id string) palette {
	a := accentOf(id)
	p, main, bg := lightPalette, a.light, a.lightBg
	if dark {
		p, main, bg = darkPalette, a.dark, a.darkBg
	}
	p.accent, p.accentBg = s.Hex(main), s.Hex(bg)
	return p
}

// gradientFill mewarnai tombol utama sesuai warna yang dipilih.
func gradientFill() s.Attr {
	return s.Dynamic(func() s.Attr {
		a := accentOf(accentID.Get())
		return ui.GradientFill(ui.LinearGradient{Angle: 135, Stops: []ui.GradientStop{
			{Color: s.Hex(a.gradFrom), At: 0}, {Color: s.Hex(a.gradTo), At: 1}}})
	})
}

type look struct {
	Accent string `json:"accent"`
	Scale  int    `json:"scale"`
}

func lookFile() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "rolive-native-look")
}

func loadLook() look {
	l := look{Accent: accents[0].id, Scale: scaleDefault}
	if raw, err := os.ReadFile(lookFile()); err == nil {
		_ = json.Unmarshal(raw, &l)
	}
	if l.Scale < scaleMin || l.Scale > scaleMax {
		l.Scale = scaleDefault
	}
	return l
}

// applyLook memakai warna tersimpan hanya selama langganan aktif.
func (d *dashboard) applyLook() {
	l := loadLook()
	if !d.state.Peek().License.Active {
		l.Accent = accents[0].id
	}
	accentID.Set(l.Accent)
	zoomValue.Set(float64(l.Scale))
	d.ctx.SetZoom(float32(l.Scale) / 100)
	d.setDark(isDark.Peek())
}

func (d *dashboard) saveLook(change func(*look)) {
	l := loadLook()
	change(&l)
	if raw, err := json.Marshal(l); err == nil && lookFile() != "" {
		_ = os.WriteFile(lookFile(), raw, 0o600)
	}
	d.applyLook()
}

func (d *dashboard) pickAccent(id string) {
	if !d.state.Peek().License.Active {
		d.subscribe()
		return
	}
	d.saveLook(func(l *look) { l.Accent = id })
}

func (d *dashboard) commitScale() {
	n := int(zoomValue.Peek() + 0.5)
	d.saveLook(func(l *look) { l.Scale = n })
}

func (d *dashboard) lookHeading(icon, name, text string) {
	d.cardTitle(icon, d.translate(name))
	ui.Text(d.translate(text)).Style(muted())
}

func (d *dashboard) accentSwatches() {
	ui.Row().Style(s.Gap(14), s.Wrap(true)).Children(func() {
		for _, a := range accents {
			b := ui.Button("").Label(a.name).OnClick(func() { d.pickAccent(a.id) })
			b.Style(ghost, s.Padding(4), s.Gap(6), s.Width(84), s.Align(s.Center))
			b.Children(func() {
				ui.Column().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
					ui.Box().Style(s.Width(40), s.Height(40), s.Radius(99), s.Align(s.Center), s.Justify(s.Center),
						s.Background(s.Hex(a.dark)), s.TextColor(s.Hex("#ffffff"))).Children(func() {
						if accentID.Get() == a.id {
							ui.Text("✓").Style(s.FontWeight(s.Bold))
						}
					})
					ui.Text(d.translate(a.name)).Style(s.FontSize(12), muted())
				})
			})
		}
	})
}

func (d *dashboard) accentCard() {
	ui.Box().Style(card, s.Shrink(0), s.Position(s.Relative), s.Align(s.Stretch)).Children(func() {
		body := ui.Column().Style(s.Gap(10), s.Align(s.Stretch), s.Dynamic(func() s.Attr {
			if d.state.Get().License.Active {
				return s.Opacity(1)
			}
			return s.Opacity(lockedDim)
		}))
		body.Children(func() {
			d.lookHeading("sun", "Warna aplikasi", "Pilih warna utama tampilan. Perubahan langsung terlihat.")
			d.accentSwatches()
		})
		ui.Dynamic(func() {
			if d.state.Get().License.Active {
				return
			}
			ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
				s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				button(d.translate("Berlangganan untuk membuka"), true, d.subscribe)
				ui.Box().Style(s.Position(s.Absolute), s.Top(12), s.Right(12)).Children(func() {
					d.icons.show("lock")
				})
			})
		})
	})
}

func (d *dashboard) scaleCard() {
	ui.Column().Style(card, s.Shrink(0), s.Gap(10), s.Align(s.Stretch)).Children(func() {
		d.lookHeading("panel", "Skala tampilan", "Ubah ukuran semua elemen. 125% cocok untuk layar 2K, 150% untuk 4K.")
		ui.Row().Style(s.Gap(14), s.Align(s.Center)).Children(func() {
			slider := ui.StepSlider(zoomValue, scaleMin, scaleMax, scaleStep).Label(d.translate("Skala tampilan"))
			slider.Style(s.Grow(1))
			slider.OnPointer(func(ev ui.PointerEvent) {
				if ev.Kind == ui.PointerRelease {
					d.commitScale()
				}
			})
			slider.OnKeyUp(func(ui.KeyEvent) bool {
				d.commitScale()
				return false
			})
			ui.Dynamic(func() {
				ui.Text(strconv.Itoa(int(zoomValue.Get()+0.5))+"%").Style(s.Width(48), s.FontWeight(s.Semibold))
			})
		})
	})
}

func (d *dashboard) lookSettings() {
	d.accentCard()
	d.scaleCard()
}
