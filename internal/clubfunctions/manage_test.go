package clubfunctions_test

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/team-stuttgart/teamwerk-oss/internal/clubfunctions"
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

type env struct {
	t   *testing.T
	db  *sql.DB
	hub *hub.EventHub
	srv *httptest.Server
}

func newEnv(t *testing.T) *env {
	t.Helper()
	db := testutil.NewDB(t)
	eh := hub.NewHub()
	h := clubfunctions.NewHandler(db, eh)
	srv := testutil.NewServer(t, func(r chi.Router) {
		r.Group(func(r chi.Router) {
			r.Use(h.RequireMaintainer)
			r.Get("/api/club-functions", h.List)
			r.Post("/api/club-functions", h.Create)
			r.Put("/api/club-functions/{id}", h.Update)
			r.Post("/api/club-functions/{id}/archive", h.Archive)
			r.Post("/api/club-functions/{id}/preview", h.Preview)
		})
	})
	return &env{t: t, db: db, hub: eh, srv: srv}
}

// user legt einen Nutzer mit Mitglied und den Funktionen an und liefert ihn
// samt Token (Rechte wie im Betrieb: Funktionsschlüssel → Seed).
func (e *env) user(role string, fns ...string) (int, string) {
	e.t.Helper()
	uid := testutil.CreateUser(e.t, e.db, role)
	mid := testutil.CreateMember(e.t, e.db, uid)
	for _, f := range fns {
		testutil.AddClubFunction(e.t, e.db, mid, f)
	}
	return uid, testutil.Token(e.t, uid, role, fns)
}

func (e *env) id(key string) int {
	e.t.Helper()
	var id int
	if err := e.db.QueryRow(`SELECT id FROM club_functions WHERE key = ?`, key).Scan(&id); err != nil {
		e.t.Fatalf("id(%s): %v", key, err)
	}
	return id
}

func (e *env) do(method, path, token string, body any) (int, map[string]any) {
	e.t.Helper()
	res := testutil.Do(e.t, e.srv, method, path, token, body)
	defer res.Body.Close()
	var out map[string]any
	json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

func (e *env) level(key, block string) string {
	e.t.Helper()
	var l string
	e.db.QueryRow(`SELECT COALESCE((SELECT level FROM club_function_permissions p JOIN club_functions f ON f.id = p.function_id
		WHERE f.key = ? AND p.block = ?), '')`, key, block).Scan(&l)
	return l
}

func TestClubFunctions_List_AdminVorstand(t *testing.T) {
	e := newEnv(t)
	_, admin := e.user("admin")
	_, vorstand := e.user("standard", "vorstand")
	for name, tok := range map[string]string{"admin": admin, "vorstand": vorstand} {
		code, body := e.do(http.MethodGet, "/api/club-functions", tok, nil)
		if code != http.StatusOK {
			t.Fatalf("%s: %d", name, code)
		}
		fns := body["functions"].([]any)
		if len(fns) != 7 || len(body["blocks"].([]any)) != 20 {
			t.Errorf("%s: %d Funktionen, %d Blöcke", name, len(fns), len(body["blocks"].([]any)))
		}
		for _, raw := range body["blocks"].([]any) {
			b := raw.(map[string]any)
			if items, _ := b["write_items"].([]any); b["description"] == "" || len(items) == 0 {
				t.Errorf("%s: Block %v ohne Erklärung", name, b["block"])
			}
		}
		for _, raw := range fns {
			f := raw.(map[string]any)
			own := f["own"].(bool)
			if f["key"] == "vorstand" && name == "vorstand" && !own {
				t.Error("vorstand: eigene Funktion nicht als own markiert")
			}
			for _, prop := range []string{"scope", "extern_allowed", "leadership_group", "chat_visible_default", "is_player", "is_system"} {
				if _, ok := f[prop]; !ok {
					t.Errorf("%s fehlt Eigenschaft %s", f["key"], prop)
				}
			}
		}
	}
}

func TestClubFunctions_List_Trainer403(t *testing.T) {
	e := newEnv(t)
	_, trainer := e.user("standard", "trainer")
	if code, _ := e.do(http.MethodGet, "/api/club-functions", trainer, nil); code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", code)
	}
	if code, _ := e.do(http.MethodPost, "/api/club-functions", trainer, map[string]any{"label": "Jugendleitung"}); code != http.StatusForbidden {
		t.Fatalf("Anlegen durch Trainer: expected 403, got %d", code)
	}
}

