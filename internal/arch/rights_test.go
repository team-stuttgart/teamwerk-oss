// Rechte-Invarianten als Test (vereinsfunktionen-rechte, Task 7.2), analog
// broadcast_test.go/goroutine_test.go.
//
// TestNoClubFunctionNamesInCode: Vereinsfunktionen sind Daten. Kein Code
// unter internal/ oder cmd/ (ohne Tests) prüft einen Funktionsschlüssel — weder
// als String-Literal noch in SQL ('trainer'). Rechte laufen über Blöcke
// (rights.Can & Co.), Eigenschaften (is_player, leadership_group) oder den
// Geltungsbereich. Ausgenommen: internal/rights (Seed, rights.MaintainerKey),
// internal/testutil (Fixtures) und die begründeten Fundstellen in
// functionNameAllowlist; ein Eintrag ohne Fundstelle lässt den Test fehlschlagen.
//
// TestEveryBlockHasCheck: jeder Block des Katalogs wird außerhalb von
// internal/rights mindestens einmal referenziert (rights.<Block>). Ein Block
// ohne Prüfung wäre in der Verwaltung pflegbar, ohne etwas zu bewirken.
package arch

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
)

// functionNameExemptDirs: Top-Level-Packages unter internal/, die Funktions-
// schlüssel tragen dürfen.
var functionNameExemptDirs = map[string]bool{
	"rights":   true, // Seed S1 und MaintainerKey
	"testutil": true, // Test-Fixtures
}

// functionNameAllowlist: "<Pfad relativ zu internal/ bzw. cmd/>:<Schlüssel>" →
// Begründung. Gleiche Wörter in anderer Bedeutung, oder ein Datenfilter.
var functionNameAllowlist = map[string]string{
	"chat/audiences.go:spieler":       "Chat-Zielgruppen- und Kachel-Arten (spieler/trainer/eltern), keine Vereinsfunktion",
	"chat/audiences.go:trainer":       "Chat-Zielgruppen- und Kachel-Arten (spieler/trainer/eltern), keine Vereinsfunktion",
	"chat/group_sources.go:spieler":   "Kachel-Art einer Gruppenquelle",
	"chat/group_sources.go:trainer":   "Kachel-Art einer Gruppenquelle",
	"chat/group_sync.go:spieler":      "Anzeigename der Kachel-Art",
	"chat/group_sync.go:trainer":      "Anzeigename der Kachel-Art",
	"chat/practice_groups.go:spieler": "Kachel-Art einer Übungsgruppen-Quelle",
	"chat/practice_groups.go:trainer": "Kachel-Art einer Übungsgruppen-Quelle",
	"chat/team_groups.go:spieler":     "Kachel-Art einer Mannschafts-Quelle",
	"chat/team_groups.go:trainer":     "Kachel-Art einer Mannschafts-Quelle",
	"members/handler.go:trainer":      "Datenfilter ?club_function=trainer (Trainersuche für die Kaderpflege), keine Rechteprüfung",
}

type nameHit struct {
	key   string // "<rel>:<schlüssel>"
	where string // Datei:Zeile
}

