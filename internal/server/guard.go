package server

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"strings"
)

const cookieName = "rolive_session"

// Guard melindungi server yang mendengarkan di jaringan lokal.
// addr adalah alamat listen, misalnya "127.0.0.1:17999".
// Jendela Wails tidak membuka port, jadi tidak memakai Guard.
func Guard(addr string, next http.Handler) http.Handler {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		panic(err)
	}
	token := hex.EncodeToString(buf)
	_, port, _ := strings.Cut(addr, ":")
	hosts := map[string]bool{"127.0.0.1:" + port: true, "localhost:" + port: true}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Tolak Host asing (DNS rebinding).
		if !hosts[r.Host] {
			fail(w, http.StatusForbidden, "Host ditolak")
			return
		}
		// Tolak halaman web lain.
		if o := r.Header.Get("Origin"); o != "" && o != "http://"+r.Host {
			fail(w, http.StatusForbidden, "Origin ditolak")
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")

		switch r.Method {
		case http.MethodGet, http.MethodHead:
			if !strings.HasPrefix(r.URL.Path, "/api/") {
				http.SetCookie(w, &http.Cookie{Name: cookieName, Value: token, Path: "/",
					HttpOnly: true, SameSite: http.SameSiteStrictMode})
			}
		default:
			// Game di dalam jendela aplikasi berjalan dalam iframe lintas situs,
			// jadi browser tidak mengirim cookie. Khusus suara, Origin yang sama
			// sudah cukup; situs lain tetap ditolak oleh pemeriksaan di atas.
			if r.Method == http.MethodPost && r.URL.Path == "/api/tts" && r.Header.Get("Origin") != "" {
				if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
					fail(w, http.StatusUnsupportedMediaType, "Harus JSON")
					return
				}
				break
			}
			// Permintaan yang mengubah data butuh cookie sesi.
			c, err := r.Cookie(cookieName)
			if err != nil || subtle.ConstantTimeCompare([]byte(c.Value), []byte(token)) != 1 {
				fail(w, http.StatusForbidden, "Sesi aplikasi tidak valid")
				return
			}
			if r.ContentLength != 0 && !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
				fail(w, http.StatusUnsupportedMediaType, "Harus JSON")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
