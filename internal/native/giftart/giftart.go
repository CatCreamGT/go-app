// Package giftart menampilkan gambar gift, atau ikon biasa kalau belum ada.
package giftart

import (
	"sync"

	"rolive/internal/gifts"
	"rolive/internal/native/icons"
	"rolive/internal/native/kit"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/netimage"
)

var cache sync.Map

func bitmap(name string) *ui.Bitmap {
	if v, ok := cache.Load(name); ok {
		return v.(*ui.Bitmap)
	}
	raw, ok := gifts.Load(name)
	if !ok {
		return nil
	}
	b, err := ui.DecodeBitmap(raw)
	if err != nil {
		return nil
	}
	cache.Store(name, b)
	return b
}

func Show(name string, size float32) {
	if b := bitmap(name); b != nil {
		ui.Image(b).Fit(ui.Contain).Style(s.Width(size), s.Height(size), s.Shrink(0))
		return
	}
	ui.Column().Style(s.Width(size), s.Height(size), s.Radius(size/2), s.Shrink(0), s.Align(s.Center), s.Justify(s.Center), kit.GradientFill()).Children(func() {
		icons.Set{}.Sized("gift", size*0.6, icons.White)
	})
}

// Remote menampilkan gambar tersimpan. Kalau belum ada, gambar ditampilkan
// dari url sambil disimpan ke perangkat di belakang.
func Remote(name, url string, size float32) {
	if b := bitmap(name); b != nil {
		ui.Image(b).Fit(ui.Contain).Style(s.Width(size), s.Height(size), s.Shrink(0))
		return
	}
	gifts.Save(name, url)
	netimage.Image(url).Style(s.Width(size), s.Height(size), s.Shrink(0))
}
