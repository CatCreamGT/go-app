// Location: update_apk.go
//
// Updater Android: MyGO tidak bisa memperbarui app mobile, jadi rilis GitHub
// dicek sendiri dan APK-nya dibuka di browser untuk dipasang user.

package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"rolive/internal/server"

	"github.com/egoist/mygo"
)

const latestRelease = "https://api.github.com/repos/CatCreamGT/Rolive-Update/releases/latest"

type release struct {
	Tag    string `json:"tag_name"`
	Body   string `json:"body"`
	Assets []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

func (u *updater) checkAPK() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	r, err := fetchRelease(ctx)
	if err != nil {
		log.Println("update:", err)
		u.set(server.UpdateState{Status: "error", Error: err.Error()})
		return
	}
	version := strings.TrimPrefix(r.Tag, "v")
	for _, a := range r.Assets {
		if strings.HasSuffix(a.Name, ".apk") && newer(version, mygo.App.Version()) {
			u.mu.Lock()
			u.apk = a.URL
			u.state = server.UpdateState{Status: "ready", Version: version, Notes: r.Body}
			u.mu.Unlock()
			return
		}
	}
	u.set(server.UpdateState{Status: "latest"})
}

func fetchRelease(ctx context.Context) (r release, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, latestRelease, nil)
	if err != nil {
		return r, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return r, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return r, errors.New("GitHub: " + res.Status)
	}
	return r, json.NewDecoder(res.Body).Decode(&r)
}

// newer membandingkan versi "1.2.3" per angka.
func newer(a, b string) bool {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := range max(len(x), len(y)) {
		var m, n int
		if i < len(x) {
			m, _ = strconv.Atoi(x[i])
		}
		if i < len(y) {
			n, _ = strconv.Atoi(y[i])
		}
		if m != n {
			return m > n
		}
	}
	return false
}
