// Index-Invariante der Agenten-Doku (Harness-Engineering, Säule 1 —
// Context-Engineering). Die domänenspezifischen Gotchas liegen unter
// docs/agent/domains/ und werden NICHT per @-Import geladen; ein Agent findet
// sie ausschließlich über den Index in docs/agent/06-gotchas.md. Eine
// Domänen-Datei ohne Index-Zeile ist damit unsichtbar, ein Index-Eintrag ohne
// Datei schickt den Agenten ins Leere. Beides lässt diesen Test fehlschlagen.
package arch

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestAgentDocs_DomainIndexVollstaendig(t *testing.T) {
	root := repoRoot(t)
	index, err := os.ReadFile(filepath.Join(root, "docs", "agent", "06-gotchas.md"))
	if err != nil {
		t.Fatalf("06-gotchas.md lesen: %v", err)
	}

	referenced := map[string]bool{}
	for _, m := range regexp.MustCompile("`domains/([a-z0-9-]+\\.md)`").FindAllStringSubmatch(string(index), -1) {
		referenced[m[1]] = true
	}

	entries, err := os.ReadDir(filepath.Join(root, "docs", "agent", "domains"))
	if err != nil {
		t.Fatalf("docs/agent/domains lesen: %v", err)
	}
	present := map[string]bool{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		present[e.Name()] = true
		if !referenced[e.Name()] {
			t.Errorf("docs/agent/domains/%s fehlt im Index von 06-gotchas.md — ohne Index-Zeile findet kein Agent die Datei", e.Name())
		}
	}
	for name := range referenced {
		if !present[name] {
			t.Errorf("06-gotchas.md verweist auf domains/%s, die Datei existiert nicht", name)
		}
	}
}
