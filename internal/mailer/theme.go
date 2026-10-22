package mailer

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
)

// mailColors sind die Markenfarben der HTML-Mail, Schlüssel wie die
// Frontend-Tokens ohne Präfix (--color-brand-ink → "ink"). Defaults wie @theme
// in web/src/index.css; theme.css einer Instanz überschreibt sie.
var mailColors = defaultMailColors()

// mailVariant ist die Oberflächen-Variante der HTML-Mail ("" = klassisch).
var mailVariant string

func defaultMailColors() map[string]string {
	return map[string]string{
		"ink":           "#0F172A",
		"white":         "#FFFFFF",
		"accent":        "#2DD4BF",
		"surface-card":  "#F9FAFB",
		"text":          "#111827",
		"text-muted":    "#6B7280",
		"border-subtle": "#E5E7EB",
	}
}

var themeVarRe = regexp.MustCompile(`--color-brand-([a-z-]+)\s*:\s*(#[0-9a-fA-F]{6})\b`)

// UseInstanceTheme übernimmt die Markenfarben aus theme.css im
// Instanz-Verzeichnis (INSTANCE_ASSETS_DIR), damit Mails dieselben Farben
// tragen wie die App. Nur sechsstellige Hex-Werte; alles andere bleibt beim
// Default. Einmal beim Programmstart aufrufen.
func UseInstanceTheme(assetsDir string) {
	if assetsDir == "" {
		return
	}
	data, err := os.ReadFile(filepath.Join(assetsDir, "theme.css"))
	if err != nil {
		return
	}
	for _, m := range themeVarRe.FindAllStringSubmatch(string(data), -1) {
		if _, known := mailColors[m[1]]; known {
			mailColors[m[1]] = m[2]
		}
	}
}

// UseUIVariant schaltet die Mail-Gestaltung auf die Oberflächen-Variante der
// Instanz (UI_VARIANT). Nur "matchday" hat eine eigene Mail; jede andere
// Variante (auch "eckfahne") verschickt die klassische. Einmal beim
// Programmstart aufrufen.
func UseUIVariant(variant string) {
	if variant == "matchday" {
		mailVariant = variant
		return
	}
	mailVariant = ""
}

// mixHex mischt pct Prozent von a in b, wie color-mix(in srgb, a pct%, b).
// Mail-Clients kennen color-mix nicht, deshalb wird der Wert vorab berechnet.
func mixHex(a, b string, pct int) string {
	ar, ag, ab := hexRGB(a)
	br, bg, bb := hexRGB(b)
	mix := func(x, y int) int { return (x*pct + y*(100-pct) + 50) / 100 }
	return fmt.Sprintf("#%02X%02X%02X", mix(ar, br), mix(ag, bg), mix(ab, bb))
}

func hexRGB(h string) (int, int, int) {
	if len(h) != 7 {
		return 0, 0, 0
	}
	v, err := strconv.ParseUint(h[1:], 16, 32)
	if err != nil {
		return 0, 0, 0
	}
	return int(v >> 16 & 0xFF), int(v >> 8 & 0xFF), int(v & 0xFF)
}
