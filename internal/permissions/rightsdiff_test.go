//go:build rightsdiff

// Differenz-Prüfung „Original gegen Branch“ (vereinsfunktionen-rechte): ruft
// jede GET-Route des Branch-Routers mit echten IDs je Persona auf beiden
// Servern auf und vergleicht Status und JSON. Aufruf über scripts/rightsdiff.sh.
package permissions_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	appdb "github.com/team-stuttgart/teamwerk-oss/internal/db"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil/prodserver"
)

// idSources: erstes Pfadsegment nach /api/ → Abfrage für Beispiel-IDs.
var idSources = map[string]string{
	"members":              `SELECT id FROM members ORDER BY id`,
	"games":                `SELECT id FROM games ORDER BY id`,
	"teams":                `SELECT id FROM teams ORDER BY id`,
	"kader":                `SELECT id FROM kader WHERE kind = 'team' ORDER BY id`,
	"practice-groups":      `SELECT id FROM kader WHERE kind = 'practice' ORDER BY id`,
	"training-sessions":    `SELECT id FROM training_sessions ORDER BY id`,
	"trainings":            `SELECT id FROM training_sessions ORDER BY id`,
	"training-series":      `SELECT id FROM training_series ORDER BY id`,
	"videos":               `SELECT id FROM videos ORDER BY id`,
	"duty-slots":           `SELECT id FROM duty_slots ORDER BY id`,
	"duty-types":           `SELECT id FROM duty_types ORDER BY id`,
	"duty-templates":       `SELECT id FROM duty_templates ORDER BY id`,
	"duty-assignments":     `SELECT id FROM duty_assignments ORDER BY id`,
	"match-reports":        `SELECT id FROM match_reports ORDER BY id`,
	"folders":              `SELECT id FROM folders ORDER BY id`,
	"files":                `SELECT id FROM files ORDER BY id`,
	"seasons":              `SELECT id FROM seasons ORDER BY id`,
	"users":                `SELECT id FROM users ORDER BY id`,
	"training-diary":       `SELECT id FROM training_diary_entries ORDER BY id`,
	"club-functions":       `SELECT id FROM club_functions ORDER BY id`,
	"mitfahrgelegenheiten": `SELECT id FROM mitfahrgelegenheiten ORDER BY id`,
}

// skipRoute: nicht vergleichbar (Streams, signierte URLs, Zufall, Dateien).
func skipRoute(pattern string) bool {
	for _, s := range []string{"/api/events", "/hls/", "/play", "/download", "/proof", "/blob", "/pdf",
		"/api/metrics", "/api/healthz", "/calendar/", ".ics", "/encoder-downloads", "/spielwerk/downloads", "/upload"} {
		if strings.Contains(pattern, s) {
			return true
		}
	}
	return false
}

// volatile: Felder, die zwischen zwei Abrufen ohne Rechteänderung wechseln.
var volatile = map[string]bool{"token": true, "master_url": true, "expires_at": true, "generated_at": true,
	"server_time": true, "now": true, "rsvp_locks_at": true, "request_id": true, "ts": true, "free_bytes": true}

// expected: bewusste Abweichungen laut seed-mapping.md (Δ-Nummern) und neue
// Felder des Changes. Jede andere Abweichung lässt den Test fehlschlagen.
// Personas leer = alle.
type expectation struct {
	Route    string
	Kind     diffKind
	Personas []string
	Why      string
}

