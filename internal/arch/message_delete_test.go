// Lesestand als Wasserstand (chat-lesestand): conversation_members.
// last_read_message_id setzt voraus, dass eine neue Nachricht eine größere ID
// bekommt als jede gelesene. messages.id ist kein AUTOINCREMENT — wer die
// höchste Nachricht der Tabelle hart löscht, gibt ihre ID für die nächste frei,
// und die gälte bei allen mit diesem Wasserstand als gelesen. Ein harter
// Löschpfad muss deshalb Wasserstände und Lese-Marken nachziehen (Muster:
// clampReadState in internal/auth). Dieser Test hält die Löschpfade sichtbar:
// jedes `DELETE FROM messages` außerhalb der Allowlist ist rot.
package arch

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// messageDeleteAllowlist: Datei relativ zu internal/ -> Begründung.
var messageDeleteAllowlist = map[string]string{
	"auth/handler.go": "DeleteUser zieht Lesestände per clampReadState nach",
}

var messageDeleteRe = regexp.MustCompile(`(?i)DELETE\s+FROM\s+messages\b`)

func TestArchitecture_HartesLoeschenVonNachrichten(t *testing.T) {
	root := internalRoot(t)
	found := map[string]bool{}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !messageDeleteRe.Match(src) {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		found[rel] = true
		if _, ok := messageDeleteAllowlist[rel]; !ok {
			t.Errorf("%s löscht Nachrichten hart — Wasserstände und Lese-Marken nachziehen (clampReadState) und mit Begründung in messageDeleteAllowlist aufnehmen", rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for rel := range messageDeleteAllowlist {
		if !found[rel] {
			t.Errorf("messageDeleteAllowlist-Eintrag %q löscht keine Nachrichten (mehr) — Eintrag entfernen", rel)
		}
	}
}