func TestClubFunctions_Create(t *testing.T) {
	e := newEnv(t)
	_, admin := e.user("admin")
	sub := e.hub.Subscribe()
	defer e.hub.Unsubscribe(sub)

	code, f := e.do(http.MethodPost, "/api/club-functions", admin, map[string]any{
		"label": "Jugendleitung", "permissions": map[string]string{"mitglieder": "read"},
	})
	if code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", code)
	}
	if f["key"] != "jugendleitung" || f["scope"] != "verein" || f["is_system"] != false {
		t.Errorf("angelegt: %v", f)
	}
	if e.level("jugendleitung", "mitglieder") != "read" {
		t.Error("mitglieder: read nicht gespeichert")
	}
	select {
	case ev := <-sub:
		if ev != "club-functions" {
			t.Errorf("Broadcast %q, erwartet club-functions", ev)
		}
	case <-time.After(time.Second):
		t.Error("kein Broadcast club-functions")
	}
	// Gleiches Label noch einmal: Schlüssel mit Suffix.
	if _, f2 := e.do(http.MethodPost, "/api/club-functions", admin, map[string]any{"label": "Jugend-Leitung"}); f2["key"] != "jugend_leitung" {
		t.Errorf("Schlüssel aus Jugend-Leitung: %v", f2["key"])
	}
	if _, f3 := e.do(http.MethodPost, "/api/club-functions", admin, map[string]any{"label": "Jugendleitung"}); f3["key"] != "jugendleitung-2" {
		t.Errorf("Kollision: Schlüssel %v, erwartet jugendleitung-2", f3["key"])
	}
}

func TestClubFunctions_KeyReserved400(t *testing.T) {
	e := newEnv(t)
	_, admin := e.user("admin")
	for _, label := range []string{"Elternteil", "Eltern", "Admin"} {
		code, body := e.do(http.MethodPost, "/api/club-functions", admin, map[string]any{"label": label})
		if code != http.StatusBadRequest || body["error"] != "key_reserved" {
			t.Errorf("%s: %d %v", label, code, body)
		}
	}
}

func TestClubFunctions_LesestufeAufSchalter400(t *testing.T) {
	e := newEnv(t)
	_, admin := e.user("admin")
	code, body := e.do(http.MethodPost, "/api/club-functions", admin, map[string]any{
		"label": "Import", "permissions": map[string]string{"spielplan_import": "read"},
	})
	if code != http.StatusBadRequest || body["error"] != "invalid_level" {
		t.Errorf("read auf Schalter: %d %v", code, body)
	}
	code, body = e.do(http.MethodPut, fmt.Sprintf("/api/club-functions/%d", e.id("medien")), admin, map[string]any{
		"permissions": map[string]string{"gibtsnicht": "write"},
	})
	if code != http.StatusBadRequest || body["error"] != "unknown_block" {
		t.Errorf("unbekannter Block: %d %v", code, body)
	}
}

func TestClubFunctions_VorstandSensiblerBlock403(t *testing.T) {
	e := newEnv(t)
	_, vorstand := e.user("standard", "vorstand")
	code, _ := e.do(http.MethodPut, fmt.Sprintf("/api/club-functions/%d", e.id("medien")), vorstand, map[string]any{
		"permissions": map[string]string{"spielberichte": "write", "finanzen": "read"},
	})
	if code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", code)
	}
	if e.level("medien", "finanzen") != "" {
		t.Error("finanzen wurde trotz 403 gespeichert")
	}
	// Anlegen mit sensiblem Block ebenso.
	if code, _ := e.do(http.MethodPost, "/api/club-functions", vorstand, map[string]any{
		"label": "Kasse2", "permissions": map[string]string{"mitglieder": "write"},
	}); code != http.StatusForbidden {
		t.Errorf("Anlegen mit mitglieder: write durch Vorstand: %d", code)
	}
}