var expected = []expectation{
	{"/api/admin/audit-log", kindChanged, []string{"admin"}, "Protokoll enthält die Anfragen des Laufs selbst"},
	{"/api/duty-board", kindChanged, []string{"vorstand"}, "Δ3: Vorstand darf abhaken (dienste:W)"},
	{"/api/duty-slots", kindChanged, []string{"vorstand"}, "Δ3: Vorstand darf abhaken (dienste:W)"},
	{"/api/duty-board", kindChanged, []string{"sl", "sl_parent_c"}, "Δ9: SL sieht alle Slots der Saison"},
	{"/api/duty-fairness/rangliste", kindChanged, []string{"sl", "sl_parent_c"}, "Δ9: SL sieht die Rangliste aller Teams"},
	{"/api/games/my", kindChanged, []string{"vorstand", "vorstand_trainer_b"}, "Δ12: Vorstand sieht alle Spiele unter „Meine Spiele“"},
	{"/api/games/{id}/responses", kindChanged, []string{"trainer_a", "trainer_a_parent_b", "trainer_extern_c", "trainer_gruppe", "trainer_ohne_kader", "vorstand_trainer_b"},
		"Δ17: Absagegründe nur mit getragener Funktion im Kader des Termins"},
	{"/api/training-sessions/{id}", kindChanged, []string{"trainer_a_parent_b", "vorstand_trainer_b"}, "Δ17: Absagegründe nur mit getragener Funktion im Kader des Termins"},
	{"/api/games/{id}/participants", kindRemoved, []string{"trainer_a", "trainer_a_parent_b", "trainer_extern_c", "trainer_gruppe", "trainer_ohne_kader"},
		"Δ18: Teilnehmerliste mit Gründen nur für den Stab des Spiels"},
	{"/api/teams/{id}/rsvp-matrix", kindStatus, []string{"trainer_a", "trainer_a_parent_b", "trainer_extern_c", "trainer_gruppe", "trainer_ohne_kader"},
		"Δ19: Rückmelde-Matrix nur der eigenen Mannschaft (vereinsweit training:R für alle)"},
	{"/api/training-sessions/{id}/attendances", kindChanged, []string{"eingetragen_ohne_funktion_a"},
		"Δ17: Absagegründe nur mit getragener Funktion im Kader des Termins"},
	{"/api/training-series/{id}/unavailabilities", kindStatus, []string{"vorstand_trainer_b"},
		"Δ16: Vorstand + Trainer B pflegt keine Trainings fremder Kader mehr (Vorstand hat training:R)"},
	{"/api/kader", kindAdded, nil, "neues Feld staff (Mannschaftsfunktionen)"},
	{"/api/kader/{id}", kindAdded, nil, "neues Feld staff (Mannschaftsfunktionen)"},
	{"/api/me", kindChanged, []string{"admin", "medien", "vorstand", "vorstand_trainer_b"}, "neue Capabilities und Nav „Vereinsfunktionen“"},
	{"/api/videos", kindChanged, []string{"sl", "sl_parent_c"}, "Δ11: SL sieht alle Videos"},
	{"/api/videos/{id}", kindStatus, []string{"sl", "sl_parent_c"}, "Δ11: SL sieht alle Videos"},
	{"/api/videos/{id}", kindAdded, nil, "neues Feld can_manage"},
	{"/api/club-functions", kindChanged, nil, "chat-gruppen-block: Katalog um chat_gruppen erweitert"},
	{"/api/club-functions", kindAdded, nil, "chat-gruppen-block: vorstand und sportliche_leitung tragen chat_gruppen (Migration 080)"},
}

func expectedWhy(route string, kind diffKind, persona string) (string, bool) {
	for _, e := range expected {
		if e.Route == route && e.Kind == kind && (len(e.Personas) == 0 || slices.Contains(e.Personas, persona)) {
			return e.Why, true
		}
	}
	return "", false
}

// baseConstRoutes: Routen, die der Router des Originals über eine Konstante
// registriert (kein Literal in router.go).
var baseConstRoutes = []string{"/api/admin/audit-log"}

type diffKind string

const (
	kindStatus  diffKind = "STATUS"
	kindChanged diffKind = "CHANGED"
	kindRemoved diffKind = "REMOVED"
	kindAdded   diffKind = "ADDED"
)

type finding struct {
	Route, Persona string
	Kind           diffKind
	Detail         string
}

