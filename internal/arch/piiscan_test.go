// PII-Guard als Test (Change opensource-1-pii-cleanup, Abschnitt 5): der
// pre-commit-Hook scripts/pii-scan.sh muss jede Klasse aus dem Vorfall vom
// 11.10.2026 abweisen — auch unter unauffälligem Dateinamen. Der Test legt je
// Fall ein Wegwerf-Repo an, staget eine bewusst kontaminierte Datei und
// verlangt Exit 1; saubere Dateien und dokumentierte Beispiel-IBANs müssen
// durchgehen (sonst würde der Hook umgangen statt beachtet).
//
// Alle Namen und Werte hier sind erfunden. Die Namensliste ist eine
// Wegwerf-Datei mit Pseudonymen, nicht die echte Denylist.
package arch

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func piiScanRepo(t *testing.T) (dir string, run func(env ...string) (int, string)) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git nicht verfügbar")
	}
	script, err := filepath.Abs(filepath.Join("..", "..", "scripts", "pii-scan.sh"))
	if err != nil {
		t.Fatal(err)
	}
	dir = t.TempDir()
	denylist := filepath.Join(t.TempDir(), "denylist.txt")
	if err := os.WriteFile(denylist, []byte("Quirinus Zettelbach\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "init", "-q")
	run = func(env ...string) (int, string) {
		cmd := exec.Command("sh", script, "--staged")
		cmd.Dir = dir
		cmd.Env = append(cleanGitEnv(), append([]string{"TEAMWERK_PII_DENYLIST=" + denylist}, env...)...)
		out, _ := cmd.CombinedOutput()
		return cmd.ProcessState.ExitCode(), string(out)
	}
	return dir, run
}

// cleanGitEnv entfernt GIT_*-Variablen. Aus einem Git-Hook heraus (pre-push)
// zeigen GIT_DIR/GIT_INDEX_FILE auf das echte Repo; das Temp-Repo des Tests
// würde sonst dessen Index lesen und schreiben.
func cleanGitEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GIT_") {
			env = append(env, kv)
		}
	}
	return env
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = cleanGitEnv()
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func stage(t *testing.T, dir, name string, content []byte) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, content, 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", "-f", name)
}

func TestPIIScan_WeistKontaminierteDateienAb(t *testing.T) {
	sqlite := append([]byte("SQLite format 3\x00"), make([]byte, 84)...)
	cases := []struct {
		name, file, reason string
		content            []byte
	}{
		{"SQLite unter harmlosem Namen", "notes/archiv.txt", "Datenbank", sqlite},
		{"SQL-Dump", "export/stand.txt", "Dump", []byte("INSERT INTO members VALUES(1,'Max','Mustermann');\n")},
		{"Upload unter storage/", "storage/uploads/a.bin", "Verbotene Datei", []byte("x")},
		{"Foto außerhalb der Bildordner", "docs/team.jpg", "Foto", []byte("\xff\xd8\xff")},
		{"gültige IBAN", "internal/x/fixture.go", "IBAN", []byte("var iban = \"DE17123456780000000001\"\n")},
		{"Name aus der Denylist", "docs/notiz.md", "Personenbezug", []byte("Rückruf von Quirinus Zettelbach\n")},
		{"Datenbank-Backup", "teamwerk.db.bak", "Verbotene Datei", []byte("x")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir, run := piiScanRepo(t)
			stage(t, dir, c.file, c.content)
			code, out := run()
			if code != 1 || !strings.Contains(out, c.reason) {
				t.Fatalf("Exit %d, erwartet 1 mit %q:\n%s", code, c.reason, out)
			}
		})
	}
}

func TestPIIScan_LaesstSaubereDateienDurch(t *testing.T) {
	dir, run := piiScanRepo(t)
	stage(t, dir, "internal/x/x.go", []byte("package x\n\n// Max Mustermann, Beispiel-IBAN DE89370400440532013000\n"))
	stage(t, dir, "internal/x/x_test.go", []byte("package x\n\nconst q = `INSERT INTO users (email) VALUES (?)`\n"))
	stage(t, dir, "web/public/icons/a.png", []byte("\x89PNG"))
	stage(t, dir, "testdata/m.csv", []byte("Name;IBAN\nErika Mustermann;DE12370400440532013000\n"))
	if code, out := run(); code != 0 {
		t.Fatalf("Exit %d, erwartet 0:\n%s", code, out)
	}
}

func TestPIIScan_NotausgangIstSichtbar(t *testing.T) {
	dir, run := piiScanRepo(t)
	stage(t, dir, "notes/archiv.txt", append([]byte("SQLite format 3\x00"), make([]byte, 84)...))
	code, out := run("TEAMWERK_PII_SKIP=1")
	if code != 0 || !strings.Contains(out, "ÜBERSPRUNGEN") {
		t.Fatalf("Exit %d, erwartet 0 mit Warnung:\n%s", code, out)
	}
}