func TestClubFunctions_VorstandEigeneFunktion403(t *testing.T) {
	e := newEnv(t)
	_, vorstand := e.user("standard", "vorstand")
	if code, _ := e.do(http.MethodPut, fmt.Sprintf("/api/club-functions/%d", e.id("vorstand")), vorstand, map[string]any{
		"label": "Präsidium",
	}); code != http.StatusForbidden {
		t.Fatalf("eigene Funktion: expected 403, got %d", code)
	}
	// Funktion erst nach Token-Ausstellung erhalten: maßgeblich ist die DB.
	uid, tok := e.user("standard", "vorstand")
	var mid int
	e.db.QueryRow(`SELECT id FROM members WHERE user_id = ?`, uid).Scan(&mid)
	testutil.AddClubFunction(t, e.db, mid, "medien")
	if code, _ := e.do(http.MethodPut, fmt.Sprintf("/api/club-functions/%d", e.id("medien")), tok, map[string]any{
		"label": "Presse",
	}); code != http.StatusForbidden {
		t.Errorf("nach Token erhaltene Funktion: expected 403, got %d", code)
	}
	if code, _ := e.do(http.MethodPost, fmt.Sprintf("/api/club-functions/%d/archive", e.id("medien")), tok, nil); code != http.StatusForbidden {
		t.Errorf("eigene Funktion archivieren: expected 403, got %d", code)
	}
}

func TestClubFunctions_VorstandEigenschaft403(t *testing.T) {
	e := newEnv(t)
	_, vorstand := e.user("standard", "vorstand")
	for _, body := range []map[string]any{
		{"scope": "mannschaft"}, {"leadership_group": true}, {"extern_allowed": false}, {"is_player": true},
	} {
		if code, _ := e.do(http.MethodPut, fmt.Sprintf("/api/club-functions/%d", e.id("medien")), vorstand, body); code != http.StatusForbidden {
			t.Errorf("%v: expected 403, got %d", body, code)
		}
	}
}

func TestClubFunctions_VorstandNichtSensibel200(t *testing.T) {
	e := newEnv(t)
	_, vorstand := e.user("standard", "vorstand")
	code, f := e.do(http.MethodPut, fmt.Sprintf("/api/club-functions/%d", e.id("medien")), vorstand, map[string]any{
		"label": "Presse", "description": "Spielberichte",
		"permissions": map[string]string{"spielberichte": "write", "kader": "read"},
	})
	if code != http.StatusOK {
		t.Fatalf("expected 200, got %d", code)
	}
	if f["key"] != "medien" || f["label"] != "Presse" {
		t.Errorf("Umbenennen ändert den Schlüssel: %v", f)
	}
	if e.level("medien", "kader") != "read" {
		t.Error("kader: read nicht gespeichert")
	}
	// mitglieder lesen ist nicht sensibel, nur schreiben.
	if code, _ := e.do(http.MethodPut, fmt.Sprintf("/api/club-functions/%d", e.id("medien")), vorstand, map[string]any{
		"permissions": map[string]string{"spielberichte": "write", "mitglieder": "read"},
	}); code != http.StatusOK {
		t.Errorf("mitglieder: read durch Vorstand: %d", code)
	}
}

func TestClubFunctions_AdminSensibel200(t *testing.T) {
	e := newEnv(t)
	_, admin := e.user("admin")
	holder, _ := e.user("standard", "medien")
	userSub := e.hub.SubscribeUser(holder)
	defer e.hub.UnsubscribeUser(holder, userSub)

	code, _ := e.do(http.MethodPut, fmt.Sprintf("/api/club-functions/%d", e.id("medien")), admin, map[string]any{
		"permissions": map[string]string{"spielberichte": "write", "finanzen": "write"},
	})
	if code != http.StatusOK {
		t.Fatalf("expected 200, got %d", code)
	}
	if e.level("medien", "finanzen") != "write" {
		t.Error("finanzen: write nicht gespeichert")
	}
	// Der Nutzer-Kanal trägt auch die globalen Broadcasts (club-functions).
	deadline := time.After(time.Second)
	for got := false; !got; {
		select {
		case ev := <-userSub:
			got = ev == "permissions-changed"
		case <-deadline:
			t.Fatal("Träger bekam kein permissions-changed")
		}
	}
}

