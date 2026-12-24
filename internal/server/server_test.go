package server

import (
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"rolive/internal/games"
	"rolive/internal/license"
	"rolive/internal/settings"
)

func TestAPI(t *testing.T) {
	web := fstest.MapFS{"games/warung-madura/manifest.json": {Data: []byte(`{"id":"warung-madura"}`)}}
	h := New(Config{Web: web, Games: games.NewStore(web), Settings: settings.NewStore(filepath.Join(t.TempDir(), "settings.json")),
		License: license.NewStore(license.Config{File: filepath.Join(t.TempDir(), "session")})})
	call := func(method, url, body string) (int, string) {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, url, strings.NewReader(body)))
		return w.Code, w.Body.String()
	}
	check := func(method, url, body string, code int, want string) {
		t.Helper()
		got, text := call(method, url, body)
		if got != code || !strings.Contains(text, want) {
			t.Errorf("%s %s: %d %s", method, url, got, text)
		}
	}
	check("GET", "/api/state", "", 200, `"locked":true`)
	check("POST", "/api/license/session", "{}", 400, "Sesi tidak valid")
	check("POST", "/api/license/redeem", `{"code":"x"}`, 400, "Format kode")
	check("POST", "/api/license/logout", "{}", 200, `"signedIn":false`)
	check("PUT", "/api/settings", `{"voice":{"lang":"en"},"ai":{"apiKey":"x"}}`, 200, `"lang":"en"`)
	check("PUT", "/api/settings", "bukan json", 400, "JSON")
	check("POST", "/api/simulate", `{"type":"chat","sender":"budi","message":"halo"}`, 200, `"ok":true`)
	check("POST", "/api/simulate", "{}", 200, `"ok":false`)
}
