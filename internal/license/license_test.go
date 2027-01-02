package license

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

func TestSession(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	der, _ := x509.MarshalPKIXPublicKey(pub)
	forged, rejected := false, false
	device, full := "", false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/auth/v1/token" {
			if rejected {
				w.WriteHeader(400)
				return
			}
			w.Write([]byte(`{"refresh_token":"r2","access_token":"a","user":{"email":"a@b.c"}}`))
			return
		}
		var body struct{ DeviceID string }
		json.NewDecoder(r.Body).Decode(&body)
		if device != "" {
			body.DeviceID = device
		}
		now := time.Now().UnixMilli()
		data, _ := json.Marshal(claims{Email: "a@b.c", Plan: "monthly", ExpiresAt: now + 100000, IssuedAt: now, Device: body.DeviceID, DeviceFull: full})
		sig := ed25519.Sign(priv, data)
		if forged {
			sig[0] ^= 1
		}
		json.NewEncoder(w).Encode(signed{base64.StdEncoding.EncodeToString(data), base64.StdEncoding.EncodeToString(sig)})
	}))
	defer srv.Close()
	cfg := Config{File: filepath.Join(t.TempDir(), "session"), URL: srv.URL,
		PublicKey: pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})}

	forged = true
	s := NewStore(cfg)
	if err := s.SetSession("r1"); err != nil || s.View().Active {
		t.Fatal("tanda tangan palsu harus ditolak", err)
	}
	forged = false
	if err := s.Refresh(); err != nil || !s.View().Active {
		t.Fatal("harus aktif", err)
	}
	if v := NewStore(cfg).View(); !v.Active || !v.SignedIn {
		t.Fatal("status harus terbaca dari cache", v)
	}
	full = true
	if err := s.Refresh(); err != nil || !s.View().DeviceFull {
		t.Fatal("status penuh harus terbaca", err)
	}
	full, device = false, "perangkat-lain"
	if err := s.Refresh(); err != nil || !s.View().DeviceFull {
		t.Fatal("lisensi perangkat lain harus diabaikan", err)
	}
	device = ""
	rejected = true
	if s.Refresh() == nil || s.View().SignedIn || s.View().Active {
		t.Fatal("sesi ditolak harus keluar")
	}
}
