// Sichtbarkeits-Wächter als Test (Change opensource-1-pii-cleanup, Abschnitt
// 6): scripts/visibility-gate.sh muss bei einem öffentlichen Repo ohne
// bestandenes Gate rot werden und darf ein privates Repo nie blockieren.
package arch

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"testing"
)

func runVisibilityGate(t *testing.T, visibility, checklist string) int {
	t.Helper()
	script, err := filepath.Abs(filepath.Join("..", "..", "scripts", "visibility-gate.sh"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "publication-checklist.md")
	if err := os.WriteFile(path, []byte(checklist), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sh", script)
	cmd.Env = append(os.Environ(), "VISIBILITY="+visibility, "CHECKLIST="+path)
	_ = cmd.Run()
	return cmd.ProcessState.ExitCode()
}

func TestVisibilityGate(t *testing.T) {
	const offen = "# x\n\nGate „Veröffentlichung“: offen\n"
	const bestanden = "# x\n\nGate „Veröffentlichung“: bestanden\n"
	cases := []struct {
		name, visibility, checklist string
		want                        int
	}{
		{"privat ohne Gate", "private", offen, 0},
		{"öffentlich ohne Gate", "public", offen, 1},
		{"öffentlich ohne Gate-Zeile", "public", "# leer\n", 1},
		{"öffentlich mit bestandenem Gate", "public", bestanden, 0},
		{"unbekannte Sichtbarkeit", "", offen, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			v := c.visibility
			if v == "" {
				v = "geheim"
			}
			if got := runVisibilityGate(t, v, c.checklist); got != c.want {
				t.Fatalf("Exit %d, erwartet %d", got, c.want)
			}
		})
	}
}

// Die echte Checkliste muss die Gate-Zeile tragen, sonst wäre der Wächter bei
// einem öffentlichen Repo dauerhaft rot, ohne dass man ihn grün machen kann.
func TestVisibilityGate_ChecklisteHatGateZeile(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "docs", "development", "publication-checklist.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`(?m)^Gate „Veröffentlichung“: (offen|bestanden)$`).Match(data) {
		t.Fatal("docs/development/publication-checklist.md: Zeile `Gate „Veröffentlichung“: offen|bestanden` fehlt")
	}
	if got := runVisibilityGate(t, "private", string(data)); got != 0 {
		t.Fatalf("privat: Exit %d, erwartet 0", got)
	}
}