func TestClubFunctions_TrainerGeltungsbereich409(t *testing.T) {
	e := newEnv(t)
	_, admin := e.user("admin")
	code, body := e.do(http.MethodPut, fmt.Sprintf("/api/club-functions/%d", e.id("trainer")), admin, map[string]any{"scope": "verein"})
	if code != http.StatusConflict || body["error"] != "system_function" {
		t.Errorf("Geltungsbereich trainer: %d %v", code, body)
	}
	// Rechte der Systemfunktion bleiben änderbar.
	if code, _ := e.do(http.MethodPut, fmt.Sprintf("/api/club-functions/%d", e.id("trainer")), admin, map[string]any{
		"permissions": map[string]string{"spielbetrieb": "write", "kader": "write", "training": "write",
			"dienste": "write", "videos": "write", "mitteilungen": "write", "termine_still": "write"},
	}); code != http.StatusOK {
		t.Errorf("Rechte des Trainers ändern: %d", code)
	}
}

func TestClubFunctions_SystemFunktion409(t *testing.T) {
	e := newEnv(t)
	_, admin := e.user("admin")
	for _, key := range []string{"spieler", "trainer"} {
		if code, _ := e.do(http.MethodPost, fmt.Sprintf("/api/club-functions/%d/archive", e.id(key)), admin, nil); code != http.StatusConflict {
			t.Errorf("%s archivieren: expected 409, got %d", key, code)
		}
	}
}

func TestClubFunctions_Archiviert_VerleihtNichts(t *testing.T) {
	e := newEnv(t)
	_, admin := e.user("admin")
	holder, _ := e.user("standard", "kassierer")
	if code, _ := e.do(http.MethodPost, fmt.Sprintf("/api/club-functions/%d/archive", e.id("kassierer")), admin, nil); code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", code)
	}
	g, err := rights.Effective(t.Context(), e.db, holder)
	if err != nil {
		t.Fatal(err)
	}
	if g.Can(rights.Finanzen, rights.Read) {
		t.Error("archivierter kassierer verleiht noch finanzen")
	}
	var n int
	e.db.QueryRow(`SELECT COUNT(*) FROM member_club_functions WHERE function = 'kassierer'`).Scan(&n)
	if n != 1 {
		t.Error("Archivieren darf die Zuweisung nicht löschen")
	}
}

func TestClubFunctions_Preview_ListetVerlierer(t *testing.T) {
	e := newEnv(t)
	_, admin := e.user("admin")
	a, _ := e.user("standard", "sportliche_leitung")
	b, _ := e.user("standard", "sportliche_leitung")
	keeps, _ := e.user("standard", "sportliche_leitung", "vorstand")

	res := testutil.Do(t, e.srv, http.MethodPost, fmt.Sprintf("/api/club-functions/%d/preview", e.id("sportliche_leitung")), admin,
		map[string]any{"permissions": map[string]string{"vereinsdaten": "read", "spielbetrieb": "write", "training": "write",
			"dienste": "write", "videos": "write", "mitteilungen": "write", "chat_gruppen": "write", "spielerentwicklung": "write"}})
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", res.StatusCode)
	}
	var out []struct {
		UserID int `json:"user_id"`
		Lost   []struct {
			Block, Level, Scope string
		} `json:"lost"`
	}
	json.NewDecoder(res.Body).Decode(&out)
	var ids []int
	for _, x := range out {
		ids = append(ids, x.UserID)
		if len(x.Lost) != 1 || x.Lost[0].Block != "kader" || x.Lost[0].Level != "write" {
			t.Errorf("Nutzer %d verliert %v, erwartet kader: write", x.UserID, x.Lost)
		}
	}
	if !slices.Contains(ids, a) || !slices.Contains(ids, b) || slices.Contains(ids, keeps) {
		t.Errorf("Verlierer %v, erwartet %d und %d, nicht %d (behält kader über vorstand)", ids, a, b, keeps)
	}
	if e.level("sportliche_leitung", "kader") != "write" {
		t.Error("Vorschau hat die DB geändert")
	}
}

