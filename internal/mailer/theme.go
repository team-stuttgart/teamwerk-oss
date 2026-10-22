package mailer

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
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

var (
	themeVarRe = regexp.MustCompile(`--color-brand-([a-z-]+)\s*:\s*([^;}]+)`)
	hex6Re     = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	hex3Re     = regexp.MustCompile(`^#[0-9a-fA-F]{3}$`)
)

// UseInstanceTheme übernimmt die Markenfarben aus theme.css im
// Instanz-Verzeichnis (INSTANCE_ASSETS_DIR) — derselben Datei, die die App
// nach ihrem Stylesheet einbindet —, damit Mails dieselben Farben tragen.
// Mail-Clients brauchen Hex: andere Notationen (rgb(), oklch(), var())
// bleiben beim Default und werden gewarnt, sonst wiche die Mail still von
// der App ab. Einmal beim Programmstart aufrufen.
func UseInstanceTheme(assetsDir string) {
	if assetsDir == "" {
		return
	}
	data, err := os.ReadFile(filepath.Join(assetsDir, "theme.css"))
	if err != nil {
		return
	}
	for _, m := range themeVarRe.FindAllStringSubmatch(string(data), -1) {
		key, val := m[1], strings.TrimSpace(m[2])
		if _, used := mailColors[key]; !used {
			continue
		}
		switch {
		case hex6Re.MatchString(val):
			mailColors[key] = val
		case hex3Re.MatchString(val):
			mailColors[key] = "#" + strings.Repeat(val[1:2], 2) + strings.Repeat(val[2:3], 2) + strings.Repeat(val[3:4], 2)
		default:
			slog.Warn("theme.css: Farbe für Mails nicht übernommen, nur #rgb/#rrggbb", "token", "--color-brand-"+key, "value", val)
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
