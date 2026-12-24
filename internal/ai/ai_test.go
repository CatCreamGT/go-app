package ai

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestComplete(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls++; calls == 1 {
			w.Header().Set("Retry-After", "0.01")
			w.WriteHeader(429)
			return
		}
		w.Write([]byte(`{"choices":[{"message":{"content":" halo "}}]}`))
	}))
	defer srv.Close()
	cfg := Config{Provider: "custom", Model: "m", Endpoint: srv.URL}
	c := New(func() Config { return cfg })
	if text, err := c.Complete("s", "u"); err != nil || text != "halo" {
		t.Fatal(text, err)
	}
	for _, bad := range []string{"http://example.com", "https://192.168.1.1", "file:///x"} {
		cfg.Endpoint = bad
		if _, err := c.Complete("s", "u"); err == nil {
			t.Error("harus ditolak:", bad)
		}
	}
	cfg.Provider = "lokal"
	if text, err := c.Complete("s", "u"); err != nil || text != "" {
		t.Fatal(text, err)
	}
}