// TestClubFunctions_VorstandChatGruppen200: chat_gruppen ist nicht sensibel —
// der Vorstand gibt und entzieht es an einer fremden Funktion; die Lesestufe
// gibt es nicht (Change chat-gruppen-block).
func TestClubFunctions_VorstandChatGruppen200(t *testing.T) {
	e := newEnv(t)
	_, vorstand := e.user("standard", "vorstand")
	path := fmt.Sprintf("/api/club-functions/%d", e.id("medien"))
	if code, _ := e.do(http.MethodPut, path, vorstand, map[string]any{
		"permissions": map[string]string{"spielberichte": "write", "chat_gruppen": "write"},
	}); code != http.StatusOK {
		t.Fatalf("chat_gruppen geben: expected 200, got %d", code)
	}
	if e.level("medien", "chat_gruppen") != "write" {
		t.Error("chat_gruppen: write nicht gespeichert")
	}
	if code, _ := e.do(http.MethodPut, path, vorstand, map[string]any{
		"permissions": map[string]string{"spielberichte": "write"},
	}); code != http.StatusOK {
		t.Fatalf("chat_gruppen entziehen: expected 200, got %d", code)
	}
	if e.level("medien", "chat_gruppen") != "" {
		t.Error("chat_gruppen nach Entzug noch vorhanden")
	}
	if code, body := e.do(http.MethodPut, path, vorstand, map[string]any{
		"permissions": map[string]string{"spielberichte": "write", "chat_gruppen": "read"},
	}); code != http.StatusBadRequest || body["error"] != "invalid_level" {
		t.Errorf("chat_gruppen: read: %d %v", code, body)
	}
}

// TestClubFunctions_LesestufeNutzerSpielberichte400: beide Blöcke sind seit
// rechte-katalog-bereinigen Schalter.
func TestClubFunctions_LesestufeNutzerSpielberichte400(t *testing.T) {
	e := newEnv(t)
	_, admin := e.user("admin")
	for _, block := range []string{"nutzer", "spielberichte"} {
		code, body := e.do(http.MethodPut, fmt.Sprintf("/api/club-functions/%d", e.id("medien")), admin, map[string]any{
			"permissions": map[string]string{block: "read"},
		})
		if code != http.StatusBadRequest || body["error"] != "invalid_level" {
			t.Errorf("%s: read: %d %v", block, code, body)
		}
	}
}

// Die Kinderschutz-Pflicht ist eine Eigenschaft: admin setzt sie, die
// Pflegefunktion ohne admin nicht (Change kinderschutz-nachweise).
func TestClubFunctions_KinderschutzPflicht(t *testing.T) {
	e := newEnv(t)
	_, admin := e.user("admin")
	_, vorstand := e.user("standard", "vorstand")
	path := fmt.Sprintf("/api/club-functions/%d", e.id("medien"))
	if code, _ := e.do(http.MethodPut, path, vorstand, map[string]any{"child_protection_required": true}); code != http.StatusForbidden {
		t.Fatalf("vorstand: %d, erwartet 403", code)
	}
	code, f := e.do(http.MethodPut, path, admin, map[string]any{"child_protection_required": true})
	if code != http.StatusOK {
		t.Fatalf("admin: %d", code)
	}
	if f["child_protection_required"] != true {
		t.Errorf("Antwort ohne gesetzte Eigenschaft: %v", f["child_protection_required"])
	}
	var v int
	if err := e.db.QueryRow(`SELECT child_protection_required FROM club_functions WHERE key = 'medien'`).Scan(&v); err != nil || v != 1 {
		t.Errorf("DB: %d, %v", v, err)
	}
}
