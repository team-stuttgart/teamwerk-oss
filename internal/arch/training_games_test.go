// Trainingsspiel-Gate (Change trainingsspiel-scoreboard): ein Spiel mit
// games.is_training = 1 zählt in keiner Auswertung. Es gibt keine zentrale
// Spiele-Abfrage, deshalb meldet dieser Test jede SQL-Abfrage auf `games` in
// einem Auswertungs-Package, die weder den Filter `is_training` enthält noch in
// der begründeten Allowlist als Planung/Anzeige steht. Wer eine neue Abfrage
// schreibt, muss sich damit entscheiden: Auswertung (Filter setzen) oder
// Planung (Allowlist mit Begründung). Nur stdlib, analog broadcast_test.go.
package arch

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// trainingAuditedPackages sind die Packages unter internal/, in denen Spiele
// gezählt, gewertet oder zur Erinnerung an die Erfassung abgefragt werden.
var trainingAuditedPackages = map[string]bool{
	"attendance": true, "dutyfairness": true, "dashboard": true,
	"absences": true, "gamestats": true, "matchreports": true, "scheduler": true,
}

// gamesQueryRE trifft `FROM games` / `JOIN games`, nicht `bwhv_games` (der
// Unterstrich gehört zum Wort).
var gamesQueryRE = regexp.MustCompile(`(?i)\b(from|join)\s+games\b`)

// trainingAllowlist: Abfragen, die Trainingsspiele BEWUSST mitführen, weil sie
// planen oder anzeigen, nicht auswerten. Schlüssel = "<Datei unter internal/>:<Funktion>".
// Jeder Eintrag MUSS auf eine real vorhandene, ungefilterte Abfrage zeigen.
var trainingAllowlist = map[string]string{
	"gamestats/announce_send.go:LoadAnnouncements": "Ergebnis-Meldung: liest nur Heim/Auswärts des schon gemeldeten Spiels; ein Trainingsspiel hat keine BWHV-Begegnung",
	"attendance/matrix.go:loadMatrixEvents":        "Zusagen-Matrix: Planung (wer kommt), keine Statistik",
	"attendance/matrix.go:loadMatrixFacts":         "Zusagen-Matrix: Fakten zu den Terminen der Matrix",

	"dashboard/handler.go:queryNextEvents":                      "Startseite: nächste Termine",
	"dashboard/handler.go:queryMeineDienste":                    "Startseite: eigene Dienste, auch am Trainingsspiel",
	"dashboard/handler.go:queryMeineDiensteAushilfe":            "Startseite: Aushilfe-Dienste",
	"dashboard/handler.go:queryCarpoolingConfirmed":             "Startseite: Fahrgemeinschaften",
	"dashboard/handler.go:queryCarpoolingOpenRequests":          "Startseite: offene Fahrt-Anfragen",
	"absences/handler.go:collectPreviewEvents":                  "Abwesenheit zieht Zusagen ab, auch bei Trainingsspielen",
	"absences/handler.go:Create":                                "Abwesenheit setzt automatische Absagen, auch bei Trainingsspielen",
	"absences/handler.go:Update":                                "Abwesenheit setzt automatische Absagen, auch bei Trainingsspielen",
	"matchreports/archive.go:copyImagesToDocuments":             "Ablage der Berichtsbilder je Bericht, kein Zählen",
	"matchreports/create.go:Create":                             "Bericht-Ablauf je Bericht, kein Zählen",
	"matchreports/list.go:loadMyReports":                        "Bericht-Ablauf je Bericht, kein Zählen",
	"matchreports/list.go:loadMyOpenSlots":                      "Bericht-Ablauf je Dienst, kein Zählen",
	"matchreports/submit.go:SubmitForReview":                    "Bericht-Ablauf je Bericht, kein Zählen",
	"matchreports/pending.go:Pending":                           "Bericht-Ablauf je Bericht, kein Zählen",
	"matchreports/publish.go:assemblePublishRequest":            "Bericht-Ablauf je Bericht, kein Zählen",
	"matchreports/return.go:Return":                             "Bericht-Ablauf je Bericht, kein Zählen",
	"gamestats/schedule.go:lookupOwnGame":                       "BWHV-Verknüpfung über games.external_id, Trainingsspiele haben keine",
	"scheduler/event_notes_push.go:resolveEventNote":            "Push: Termin-Notiz, kein Zählen",
	"scheduler/game_meeting_push.go:processPendingGameMeetings": "Push: Treffzeit, auch am Trainingsspiel",
	"scheduler/scheduler.go:sendCarpoolingReminders":            "Push: Fahrgemeinschafts-Erinnerung",
	"scheduler/scheduler.go:sendGameReminders":                  "Push: Zusage-Erinnerung, auch am Trainingsspiel",
	"scheduler/scheduler.go:sendMatchReportReviewReminders":     "Push: Bericht-Prüfung je Bericht, kein Zählen",
	"gamestats/aggregates.go:ownTeams":                          "BWHV-Staffel: eigene Mannschaften über bwhv_games.game_id",
}

