// Kein synchroner Benachrichtigungs-Versand im HTTP-Pfad (Gotcha „Push
// Notifications“ in docs/agent/06-gotchas.md). notify.Send verschickt pro
// Empfänger nacheinander, jedes Push-Abo mit eigenem Timeout — aus einem Handler
// aufgerufen wartet die Antwort auf den ganzen Fan-out (Performance-Review
// 10/2026: 17 Handler taten das). Handler nutzen notify.SendAsync.
//
// Dieser Test meldet jeden Aufruf von notify.Send außerhalb von internal/notify
// und internal/scheduler (Cron-Prozess, läuft bewusst synchron). Erlaubt ist
// notify.Send lexikalisch innerhalb eines Funktionsliterals, das an
// background.Go/GoDaemon übergeben wird — dort läuft es schon im Hintergrund,
// SendAsync hätte nur eine zweite Goroutine gestartet. Funktionen, die nur aus
// dem Hintergrund aufgerufen werden, stehen mit Begründung in
// syncNotifyAllowlist (Schlüssel Datei:Funktion); ein Eintrag ohne Fundort lässt
// den Test fehlschlagen.
package arch

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// syncNotifyAllowlist: "<Datei relativ zu internal/>:<Funktion>" -> Begründung.
var syncNotifyAllowlist = map[string]string{
	"videos/worker.go:notifySend":                 "Transcode-Worker läuft außerhalb des Requests",
	"matchreports/notify.go:notifyReviewers":      "wird nur über background.Go aufgerufen (submit.go)",
	"carpooling/handler.go:notifyTeamForNewSuche": "wird nur über background.Go aufgerufen (Upsert)",
	"carpooling/handler.go:notifyOpposite":        "wird nur über background.Go aufgerufen (Upsert)",
	"gamestats/job.go:Announcer":                  "Cron-Prozess (SendAsync stürbe mit ihm) bzw. manueller Abruf in background.Go",
	"dutynudge/job.go:Run":                        "Cron-Prozess (SendAsync stürbe mit ihm), nur über SchedulerJob",
}

type syncNotifyHit struct {
	fn   string // umschließende Funktion ("" auf Paketebene)
	line int
}

// syncNotifyCalls liefert die notify.Send-Aufrufe in f, die nicht innerhalb
// eines an background.Go/GoDaemon übergebenen Funktionsliterals stehen.
func syncNotifyCalls(fset *token.FileSet, f *ast.File, notifyAlias, backgroundAlias string) []syncNotifyHit {
	type span struct{ from, to token.Pos }
	var bg []span
	if backgroundAlias != "" {
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || (sel.Sel.Name != "Go" && sel.Sel.Name != "GoDaemon") {
				return true
			}
			if ident, ok := sel.X.(*ast.Ident); !ok || ident.Name != backgroundAlias {
				return true
			}
			for _, arg := range call.Args {
				if lit, ok := arg.(*ast.FuncLit); ok {
					bg = append(bg, span{lit.Pos(), lit.End()})
				}
			}
			return true
		})
	}
	inBackground := func(p token.Pos) bool {
		for _, s := range bg {
			if p >= s.from && p < s.to {
				return true
			}
		}
		return false
	}

	var hits []syncNotifyHit
	for _, decl := range f.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		// Jede Verwendung von notify.Send zählt — auch als Wert
		// (`send := notify.Send; send(...)`), sonst schlüpfte ein handgebauter
		// synchroner Aufruf am Gate vorbei.
		ast.Inspect(fd, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Send" {
				return true
			}
			if ident, ok := sel.X.(*ast.Ident); ok && ident.Name == notifyAlias && !inBackground(sel.Pos()) {
				hits = append(hits, syncNotifyHit{fn: fd.Name.Name, line: fset.Position(sel.Pos()).Line})
			}
			return true
		})
	}
	return hits
}

type syncNotifyOccurrence struct {
	key  string // Datei:Funktion
	file string
	line int
}

func importAlias(f *ast.File, path, dflt string) string {
	for _, imp := range f.Imports {
		if strings.Trim(imp.Path.Value, `"`) != path {
			continue
		}
		if imp.Name != nil {
			return imp.Name.Name
		}
		return dflt
	}
	return ""
}

func collectSyncNotify(t *testing.T) []syncNotifyOccurrence {
	t.Helper()
	root := internalRoot(t)
	var occs []syncNotifyOccurrence
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		pkg := strings.SplitN(rel, "/", 2)[0]
		if pkg == "notify" || pkg == "scheduler" {
			return nil
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		notifyAlias := importAlias(f, modulePrefix+"notify", "notify")
		if notifyAlias == "" {
			return nil
		}
		bgAlias := importAlias(f, modulePrefix+"background", "background")
		for _, h := range syncNotifyCalls(fset, f, notifyAlias, bgAlias) {
			occs = append(occs, syncNotifyOccurrence{key: rel + ":" + h.fn, file: rel, line: h.line})
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking internal/: %v", err)
	}
	return occs
}

func TestArchitecture_KeinSynchronerNotifyImHandler(t *testing.T) {
	for _, o := range collectSyncNotify(t) {
		if _, ok := syncNotifyAllowlist[o.key]; ok {
			continue
		}
		t.Errorf("%s:%d: notify.Send blockiert den Request bis zum Ende des Fan-outs — notify.SendAsync verwenden, in background.Go einbetten oder mit Begründung in syncNotifyAllowlist (%q) aufnehmen",
			o.file, o.line, o.key)
	}
}

func TestArchitecture_SyncNotifyAllowlistOhneWaisen(t *testing.T) {
	found := map[string]bool{}
	for _, o := range collectSyncNotify(t) {
		found[o.key] = true
	}
	for key := range syncNotifyAllowlist {
		if !found[key] {
			t.Errorf("syncNotifyAllowlist-Eintrag %q ruft notify.Send nicht (mehr) auf — Eintrag entfernen", key)
		}
	}
}

// Poison: der Detektor erkennt notify.Send (auch unter Alias und als Wert)
// samt Funktion, nicht aber SendAsync und nicht einen Aufruf innerhalb von
// background.Go.
func TestArchitecture_SyncNotifyDetektor(t *testing.T) {
	src := `package x
import n "x/notify"
import bg "x/background"
func a() { n.Send(nil, nil, nil, "", "", "", "") }
func b() { n.SendAsync(nil, nil, nil, "", "", "", "") }
func c() { bg.Go("x", func() { n.Send(nil, nil, nil, "", "", "", "") }) }
func d() { s := n.Send; s(nil, nil, nil, "", "", "", "") }
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "x.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	got := syncNotifyCalls(fset, f, "n", "bg")
	if len(got) != 2 || got[0].fn != "a" || got[1].fn != "d" {
		t.Errorf("erwartet die Aufrufe in a und d (Wert-Verwendung), got %+v", got)
	}
}
