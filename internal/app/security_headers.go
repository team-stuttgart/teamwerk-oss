package app

import (
	"net/http"
	"strings"
)

// contentSecurityPolicy ist auf den realen Build abgestimmt. analyticsOrigin
// (Matomo, aus ANALYTICS_URL) steht nur drin, wenn er konfiguriert ist:
//   - script-src 'self' + analytics + www.gstatic.com: Vite-Build same-origin,
//     matomo.js extern, Google-Cast-Sender-SDK (cast_sender.js lädt
//     cast_framework.js nach; beides erst nach Klick auf den Cast-Button, siehe
//     web/src/lib/cast.ts). Ohne gstatic scheitert das SDK still und der
//     Cast-Button verschwindet.
//   - style-src 'unsafe-inline': Tailwind-CSS ist same-origin; React nutzt
//     inline style-Attribute.
//   - font-src 'self': Hanken Grotesk und Barlow liegen unter /fonts/.
//   - img-src data:/blob: + analytics: Avatare same-origin, Crop-Vorschau via
//     blob:, Matomo-Tracking-Pixel-Fallback.
//   - media-src blob:: hls.js erzeugt MediaSource-blob:-URLs für <video>;
//     ohne explizites media-src fällt der Browser auf default-src 'self' zurück
//     und blockt den Player.
//   - connect-src 'self' + analytics: SSE (/api/events) und API-Calls same-origin,
//     Matomo-Tracker-Beacons (matomo.php) extern.
//   - script-src 'wasm-unsafe-eval': die Chat-Verschlüsselung (libsignal) läuft als
//     WebAssembly. Erlaubt nur das, kein eval() für JavaScript.
//   - frame-ancestors 'none' + object-src 'none' + base-uri 'self': Clickjacking-
//     und Injection-Härtung.
//   - form-action 'self': eine eingeschleuste <form> kann Eingaben (z. B. ein
//     nachgebautes Login) nicht an einen fremden Host schicken.
//
// www.gstatic.com ist nur mit den Pfaden des Cast-SDK freigegeben: der Host
// liefert zahlreiche Google-Skripte, eine Host-Freigabe wäre ein bekannter
// Weg um die CSP herum.
func contentSecurityPolicy(analyticsOrigin string) string {
	extra := ""
	if analyticsOrigin != "" {
		extra = " " + analyticsOrigin
	}
	return "default-src 'self'; " +
		"script-src 'self' 'wasm-unsafe-eval'" + extra + " " + castScriptSources + "; " +
		"style-src 'self' 'unsafe-inline'; " +
		"font-src 'self'; " +
		"img-src 'self' data: blob:" + extra + "; " +
		"media-src 'self' blob:; " +
		"connect-src 'self'" + extra + "; " +
		"frame-ancestors 'none'; " +
		"object-src 'none'; " +
		"base-uri 'self'; " +
		"form-action 'self'"
}

// castScriptSources: cast_sender.js (web/src/lib/cast.ts) und die von ihm
// nachgeladenen cast_framework.js und eureka/clank/… (domains/video.md).
const castScriptSources = "https://www.gstatic.com/cv/js/sender/ https://www.gstatic.com/cast/sdk/ https://www.gstatic.com/eureka/clank/"

// securityHeaders setzt Browser-Härtungsheader auf allen Antworten. Die Header
// werden in der Go-Kette gesetzt, damit sie unabhängig vom Reverse-Proxy wirken.
// HSTS wird nur bei aktivem TLS gesendet (hstsEnabled), um Aussperrung vor der
// Zertifikatsaufschaltung zu vermeiden.
//
// ownScriptsOnly (CHAT_E2EE=on) streicht jedes Fremdskript aus der CSP: es liefe
// mit vollem Zugriff auf die Seite und könnte entschlüsselte Chats mitlesen.
// Chromecast steht dann nicht zur Verfügung.
func securityHeaders(hstsEnabled bool, analyticsOrigin string, ownScriptsOnly bool) func(http.Handler) http.Handler {
	csp := contentSecurityPolicy(analyticsOrigin)
	if ownScriptsOnly {
		csp = strings.Replace(contentSecurityPolicy(""), " "+castScriptSources, "", 1)
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			h.Set("X-Frame-Options", "DENY")
			h.Set("X-Content-Type-Options", "nosniff")
			h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
			h.Set("Content-Security-Policy", csp)
			if hstsEnabled {
				h.Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains")
			}
			next.ServeHTTP(w, r)
		})
	}
}