func TestRightsDiff(t *testing.T) {
	mainURL, branchURL := os.Getenv("RIGHTSDIFF_MAIN_URL"), os.Getenv("RIGHTSDIFF_BRANCH_URL")
	secret, dbPath := os.Getenv("RIGHTSDIFF_SECRET"), os.Getenv("RIGHTSDIFF_DB")
	if mainURL == "" || branchURL == "" || secret == "" || dbPath == "" {
		t.Skip("RIGHTSDIFF_MAIN_URL, RIGHTSDIFF_BRANCH_URL, RIGHTSDIFF_SECRET, RIGHTSDIFF_DB setzen (scripts/rightsdiff.sh)")
	}
	db, err := appdb.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	raw, err := os.ReadFile(strings.TrimSuffix(dbPath, ".branch.db") + ".db.personas.json")
	if err != nil {
		t.Fatalf("Personas: %v", err)
	}
	personas := map[string]int{}
	json.Unmarshal(raw, &personas)
	// Neue Routen: Muster, die im Router des Originals nicht vorkommen.
	baseRouter, err := os.ReadFile(os.Getenv("RIGHTSDIFF_BASE_ROUTER"))
	if err != nil {
		t.Fatalf("RIGHTSDIFF_BASE_ROUTER: %v", err)
	}

	// Routen des Branch-Routers.
	walkSrv := prodserver.New(t, testutil.NewDB(t))
	var patterns []string
	chi.Walk(walkSrv.Config.Handler.(chi.Routes), func(method, pattern string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if method == http.MethodGet && strings.HasPrefix(pattern, "/api/") && !skipRoute(pattern) {
			patterns = append(patterns, pattern)
		}
		return nil
	})
	sort.Strings(patterns)

	ids := map[string][]int{}
	for seg, q := range idSources {
		rows, err := db.Query(q)
		if err != nil {
			continue
		}
		for rows.Next() {
			var id int
			rows.Scan(&id)
			ids[seg] = append(ids[seg], id)
		}
		rows.Close()
	}

	type tokens struct{ main, branch string }
	toks := map[string]tokens{}
	labels := make([]string, 0, len(personas))
	// RIGHTSDIFF_BASE_TOKENS=current: die Basis kennt bereits Rechte-Blöcke
	// (Ref nach vereinsfunktionen-rechte) und bekommt dasselbe Token-Format wie
	// der Arbeitsstand; unbekannte Blöcke im Token ignoriert sie.
	currentBase := os.Getenv("RIGHTSDIFF_BASE_TOKENS") == "current"
	for label, uid := range personas {
		labels = append(labels, label)
		base := branchToken(t, db, secret, uid)
		if !currentBase {
			base = mainToken(t, db, secret, uid)
		}
		toks[label] = tokens{base, branchToken(t, db, secret, uid)}
	}
	sort.Strings(labels)

	// Weiterleitungen nicht folgen; die Basis-URL im Inhalt neutralisieren.
	client := &http.Client{Timeout: 20 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	get := func(base, path, tok string) (int, any) {
		req, _ := http.NewRequest(http.MethodGet, base+path, nil)
		req.Header.Set("Authorization", "Bearer "+tok)
		res, err := client.Do(req)
		if err != nil {
			return -1, nil
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		b = []byte(strings.ReplaceAll(string(b), base, "<base>"))
		if loc := res.Header.Get("Location"); loc != "" {
			b = append(b, []byte(" Location: "+strings.ReplaceAll(loc, base, "<base>"))...)
		}
		var v any
		if json.Unmarshal(b, &v) != nil {
			v = strings.TrimSpace(string(b))
		}
		return res.StatusCode, v
	}

	var findings []finding
	var requests, skipped int
	newRoutes := map[string]bool{}
	for _, pattern := range patterns {
		paths := expand(pattern, ids)
		if paths == nil {
			skipped++
			continue
		}
		for _, path := range paths {
			for _, label := range labels {
				tk := toks[label]
				sm, bm := get(mainURL, path, tk.main)
				sb, bb := get(branchURL, path, tk.branch)
				requests++
				if !strings.Contains(string(baseRouter), `"`+pattern+`"`) && !slices.Contains(baseConstRoutes, pattern) {
					newRoutes[pattern] = true // im Original nicht vergleichbar
					continue
				}
				if sm != sb {
					findings = append(findings, finding{pattern, label, kindStatus, fmt.Sprintf("%s: %d → %d", path, sm, sb)})
					continue
				}
				for _, d := range jsonDiff("", bm, bb) {
					findings = append(findings, finding{pattern, label, d.kind, path + " " + d.path})
				}
			}
		}
	}
	report(t, findings, requests, skipped, newRoutes)
}

// expand setzt Beispiel-IDs für den einen Pfadparameter ein; nil = nicht
// auflösbar (mehrere oder unbekannte Parameter).
func expand(pattern string, ids map[string][]int) []string {
	n := strings.Count(pattern, "{")
	if n == 0 {
		return []string{pattern}
	}
	if n > 1 {
		return nil
	}
	seg := strings.Split(strings.TrimPrefix(pattern, "/api/"), "/")[0]
	list := ids[seg]
	if len(list) == 0 {
		return nil
	}
	i := strings.Index(pattern, "{")
	j := strings.Index(pattern, "}")
	var out []string
	for _, id := range list {
		out = append(out, pattern[:i]+fmt.Sprint(id)+pattern[j+1:])
	}
	return out
}

type jdiff struct {
	kind diffKind
	path string
}

// jsonDiff vergleicht zwei JSON-Werte und liefert die Pfade der Abweichungen
// (ohne Werte). Felder nur im Branch zählen als ADDED.
func jsonDiff(path string, a, b any) []jdiff {
	switch av := a.(type) {
	case map[string]any:
		bv, ok := b.(map[string]any)
		if !ok {
			return []jdiff{{kindChanged, path}}
		}
		var out []jdiff
		for k, x := range av {
			if volatile[k] {
				continue
			}
			y, has := bv[k]
			if !has {
				out = append(out, jdiff{kindRemoved, path + "." + k})
				continue
			}
			out = append(out, jsonDiff(path+"."+k, x, y)...)
		}
		for k := range bv {
			if _, has := av[k]; !has && !volatile[k] {
				out = append(out, jdiff{kindAdded, path + "." + k})
			}
		}
		return out
	case []any:
		bv, ok := b.([]any)
		if !ok || len(av) != len(bv) {
			return []jdiff{{kindChanged, path + "[]"}}
		}
		var out []jdiff
		for i := range av {
			out = append(out, jsonDiff(fmt.Sprintf("%s[%d]", path, i), av[i], bv[i])...)
		}
		return dedupe(out)
	default:
		if !reflect.DeepEqual(a, b) {
			return []jdiff{{kindChanged, path}}
		}
		return nil
	}
}

func dedupe(in []jdiff) []jdiff {
	seen := map[jdiff]bool{}
	var out []jdiff
	for _, d := range in {
		if !seen[d] {
			seen[d] = true
			out = append(out, d)
		}
	}
	return out
}

func report(t *testing.T, findings []finding, requests, skipped int, newRoutes map[string]bool) {
	type key struct {
		Route string
		Kind  diffKind
	}
	grouped := map[key]map[string][]string{}
	for _, f := range findings {
		k := key{f.Route, f.Kind}
		if grouped[k] == nil {
			grouped[k] = map[string][]string{}
		}
		grouped[k][f.Persona] = append(grouped[k][f.Persona], f.Detail)
	}
	var keys []key
	for k := range grouped {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].Route != keys[j].Route {
			return keys[i].Route < keys[j].Route
		}
		return keys[i].Kind < keys[j].Kind
	})
	var b strings.Builder
	var unexpected int
	var body strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&body, "\n%s %s\n", k.Kind, k.Route)
		var ps []string
		for p := range grouped[k] {
			ps = append(ps, p)
		}
		sort.Strings(ps)
		for _, p := range ps {
			d := grouped[k][p]
			if len(d) > 3 {
				d = append(d[:3], fmt.Sprintf("… +%d", len(grouped[k][p])-3))
			}
			why, ok := expectedWhy(k.Route, k.Kind, p)
			if !ok {
				unexpected++
				why = "UNERWARTET"
			}
			fmt.Fprintf(&body, "  %-28s [%s] %s\n", p, why, strings.Join(d, " | "))
		}
	}
	fmt.Fprintf(&b, "Rechte-Differenz Original ↔ Branch: %d Anfragen je Server, %d Routen nicht auflösbar, %d neue Routen, %d unerwartete Abweichungen\n",
		requests, skipped, len(newRoutes), unexpected)
	b.WriteString(body.String())
	var nr []string
	for r := range newRoutes {
		nr = append(nr, r)
	}
	sort.Strings(nr)
	if len(nr) > 0 {
		fmt.Fprintf(&b, "\nNEU (nur im Branch): %s\n", strings.Join(nr, ", "))
	}
	out := b.String()
	if p := os.Getenv("RIGHTSDIFF_REPORT"); p != "" {
		os.WriteFile(p, []byte(out), 0o600)
	}
	t.Log("\n" + out)
	if unexpected > 0 {
		t.Errorf("%d unerwartete Abweichungen (Bericht oben)", unexpected)
	}
}

