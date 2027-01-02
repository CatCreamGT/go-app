package native

import (
	"rolive/locales"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"rolive/internal/native/icons"
	"rolive/internal/native/kit"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type deviceItem struct {
	ID       string `json:"device_id"`
	Name     string `json:"name"`
	LastSeen string `json:"last_seen"`
	Platform string `json:"platform"`
}

type deviceList struct {
	This    string
	Devices []deviceItem
}

func (d *dashboard) loadDevices() {
	go func() {
		raw, err := d.client.File("/api/license/devices")
		var list deviceList
		if err == nil {
			err = json.Unmarshal(raw, &list)
		}
		d.ctx.Post(func() {
			if err != nil {
				d.fail("Daftar perangkat gagal dimuat")
				return
			}
			d.devices.Set(&list)
		})
	}()
}

func (d *dashboard) editDevice(id, name string, remove bool) {
	go func() {
		err := d.client.Post("/api/license/devices", map[string]any{"id": id, "name": name, "remove": remove})
		d.ctx.Post(func() {
			if err != nil {
				d.fail(err.Error())
				return
			}
			d.editing.Set("")
			d.loadDevices()
		})
	}()
}

func (d *dashboard) devicesPage() {
	// Diambil ulang setiap halaman dibuka; devicesBusy direset saat pindah halaman.
	if !d.devicesBusy {
		d.devicesBusy = true
		d.loadDevices()
	}
	ui.ScrollView().Style(s.Grow(1), s.Padding(24, 28, 40), s.Gap(12), s.Align(s.Stretch)).Children(func() {
		ui.Dynamic(func() {
			d.state.Get() // ikut bahasa
			kit.PageHead(d.translate("Perangkat"), d.translate("Perangkat yang bisa memakai akunmu, maksimal 2."))
			list := d.devices.Get()
			if list == nil {
				ui.Text(d.translate("Memuat...")).Style(kit.Muted())
				return
			}
			ui.Text(fmt.Sprintf(d.translate("%d dari 2 perangkat"), len(list.Devices))).Style(kit.Muted())
			for _, item := range list.Devices {
				d.deviceRow(item, item.ID == list.This)
			}
		})
	})
}

func (d *dashboard) deviceRow(item deviceItem, current bool) {
	phone := item.Platform == "android" || (item.Platform == "" && item.Name == "HP Android")
	icon, here, tint, back := "monitor", "PC ini", icons.Color(icons.Muted), s.Of(kit.Card)
	if phone {
		icon, here = "phone", "HP ini"
	}
	if current {
		tint = icons.Accent
		back = s.Of(kit.Card, kit.Paint(func(p kit.Palette) s.Attr { return s.Of(s.Background(p.AccentBG), s.BorderColor(p.Accent)) }))
	}
	ui.Row().Style(back, s.Padding(14), s.Shrink(0), s.Gap(12), s.Align(s.Center)).Children(func() {
		editing := d.editing.Get() == item.ID
		d.icons.Sized(icon, 24, tint)
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(4)).Children(func() {
			if editing {
				ui.TextInput(d.deviceName).OnSubmit(func() { d.saveDevice(item.ID) })
			} else {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Text(item.Name).Style(s.FontWeight(s.Bold))
					if current {
						ui.Text(d.translate(here)).Style(s.FontSize(11), s.Padding(2, 8), s.Radius(6),
							kit.Paint(func(p kit.Palette) s.Attr { return s.TextColor(p.Accent) }))
					}
				})
			}
			if t, err := time.Parse(time.RFC3339, item.LastSeen); err == nil {
				ui.Text(d.translate("Terakhir aktif")+": "+t.Local().Format("02/01/2006 15.04")).Style(s.FontSize(12), kit.Muted())
			}
		})
		if editing {
			d.deviceButton("check", "Simpan", func() { d.saveDevice(item.ID) })
			return
		}
		d.editButton(func() {
			d.deviceName.Set(item.Name)
			d.editing.Set(item.ID)
		})
		if !current {
			d.deviceButton("trash", "Hapus", func() { d.editDevice(item.ID, "", true) })
		}
	})
}

func (d *dashboard) deviceButton(icon, label string, action func()) {
	button := ui.Button("").Label(d.translate(label)).OnClick(action)
	button.Style(kit.Ghost, s.Padding(9), s.Shrink(0))
	button.Children(func() { d.icons.Sized(icon, 18) })
}

// editButton menampilkan teks "Edit" diikuti ikon pensil, tanpa kotak.
func (d *dashboard) editButton(action func()) {
	button := ui.Button("").Label(d.translate("Ganti nama")).OnClick(action)
	button.Style(kit.Ghost, s.Padding(9), s.Gap(6), s.Align(s.Center), s.Shrink(0))
	button.Children(func() {
		ui.Text(locales.Edit())
		d.icons.Sized("edit", 16)
	})
}

func (d *dashboard) saveDevice(id string) {
	if name := strings.TrimSpace(d.deviceName.Peek()); name != "" {
		d.editDevice(id, name, false)
	}
}
