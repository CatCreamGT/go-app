// Location: internal/native/app_dashboard.go
package native

import (
	"encoding/json"
	"rolive/internal/native/api"
	"rolive/internal/native/icons"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
)

type dashboard struct {
	ctx           *ui.Context
	client        *Client
	external      func(path string)
	current       *ui.Signal[string]
	state         *ui.Signal[State]
	tiktok        *ui.Signal[TikTok]
	feed          *ui.Signal[[]row]
	likes         *ui.Signal[int]
	name          *ui.Signal[string]
	notes         *ui.Signal[[]Note]
	bellOpen      *ui.Signal[bool]
	devices       *ui.Signal[*deviceList]
	deviceName    *ui.Signal[string]
	editing       *ui.Signal[string]
	devicesBusy   bool
	form          settingsForm
	game          *ui.Signal[*gameForm]
	news          *ui.Signal[[]News]
	newsFailed    *ui.Signal[bool]
	auth          []byte
	tools         *toolsForm
	loaded        chan struct{}
	loadedOnce    sync.Once
	offline       bool
	reader        reader
	playback      sync.Mutex
	actions       *actionsPage
	readerForm    *readerForm
	history       *ui.Signal[[]spoken]
	historyFilter *ui.Signal[string]
	mp3           *mp3Form
	connectOpen   *ui.Signal[bool]
	installing    bool
	splash        *ui.Signal[bool]
	login         loginForm
	plan          planForm
	seq           int

	thumbs    *ui.Signal[map[string]*ui.Bitmap]
	favorites *ui.Signal[[]string]
	recent    *ui.Signal[[]string] // game terakhir dimainkan
	offset    *ui.Signal[int]

	update      *ui.Signal[Update]
	langOpen    *ui.Signal[bool]
	accountOpen *ui.Signal[bool]

	icons     icons.Set
	logo      *ui.Bitmap
	collapsed *ui.Signal[bool]
	drawer    *ui.Signal[bool] // menu samping di Android
	newsOpen  *ui.Signal[bool]
	gamesOpen *ui.Signal[bool]
}

type Assets struct{ Sprite, Logo, Auth, Plans, QRIS []byte }

type Hooks struct{ Close func() bool }

func Dashboard(base string, assets Assets, external func(path string), hooks *Hooks) func() {
	set := icons.Load(assets.Sprite)
	logo, err := ui.DecodeBitmap(assets.Logo)
	if err != nil {
		logo = nil
	}
	d := &dashboard{
		client:        api.NewClient(base),
		external:      external,
		login:         newLoginForm(),
		plan:          newPlanForm(assets.Plans, assets.QRIS),
		current:       ui.NewSignal("Dashboard"),
		state:         ui.NewSignalFunc(State{}, nil),
		tiktok:        ui.NewSignal(TikTok{}),
		feed:          ui.NewSignalFunc([]row(nil), nil),
		likes:         ui.NewSignal(0),
		name:          ui.NewSignal(""),
		notes:         ui.NewSignalFunc([]Note(nil), nil),
		bellOpen:      ui.NewSignal(false),
		devices:       ui.NewSignal[*deviceList](nil),
		deviceName:    ui.NewSignal(""),
		editing:       ui.NewSignal(""),
		splash:        ui.NewSignal(true),
		form:          newSettingsForm(),
		game:          ui.NewSignal[*gameForm](nil),
		news:          ui.NewSignalFunc([]News(nil), nil),
		newsFailed:    ui.NewSignal(false),
		auth:          assets.Auth,
		tools:         newToolsForm(),
		loaded:        make(chan struct{}),
		readerForm:    newReaderForm(),
		actions:       newActionsPage(),
		history:       ui.NewSignalFunc([]spoken(nil), nil),
		historyFilter: ui.NewSignal(""),
		mp3:           newMP3Form(),
		connectOpen:   ui.NewSignal(false),

		thumbs:    ui.NewSignalFunc(map[string]*ui.Bitmap{}, nil),
		favorites: ui.NewSignalFunc([]string(nil), nil),
		offset:    ui.NewSignal(0),

		update:      ui.NewSignal(Update{}),
		langOpen:    ui.NewSignal(false),
		accountOpen: ui.NewSignal(false),

		icons:     set,
		logo:      logo,
		collapsed: ui.NewSignal(false),
		drawer:    ui.NewSignal(false),
		recent:    ui.NewSignalFunc([]string(nil), nil),
		newsOpen:  ui.NewSignal(false),
		gamesOpen: ui.NewSignal(true),
	}
	started := false
	return func() {
		d.ctx = ui.Current()
		if !started {
			started = true
			go d.listen()
			d.ctx.Post(func() { d.setDark(loadDark()) })
			chime(opening)
			go func() {
				time.Sleep(1600 * time.Millisecond)
				select {
				case <-d.loaded:
				case <-time.After(10 * time.Second):
				}
				d.ctx.Post(func() { d.splash.Set(false) })
			}()
			hooks.Close = func() bool {
				if d.installing {
					return false
				}
				d.splash.Set(true)
				chime(closing)
				return true
			}
		}
		toasts()
		d.plansDialog()
		d.loginDialog()
		d.qrDialog()
		ui.Dynamic(func() {
			if d.splash.Get() {
				d.splashView()
				return
			}
			d.shell()
		})
		d.giftDialog() // di atas dialog lain
	}
}

func (d *dashboard) pages() {
	ui.Dynamic(func() {
		if d.current.Peek() != "Perangkat" {
			d.devicesBusy = false
		}
		switch d.current.Get() {
		case "Hadiah":
			d.giftsPage()
			return
		case "Suara & Tes":
			d.toolsPage()
			return
		case "Arcade", "Favorit":
			d.arcadePage()
			return
		case "Game":
			d.gameNews()
			return
		case "Minecraft", "Roblox", "Steam":
			// Halaman "segera hadir" diganti daftar game begitu kategorinya terisi.
			if page := d.current.Get(); len(gamesIn(d.state.Get().Games, page)) == 0 {
				d.soon(page)
			} else {
				d.arcadePage()
			}
			return
		case "Aksi & Event":
			d.actionsView()
			return
		case "Perangkat":
			d.devicesPage()
			return
		case "App", "Undangan", "Alert":
			d.soon(d.current.Get())
			return
		case "Paketku":
			d.myPlan()
			return
		case "Preferensi":
			d.settings()
			return
		}
		d.homePage()
	})
}

func (d *dashboard) listen() {
	d.load()
	d.client.Listen(func(m Message) {
		switch m.T {
		case "license":
			d.load()
		case "status":
			d.ctx.Post(func() {
				d.announce(m.Status.Tiktok)
				d.tiktok.Set(m.Status.Tiktok)
			})
		case "update":
			d.ctx.Post(func() {
				next := d.update.Peek()
				if json.Unmarshal(m.Update, &next) == nil {
					d.update.Set(next)
					d.notifyUpdate(next)
				}
			})
		case "event":
			d.ctx.Post(func() { d.push(m.Ev) })
		}
	})
}
