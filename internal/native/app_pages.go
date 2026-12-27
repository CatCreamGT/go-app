package native

import "time"

func (d *dashboard) openPage(page string) {
	if page == "Berlangganan" {
		d.subscribe()
		return
	}
	d.game.Set(nil)
	d.current.Set(page)
}

func (d *dashboard) home() {
	d.current.Set("Dashboard")
	go d.load()
}

func (d *dashboard) subscribe() { d.plan.open.Set(true) }

func (d *dashboard) expiring() bool {
	l := d.state.Peek().License
	return l.Active && time.Until(time.UnixMilli(l.ExpiresAt)) <= 7*24*time.Hour
}