// scanFunctionNames sammelt String-Literale, die genau ein Schlüssel sind oder
// ihn in einfachen Anführungszeichen (SQL) enthalten.
func scanFunctionNames(t *testing.T, root string, exempt map[string]bool, names []string) []nameHit {
	t.Helper()
	var hits []nameHit
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		if info.IsDir() {
			if exempt[strings.Split(rel, string(filepath.Separator))[0]] {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(f, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			v, err := strconv.Unquote(lit.Value)
			if err != nil {
				return true
			}
			for _, name := range names {
				if v == name || strings.Contains(v, "'"+name+"'") {
					pos := fset.Position(lit.Pos())
					hits = append(hits, nameHit{
						key:   filepath.ToSlash(rel) + ":" + name,
						where: filepath.ToSlash(rel) + ":" + strconv.Itoa(pos.Line),
					})
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("scan %s: %v", root, err)
	}
	return hits
}

func seedKeys() []string {
	keys := make([]string, 0, len(rights.Seed))
	for _, s := range rights.Seed {
		keys = append(keys, s.Key)
	}
	return keys
}

func TestNoClubFunctionNamesInCode(t *testing.T) {
	var hits []nameHit
	hits = append(hits, scanFunctionNames(t, "..", functionNameExemptDirs, seedKeys())...)
	hits = append(hits, scanFunctionNames(t, filepath.Join("..", "..", "cmd"), nil, seedKeys())...)
	seen := map[string]bool{}
	for _, h := range hits {
		seen[h.key] = true
		if _, ok := functionNameAllowlist[h.key]; !ok {
			t.Errorf("%s: Funktionsschlüssel %q im Code — Rechte über Blöcke oder Eigenschaften prüfen (internal/rights), nicht über Namen",
				h.where, h.key[strings.LastIndex(h.key, ":")+1:])
		}
	}
	for key := range functionNameAllowlist {
		if !seen[key] {
			t.Errorf("functionNameAllowlist: verwaister Eintrag %q (keine Fundstelle mehr) — entfernen", key)
		}
	}
}

// TestNoClubFunctionNamesInCode_Poison beweist, dass der Scanner Literal und
// SQL-Fragment findet und Tests sowie ausgenommene Packages überspringt.
func TestNoClubFunctionNamesInCode_Poison(t *testing.T) {
	root := t.TempDir()
	write := func(rel, src string) {
		p := filepath.Join(root, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("dom/a.go", "package dom\nfunc f(k string) bool { return k == \"kassierer\" }\n")
	write("dom/b.go", "package dom\nconst q = `SELECT 1 FROM member_club_functions WHERE function = 'trainer'`\n")
	write("dom/c_test.go", "package dom\nconst x = \"vorstand\"\n")
	write("frei/d.go", "package frei\nconst y = \"medien\"\n")
	write("dom/e.go", "package dom\nconst z = \"trainers\"\n")

	hits := scanFunctionNames(t, root, map[string]bool{"frei": true}, seedKeys())
	var got []string
	for _, h := range hits {
		got = append(got, h.key)
	}
	sort.Strings(got)
	want := []string{"dom/a.go:kassierer", "dom/b.go:trainer"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("Scanner-Treffer = %v, erwartet %v", got, want)
	}
}

// blockConsts liest die Konstanten vom Typ Block aus internal/rights/catalog.go
// (Name → Wert).
func blockConsts(t *testing.T) map[string]rights.Block {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filepath.Join("..", "rights", "catalog.go"), nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]rights.Block{}
	for _, d := range f.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok || gd.Tok != token.CONST {
			continue
		}
		for _, s := range gd.Specs {
			vs := s.(*ast.ValueSpec)
			if id, ok := vs.Type.(*ast.Ident); !ok || id.Name != "Block" {
				continue
			}
			for i, n := range vs.Names {
				v, _ := strconv.Unquote(vs.Values[i].(*ast.BasicLit).Value)
				out[n.Name] = rights.Block(v)
			}
		}
	}
	return out
}

// rightsSelectors sammelt alle rights.<Name>-Referenzen unter root (ohne Tests
// und ohne exempt).
func rightsSelectors(t *testing.T, root string, exempt map[string]bool) map[string]bool {
	t.Helper()
	used := map[string]bool{}
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		if info.IsDir() {
			if exempt[strings.Split(rel, string(filepath.Separator))[0]] {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly|parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		alias := ""
		for _, imp := range f.Imports {
			if strings.HasSuffix(strings.Trim(imp.Path.Value, `"`), "/internal/rights") {
				alias = "rights"
				if imp.Name != nil {
					alias = imp.Name.Name
				}
			}
		}
		if alias == "" {
			return nil
		}
		f, err = parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok {
				if x, ok := sel.X.(*ast.Ident); ok && x.Name == alias {
					used[sel.Sel.Name] = true
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("scan %s: %v", root, err)
	}
	return used
}

// blocksWithoutCheck liefert die Blöcke des Katalogs, deren Konstante nirgends
// referenziert wird.
func blocksWithoutCheck(consts map[string]rights.Block, catalog []rights.Info, used map[string]bool) []rights.Block {
	byValue := map[rights.Block]string{}
	for name, b := range consts {
		byValue[b] = name
	}
	var missing []rights.Block
	for _, info := range catalog {
		if name, ok := byValue[info.Block]; !ok || !used[name] {
			missing = append(missing, info.Block)
		}
	}
	return missing
}

func TestEveryBlockHasCheck(t *testing.T) {
	consts := blockConsts(t)
	if len(consts) != len(rights.Catalog()) {
		t.Fatalf("catalog.go: %d Block-Konstanten, Katalog %d Einträge — Parser defekt?", len(consts), len(rights.Catalog()))
	}
	used := rightsSelectors(t, "..", map[string]bool{"rights": true, "testutil": true})
	for _, b := range blocksWithoutCheck(consts, rights.Catalog(), used) {
		t.Errorf("Block %q wird außerhalb von internal/rights nirgends geprüft — Prüfung ergänzen oder Block aus dem Katalog nehmen", b)
	}
}

// TestEveryBlockHasCheck_Poison: ein Katalog-Block ohne Referenz wird gemeldet,
// ein referenzierter nicht.
func TestEveryBlockHasCheck_Poison(t *testing.T) {
	consts := map[string]rights.Block{"Mitglieder": rights.Mitglieder, "Geister": "geister"}
	catalog := []rights.Info{{Block: rights.Mitglieder}, {Block: "geister"}}
	got := blocksWithoutCheck(consts, catalog, map[string]bool{"Mitglieder": true})
	if len(got) != 1 || got[0] != "geister" {
		t.Errorf("blocksWithoutCheck = %v, erwartet [geister]", got)
	}
}