type gamesQueryOccurrence struct {
	key  string // "<pkg>/<datei>:<Funktion>"
	line int
}

// findUnfilteredGamesQueries liefert jede Funktion, die ein SQL-Literal auf
// `games` ohne `is_training` enthält.
func findUnfilteredGamesQueries(fset *token.FileSet, f *ast.File, rel string) []gamesQueryOccurrence {
	var out []gamesQueryOccurrence
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			if gamesQueryRE.MatchString(lit.Value) && !strings.Contains(lit.Value, "is_training") {
				out = append(out, gamesQueryOccurrence{
					key:  rel + ":" + fn.Name.Name,
					line: fset.Position(lit.Pos()).Line,
				})
			}
			return true
		})
	}
	return out
}

func collectUnfilteredGamesQueries(t *testing.T) []gamesQueryOccurrence {
	t.Helper()
	root := internalRoot(t)
	var occs []gamesQueryOccurrence
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if !trainingAuditedPackages[strings.SplitN(rel, "/", 2)[0]] {
			return nil
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		occs = append(occs, findUnfilteredGamesQueries(fset, f, rel)...)
		return nil
	})
	if err != nil {
		t.Fatalf("walking internal/: %v", err)
	}
	return occs
}

func TestArchitecture_SpieleAbfragenFilternTrainingsspiele(t *testing.T) {
	var bad []string
	for _, o := range collectUnfilteredGamesQueries(t) {
		if _, ok := trainingAllowlist[o.key]; !ok {
			bad = append(bad, o.key)
		}
	}
	sort.Strings(bad)
	for _, k := range bad {
		t.Errorf("%s: Abfrage auf games ohne is_training. Auswertung: `AND g.is_training = 0` setzen. Planung/Anzeige: mit Begründung in trainingAllowlist eintragen.", k)
	}
}

func TestArchitecture_TrainingAllowlistHatKeineWaisen(t *testing.T) {
	seen := map[string]bool{}
	for _, o := range collectUnfilteredGamesQueries(t) {
		seen[o.key] = true
	}
	for k := range trainingAllowlist {
		if !seen[k] {
			t.Errorf("Allowlist-Eintrag %q zeigt auf keine ungefilterte games-Abfrage mehr (entfernen)", k)
		}
	}
}

// Poison: der Detektor erkennt eine ungefilterte Abfrage und lässt eine
// gefilterte sowie bwhv_games durch (sonst wäre das Gate wirkungslos).
func TestArchitecture_TrainingDetektorPoison(t *testing.T) {
	src := "package x\n" +
		"func bad()  { _ = `SELECT g.id FROM games g WHERE g.season_id = ?` }\n" +
		"func good() { _ = `SELECT g.id FROM games g WHERE g.is_training = 0` }\n" +
		"func bwhv() { _ = `SELECT g.id FROM bwhv_games g` }\n" +
		"func join() { _ = `SELECT 1 FROM duty_slots ds JOIN games g ON g.id = ds.game_id` }\n"
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "x.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, o := range findUnfilteredGamesQueries(fset, f, "x.go") {
		got[o.key] = true
	}
	if !got["x.go:bad"] || !got["x.go:join"] {
		t.Errorf("ungefilterte Abfragen nicht erkannt: %v", got)
	}
	if got["x.go:good"] || got["x.go:bwhv"] {
		t.Errorf("Fehlalarm: %v", got)
	}
}
