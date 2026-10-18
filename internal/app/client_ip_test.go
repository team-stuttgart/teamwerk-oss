package app

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5/middleware"
)

// X-Real-IP zählt nur vom vertrauenswürdigen Proxy; direkt erreichbare Clients
// können ihre IP für das Rate-Limit sonst frei wählen.
func TestClientIPFromTrustedProxy(t *testing.T) {
	var got string
	h := clientIPFromTrustedProxy(ParseTrustedProxies(""))(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = middleware.GetClientIP(r.Context())
	}))
	cases := []struct{ remote, header, want string }{
		{"127.0.0.1:51000", "198.51.100.7", "198.51.100.7"},
		{"[::1]:51000", "198.51.100.8", "198.51.100.8"},
		{"203.0.113.5:4444", "198.51.100.9", "203.0.113.5"},
	}
	for _, c := range cases {
		req := httptest.NewRequest(http.MethodPost, "/api/auth/login", nil)
		req.RemoteAddr = c.remote
		req.Header.Set("X-Real-IP", c.header)
		h.ServeHTTP(httptest.NewRecorder(), req)
		if got != c.want {
			t.Errorf("peer %s, X-Real-IP %s: Client-IP %q, want %q", c.remote, c.header, got, c.want)
		}
	}
}

func TestParseTrustedProxies(t *testing.T) {
	p := ParseTrustedProxies("10.0.0.0/8, 192.0.2.1, kaputt")
	if len(p) != 2 || !peerTrusted("10.1.2.3:1", p) || !peerTrusted("192.0.2.1:1", p) || peerTrusted("127.0.0.1:1", p) {
		t.Errorf("unerwartete Proxy-Liste: %v", p)
	}
}
