package mailer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/config"
)

// resetTheme stellt Farben und Variante nach dem Test wieder her.
func resetTheme(t *testing.T) {
	t.Helper()
	t.Cleanup(func() {
		mailColors = defaultMailColors()
		mailVariant = ""
	})
}

func writeTheme(t *testing.T, css string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "theme.css"), []byte(css), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestTextToHTML_KlassischOhneTheme(t *testing.T) {
	resetTheme(t)
	m := New(config.SMTPConfig{}, "https://verein.example", "SV Musterstadt", true)
	out := m.textToHTML("Passwort", "Hallo\n\nhttps://verein.example/reset-password?t=x")
	if !strings.Contains(out, "border-top:4px solid #2DD4BF") || !strings.Contains(out, "border-radius:6px;text-decoration:none") {
		t.Errorf("klassische Mail ohne Default-Farben/Form:\n%s", out)
	}
	if strings.Contains(out, "Barlow") {
		t.Error("klassische Mail darf keine Matchday-Schrift tragen")
	}
}

func TestUseInstanceTheme_UebernimmtMarkenfarben(t *testing.T) {
	resetTheme(t)
	UseInstanceTheme(writeTheme(t, ":root {\n  --color-brand-ink: #1e3a8a;\n  --color-brand-accent: #fbbf24;\n  --color-brand-unbekannt: #123456;\n  --color-brand-white: red;\n}"))
	if mailColors["ink"] != "#1e3a8a" || mailColors["accent"] != "#fbbf24" {
		t.Errorf("Farben nicht übernommen: %v", mailColors)
	}
	if mailColors["white"] != "#FFFFFF" {
		t.Errorf("ungültiger Wert darf den Default nicht ersetzen: %q", mailColors["white"])
	}
	if _, ok := mailColors["unbekannt"]; ok {
		t.Error("unbekanntes Token darf nicht aufgenommen werden")
	}
	out := New(config.SMTPConfig{}, "", "SV Musterstadt", true).textToHTML("x", "Hallo")
	if !strings.Contains(out, "border-top:4px solid #fbbf24") || strings.Contains(out, "#2DD4BF") {
		t.Errorf("klassische Mail ignoriert theme.css:\n%s", out)
	}
}

func TestUseInstanceTheme_OhneDateiBleibtDefault(t *testing.T) {
	resetTheme(t)
	UseInstanceTheme(t.TempDir())
	UseInstanceTheme("")
	if mailColors["accent"] != "#2DD4BF" {
		t.Errorf("Default verändert: %v", mailColors)
	}
}

func TestTextToHTML_Matchday(t *testing.T) {
	resetTheme(t)
	UseInstanceTheme(writeTheme(t, ":root { --color-brand-ink: #1e3a8a; --color-brand-accent: #fbbf24; }"))
	UseUIVariant("matchday")
	m := New(config.SMTPConfig{}, "https://verein.example/", "SV Musterstadt", true)
	out := m.textToHTML("Neues <Passwort>", "Hallo\n\nhttps://verein.example/reset-password?t=x")

	for _, want := range []string{
		// Seitenkopf in Akzent mit dem Betreff als Titel, Schrift in Ink
		"background:#fbbf24;color:#1e3a8a",
		"Neues &lt;Passwort&gt;",
		// App-Leiste in Ink
		"background:#1e3a8a;padding:12px 20px",
		// Hauptaktion wie .ui-btn-primary: Ink-Fläche, weiße Schrift, geschert
		"background:#1e3a8a;border:2px solid #1e3a8a;color:#FFFFFF",
		"transform:skewX(-8deg)",
		// Barlow von der Instanz, ohne doppelten Schrägstrich
		"url('https://verein.example/fonts/barlow-400.woff2')",
		// Grundfläche = 5 % Ink in Weiß
		"background:" + mixHex("#1e3a8a", "#FFFFFF", 5),
	} {
		if !strings.Contains(out, want) {
			t.Errorf("Matchday-Mail ohne %q", want)
		}
	}
	if strings.Contains(out, "border-radius") {
		t.Error("Matchday-Mail darf keine Rundungen tragen")
	}
}

func TestUseUIVariant_AndereVariantenKlassisch(t *testing.T) {
	resetTheme(t)
	for _, v := range []string{"eckfahne", "matchdy", ""} {
		UseUIVariant(v)
		if mailVariant != "" {
			t.Errorf("UseUIVariant(%q) = %q, erwartet klassisch", v, mailVariant)
		}
	}
}

func TestMixHex(t *testing.T) {
	cases := []struct {
		a, b string
		pct  int
		want string
	}{
		{"#000000", "#FFFFFF", 0, "#FFFFFF"},
		{"#000000", "#FFFFFF", 100, "#000000"},
		{"#0F172A", "#FFFFFF", 5, "#F3F3F4"},
		{"kaputt", "#FFFFFF", 50, "#808080"},
	}
	for _, c := range cases {
		if got := mixHex(c.a, c.b, c.pct); got != c.want {
			t.Errorf("mixHex(%s,%s,%d) = %s, erwartet %s", c.a, c.b, c.pct, got, c.want)
		}
	}
}

func TestUseInstanceTheme_KurzesHex(t *testing.T) {
	resetTheme(t)
	UseInstanceTheme(writeTheme(t, ":root{--color-brand-accent:#fe0;--color-brand-ink: rgb(1,2,3) }"))
	if mailColors["accent"] != "#ffee00" {
		t.Errorf("#fe0 nicht ausgeschrieben: %q", mailColors["accent"])
	}
	if mailColors["ink"] != "#0F172A" {
		t.Errorf("rgb() darf den Default nicht ersetzen: %q", mailColors["ink"])
	}
}

// Jede Beispiel-Instanz muss in der Mail genau die Farben bekommen, die ihr
// theme.css der App gibt.
func TestUseInstanceTheme_BeispielInstanzen(t *testing.T) {
	dirs, _ := filepath.Glob("../../examples/instanzen/*/assets")
	if len(dirs) == 0 {
		t.Fatal("keine Beispiel-Instanzen gefunden")
	}
	for _, dir := range dirs {
		resetTheme(t)
		mailColors = defaultMailColors()
		data, err := os.ReadFile(filepath.Join(dir, "theme.css"))
		if err != nil {
			continue
		}
		UseInstanceTheme(dir)
		for _, m := range themeVarRe.FindAllStringSubmatch(string(data), -1) {
			if got, used := mailColors[m[1]]; used && !strings.EqualFold(got, strings.TrimSpace(m[2])) {
				t.Errorf("%s: --color-brand-%s = %s, Mail nutzt %s", dir, m[1], m[2], got)
			}
		}
	}
}
