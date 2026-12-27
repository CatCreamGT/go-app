// Location: internal/native/app_async.go
package native

// async menjalankan task di luar UI, lalu done di thread UI dengan hasilnya.
func (d *dashboard) async(task func() error, done func(error)) {
	go func() {
		err := task()
		d.ctx.Post(func() { done(err) })
	}()
}

// request sama seperti async, tetapi error langsung ditampilkan.
// ok hanya dipanggil bila task berhasil, dan boleh nil.
func (d *dashboard) request(task func() error, ok func()) {
	d.async(task, func(err error) {
		if err != nil {
			d.fail(err.Error())
			return
		}
		if ok != nil {
			ok()
		}
	})
}

// putSettings menyimpan pengaturan lalu memuat ulang state.
func (d *dashboard) putSettings(patch map[string]any, ok func()) {
	d.request(func() error {
		err := d.client.Put("/api/settings", patch)
		if err == nil {
			d.load()
		}
		return err
	}, ok)
}