// mainToken baut ein Token im Format des Originals (auth.Claims bis 077):
// club_functions aus der DB, ohne Rechte-Claims.
func mainToken(t *testing.T, db *sql.DB, secret string, uid int) string {
	t.Helper()
	var role string
	db.QueryRow(`SELECT role FROM users WHERE id = ?`, uid).Scan(&role)
	fns := []string{}
	rows, err := db.Query(`SELECT DISTINCT mcf.function FROM member_club_functions mcf
		JOIN members m ON m.id = mcf.member_id WHERE m.user_id = ? ORDER BY 1`, uid)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var f string
		rows.Scan(&f)
		fns = append(fns, f)
	}
	rows.Close()
	var isParent bool
	db.QueryRow(`SELECT COUNT(*) > 0 FROM family_links WHERE parent_user_id = ?`, uid).Scan(&isParent)
	now := time.Now()
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"uid": uid, "email": "diff@test.local", "role": role, "club_functions": fns, "is_parent": isParent,
		"exp": now.Add(time.Hour).Unix(), "iat": now.Unix(),
	}).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

// branchToken: Rechte aus der Branch-DB (rights.Effective), wie Login.
func branchToken(t *testing.T, db *sql.DB, secret string, uid int) string {
	t.Helper()
	var role string
	db.QueryRow(`SELECT role FROM users WHERE id = ?`, uid).Scan(&role)
	g, err := rights.Effective(context.Background(), db, uid)
	if err != nil {
		t.Fatalf("Effective %d: %v", uid, err)
	}
	var isParent bool
	db.QueryRow(`SELECT COUNT(*) > 0 FROM family_links WHERE parent_user_id = ?`, uid).Scan(&isParent)
	tok, err := auth.IssueTestToken(secret, uid, "diff@test.local", role, g, isParent)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}
