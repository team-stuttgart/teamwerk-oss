// Gate für den öffentlichen Tree (Change opensource-5-deploy-portabilitaet):
// scripts/public-scan.sh meldet Fundstellen der Muster aus dem (privaten)
// Musterkatalog — außer in ausgeschlossenen Pfaden und begründeten Ausnahmen.
// Der Test nutzt einen eigenen, fiktiven Katalog; die echten Muster stehen nur
// in scripts/public-scan-patterns.txt, die nicht ins Basis-Repo geht.
package arch

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const testPatterns = `# fiktiver Katalog
musterverein[ -]nord
kabelhost
203\.0\.113\.
cs:(^|[^[:alnum:]_])vHost7([^[:alnum:]_]|$)
`

func publicScanRepo(t *testing.T, withPatterns bool) (dir string, run func() (int, string)) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git nicht verfügbar")
	}
	dir = t.TempDir()
	git(t, dir, "init", "-q")
	b, err := os.ReadFile(filepath.Join("..", "..", "scripts", "public-scan.sh"))
	if err != nil {
		t.Fatal(err)
	}
	stage(t, dir, "scripts/public-scan.sh", b)
	stage(t, dir, "scripts/public-exclude.txt", []byte("overlay/\nopenspec/changes/archive/\n"))
	stage(t, dir, "scripts/public-scan-allow.txt", []byte("^internal/bwhv/testdata/\tTestdaten\n"))
	patterns := filepath.Join(t.TempDir(), "patterns.txt")
	if withPatterns {
		if err := os.WriteFile(patterns, []byte(testPatterns), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	run = func() (int, string) {
		cmd := exec.Command("bash", filepath.Join(dir, "scripts", "public-scan.sh"), dir)
		cmd.Dir = dir
		cmd.Env = append(cleanGitEnv(), "PUBLIC_SCAN_PATTERNS="+patterns)
		out, _ := cmd.CombinedOutput()
		return cmd.ProcessState.ExitCode(), string(out)
	}
	return dir, run
}

func TestPublicScan_SaubererTreeGeht(t *testing.T) {
	dir, run := publicScanRepo(t, true)
	stage(t, dir, "deploy/README.md", []byte("BASE_URL=https://teamwerk.example.org\n"))
	if code, out := run(); code != 0 {
		t.Fatalf("sauberer Tree abgewiesen (%d): %s", code, out)
	}
}

func TestPublicScan_MeldetTrefferNurMitOrt(t *testing.T) {
	cases := map[string]string{
		"vereinsname": "Willkommen beim Musterverein Nord",
		"host":        "Backup läuft auf dem Kabelhost",
		"server-ip":   "HostName 203.0.113.19",
		"ssh-alias":   "ssh vHost7",
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			dir, run := publicScanRepo(t, true)
			stage(t, dir, "docs/runbook.md", []byte("Kontext\n"+content+"\n"))
			code, out := run()
			if code != 1 || !strings.Contains(out, "docs/runbook.md:2") {
				t.Fatalf("erwartet Treffer docs/runbook.md:2, bekam %d: %s", code, out)
			}
			if strings.Contains(out, content) {
				t.Error("Gate gibt den Treffertext aus statt nur Datei und Zeile")
			}
		})
	}
}

func TestPublicScan_AusgeschlossenePfadeUndAllowlist(t *testing.T) {
	dir, run := publicScanRepo(t, true)
	stage(t, dir, "overlay/verein/instance.env", []byte("REMOTE=kabelhost\n"))
	stage(t, dir, "openspec/changes/archive/x/proposal.md", []byte("Musterverein Nord\n"))
	stage(t, dir, "internal/bwhv/testdata/staffel.json", []byte(`{"team":"Musterverein Nord"}`))
	if code, out := run(); code != 0 {
		t.Fatalf("ausgeschlossene/erlaubte Pfade gemeldet (%d): %s", code, out)
	}
}

// Wortgrenzen: ein Muster mit Grenzen trifft nicht innerhalb längerer Wörter.
func TestPublicScan_KeineFalschenTreffer(t *testing.T) {
	dir, run := publicScanRepo(t, true)
	stage(t, dir, "internal/x_test.go", []byte("srv := newvHost7Server(t)\n"))
	if code, out := run(); code != 0 {
		t.Fatalf("falscher Treffer (%d): %s", code, out)
	}
}

// Ohne Musterkatalog (Basis-Repo) prüft das Gate nichts und bleibt grün.
func TestPublicScan_OhneKatalogUebersprungen(t *testing.T) {
	dir, run := publicScanRepo(t, false)
	stage(t, dir, "docs/runbook.md", []byte("Kabelhost\n"))
	code, out := run()
	if code != 0 || !strings.Contains(out, "übersprungen") {
		t.Fatalf("erwartet Exit 0 mit Hinweis, bekam %d: %s", code, out)
	}
}
