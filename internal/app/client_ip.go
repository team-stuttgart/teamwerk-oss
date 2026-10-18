package app

import (
	"net"
	"net/http"
	"net/netip"
	"strings"

	"github.com/go-chi/chi/v5/middleware"
)

// defaultTrustedProxies: nginx läuft auf demselben Host und spricht den
// Server über Loopback an.
var defaultTrustedProxies = []netip.Prefix{
	netip.MustParsePrefix("127.0.0.0/8"),
	netip.MustParsePrefix("::1/128"),
}

// ParseTrustedProxies liest TRUSTED_PROXIES (Komma-getrennte CIDRs oder IPs).
// Leer → Loopback. Ungültige Einträge werden übersprungen.
func ParseTrustedProxies(raw string) []netip.Prefix {
	if strings.TrimSpace(raw) == "" {
		return defaultTrustedProxies
	}
	var out []netip.Prefix
	for _, f := range strings.Split(raw, ",") {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		if p, err := netip.ParsePrefix(f); err == nil {
			out = append(out, p.Masked())
		} else if a, err := netip.ParseAddr(f); err == nil {
			out = append(out, netip.PrefixFrom(a, a.BitLen()))
		}
	}
	return out
}

// clientIPFromTrustedProxy übernimmt X-Real-IP nur, wenn der TCP-Peer ein
// vertrauenswürdiger Proxy ist, sonst gilt die RemoteAddr. Ohne diese Prüfung
// setzte jeder, der den Port direkt erreicht (LISTEN_HOST leer, keine
// Firewall) oder hinter einem Proxy steht, der den Header nicht überschreibt,
// je Request eine neue IP und umging das Auth-Rate-Limit.
func clientIPFromTrustedProxy(trusted []netip.Prefix) func(http.Handler) http.Handler {
	fromHeader := middleware.ClientIPFromHeader("X-Real-IP")
	return func(next http.Handler) http.Handler {
		viaHeader := fromHeader(next)
		direct := middleware.ClientIPFromRemoteAddr(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if peerTrusted(r.RemoteAddr, trusted) {
				viaHeader.ServeHTTP(w, r)
				return
			}
			direct.ServeHTTP(w, r)
		})
	}
}

func peerTrusted(remoteAddr string, trusted []netip.Prefix) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	a, err := netip.ParseAddr(host)
	if err != nil {
		return false
	}
	a = a.Unmap()
	for _, p := range trusted {
		if p.Contains(a) {
			return true
		}
	}
	return false
}
