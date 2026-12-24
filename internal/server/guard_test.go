package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGuard(t *testing.T) {
	ok := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
	h := Guard("127.0.0.1:17999", ok)
	call := func(method, url, origin, ctype string, c *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, url, strings.NewReader("{}"))
		r.Header.Set("Origin", origin)
		r.Header.Set("Content-Type", ctype)
		if c != nil {
			r.AddCookie(c)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	const base = "http://127.0.0.1:17999"
	cookies := call("GET", base+"/", "", "", nil).Result().Cookies()
	if len(cookies) != 1 {
		t.Fatal("cookie tidak dikirim")
	}
	c := cookies[0]
	for _, x := range []struct {
		method, url, origin, ctype string
		cookie                     *http.Cookie
		want                       int
	}{
		{"PUT", base + "/api/settings", base, "application/json", c, 200},
		{"PUT", base + "/api/settings", base, "application/json", nil, 403},
		{"PUT", base + "/api/settings", "http://jahat.com", "application/json", c, 403},
		{"PUT", base + "/api/settings", base, "text/plain", c, 415},
		{"POST", base + "/api/tts", base, "application/json", nil, 200},
		{"POST", base + "/api/tts", "", "application/json", nil, 403},
		{"POST", base + "/api/tts", "http://jahat.com", "application/json", nil, 403},
		{"GET", "http://jahat.com:17999/api/state", "", "", nil, 403},
	} {
		if got := call(x.method, x.url, x.origin, x.ctype, x.cookie).Code; got != x.want {
			t.Errorf("%s %s origin=%s: %d, mau %d", x.method, x.url, x.origin, got, x.want)
		}
	}
}
