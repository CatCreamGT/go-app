package main

import (
	"context"
	"errors"
	"log"
	"runtime"
	"sync"
	"time"

	"rolive/internal/server"

	"github.com/egoist/mygo"
)

// updater memeriksa rilis baru, mengunduhnya, lalu memasangnya saat diminta.
type updater struct {
	mu    sync.Mutex
	state server.UpdateState
	apk   string // link APK rilis terbaru (Android)
}

func (u *updater) State() server.UpdateState {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.state
}

func (u *updater) set(s server.UpdateState) {
	u.mu.Lock()
	u.state = s
	u.mu.Unlock()
}

// Check mengembalikan status saat ini. Pemeriksaan dan unduhan jalan di belakang.
func (u *updater) Check() server.UpdateState {
	u.mu.Lock()
	defer u.mu.Unlock()
	switch u.state.Status {
	case "checking", "downloading", "ready":
		return u.state
	}
	if runtime.GOOS == "android" {
		u.state = server.UpdateState{Status: "checking"}
		go u.checkAPK()
	} else if !mygo.Updater.Enabled() {
		u.state = server.UpdateState{Status: "unsupported"}
	} else {
		u.state = server.UpdateState{Status: "checking"}
		go u.download()
	}
	return u.state
}

func (u *updater) download() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	up, err := mygo.Updater.Check(ctx)
	if err == nil && up == nil {
		u.set(server.UpdateState{Status: "latest"})
		return
	}
	if err == nil {
		s := server.UpdateState{Status: "downloading", Version: up.Version, Notes: up.Notes}
		u.set(s)
		err = up.Install(ctx, func(done, total int64) {
			if total > 0 {
				s.Percent = int(done * 100 / total)
				u.set(s)
			}
		})
		if err == nil {
			s.Status, s.Percent = "ready", 100
			u.set(s)
			return
		}
	}
	log.Println("update:", err)
	u.set(server.UpdateState{Status: "error", Error: err.Error()})
}

// Install menjalankan ulang app supaya versi yang sudah diunduh dipakai.
func (u *updater) Install() error {
	if u.State().Status != "ready" {
		return errors.New("belum ada update yang siap")
	}
	if runtime.GOOS == "android" {
		u.mu.Lock()
		url := u.apk
		u.mu.Unlock()
		return mygo.Shell.OpenExternal(url)
	}
	// Ditunda sebentar agar balasan ke lobby sempat terkirim.
	time.AfterFunc(300*time.Millisecond, func() { mygo.App.Relaunch() })
	return nil
}
