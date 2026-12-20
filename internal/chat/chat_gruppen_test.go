package chat_test

import (
	"database/sql"
	"net/http"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/team-stuttgart/teamwerk-oss/internal/chat"
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// Change chat-gruppen-block: `mitteilungen` (vereinsweit) gibt Senden und
// Kontakt zu jedem Nutzer, aber keine fremden Mannschafts-Chats; die stecken
// in `chat_gruppen`, das seinerseits Kontakt mitbringt.

type cgFixture struct {
	db      *sql.DB
	teamID  int
	groupID int
	spieler int // Spieler von Team A
	caller  int // Träger der Testfunktion, ohne Team
}

// setupChatGruppen legt Team A (aktive Saison) mit einem Spieler, eine
// Übungsgruppe mit einem Mitglied und einen teamlosen Nutzer an, der genau
// eine vereinsweite Funktion mit den übergebenen Blöcken trägt.
func setupChatGruppen(t *testing.T, blocks ...string) (*cgFixture, *chi.Mux) {
	t.Helper()
	db := testutil.NewDB(t)
	season := testutil.CreateSeason(t, db, "2025/26")
	teamID := testutil.CreateTeam(t, db, "Team A")
	kaderID := testutil.CreateKader(t, db, teamID, season)
	spieler := testutil.CreateUser(t, db, "standard")
	testutil.AddKaderMember(t, db, kaderID, testutil.CreateMember(t, db, spieler))

	groupID := testutil.CreatePracticeGroup(t, db, season, "Torwarttraining")
	testutil.AddKaderMember(t, db, groupID, testutil.CreateMember(t, db, testutil.CreateUser(t, db, "standard")))

	res, err := db.Exec(`INSERT INTO club_functions (key, label, scope, extern_allowed) VALUES ('foerderverein', 'Vorstand Förderverein', 'verein', 1)`)
	if err != nil {
		t.Fatalf("Funktion anlegen: %v", err)
	}
	fid, _ := res.LastInsertId()
	for _, b := range blocks {
		if _, err := db.Exec(`INSERT INTO club_function_permissions (function_id, block, level) VALUES (?, ?, 'write')`, fid, b); err != nil {
			t.Fatalf("Block %s: %v", b, err)
		}
	}
	caller := testutil.CreateUser(t, db, "standard")
	testutil.AddClubFunction(t, db, testutil.CreateMember(t, db, caller), "foerderverein")

	h := chat.NewHandler(db, hub.NewHub(), testutil.TestConfig())
	r := chi.NewRouter()
	r.Get("/api/chat/users", h.Users)
	r.Post("/api/chat/conversations", h.CreateConversation)
	r.Get("/api/chat/team-groups", h.ListTeamGroups)
	r.Get("/api/chat/team-groups/{teamId}/{kind}/members", h.ResolveTeamGroup)
	r.Get("/api/chat/practice-groups/{id}/{kind}/members", h.ResolvePracticeGroup)
	r.Get("/api/chat/broadcast-targets", h.ListBroadcastTargets)
	return &cgFixture{db: db, teamID: teamID, groupID: groupID, spieler: spieler, caller: caller}, r
}

func cgGet(t *testing.T, mux *chi.Mux, path, token string) *http.Response {
	t.Helper()
	srv := testutil.NewServer(t, func(r chi.Router) { r.Mount("/", mux) })
	return testutil.Get(t, srv, path, token)
}

func cgPost(t *testing.T, mux *chi.Mux, path, token string, body any) *http.Response {
	t.Helper()
	srv := testutil.NewServer(t, func(r chi.Router) { r.Mount("/", mux) })
	return testutil.Post(t, srv, path, token, body)
}

func TestNurMitteilungen_SiehtKeineFremdenGruppen(t *testing.T) {
	f, mux := setupChatGruppen(t, "mitteilungen")
	tok := testutil.DBToken(t, f.db, f.caller)

	groups := decodeJSON[[]chat.TeamGroup](t, cgGet(t, mux, "/api/chat/team-groups", tok))
	if len(groups) != 0 {
		t.Errorf("nur mitteilungen sieht fremde Gruppen: %+v", groups)
	}
	for _, path := range []string{
		"/api/chat/team-groups/" + itoa(f.teamID) + "/spieler/members",
		"/api/chat/practice-groups/" + itoa(f.groupID) + "/spieler/members",
	} {
		res := cgGet(t, mux, path, tok)
		res.Body.Close()
		if res.StatusCode != http.StatusForbidden {
			t.Errorf("%s: Status %d, erwartet 403", path, res.StatusCode)
		}
	}
}

func TestNurMitteilungen_FindetUndSchreibtJedenNutzer(t *testing.T) {
	f, mux := setupChatGruppen(t, "mitteilungen")
	tok := testutil.DBToken(t, f.db, f.caller)

	users := decodeJSON[[]struct{ ID int }](t, cgGet(t, mux, "/api/chat/users", tok))
	found := false
	for _, u := range users {
		found = found || u.ID == f.spieler
	}
	if !found {
		t.Errorf("Spieler von Team A fehlt in der Nutzersuche: %+v", users)
	}

	res := cgPost(t, mux, "/api/chat/conversations", tok, map[string]any{"type": "direct", "userId": f.spieler})
	res.Body.Close()
	if res.StatusCode != http.StatusCreated && res.StatusCode != http.StatusOK {
		t.Errorf("Direktnachricht an teamfremden Spieler: Status %d, erwartet 201/200", res.StatusCode)
	}

	targets := decodeJSON[[]chat.AllowedTarget](t, cgGet(t, mux, "/api/chat/broadcast-targets", tok))
	hasUsers := false
	for _, tg := range targets {
		hasUsers = hasUsers || tg.Kind == chat.TargetUsers
	}
	if !hasUsers {
		t.Errorf("Ziel „Alle Nutzer“ fehlt: %+v", targets)
	}
}

func TestNurChatGruppen_SiehtAlleGruppenUndLegtGruppeAn(t *testing.T) {
	f, mux := setupChatGruppen(t, "chat_gruppen")
	tok := testutil.DBToken(t, f.db, f.caller)

	groups := decodeJSON[[]chat.TeamGroup](t, cgGet(t, mux, "/api/chat/team-groups", tok))
	var team, practice bool
	for _, g := range groups {
		team = team || (g.GroupType == "team" && g.TeamID == f.teamID)
		practice = practice || (g.GroupType == "practice" && g.TeamID == f.groupID)
	}
	if !team || !practice {
		t.Errorf("chat_gruppen sieht nicht alle Gruppen (Team %v, Übungsgruppe %v): %+v", team, practice, groups)
	}

	res := cgGet(t, mux, "/api/chat/practice-groups/"+itoa(f.groupID)+"/spieler/members", tok)
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Errorf("fremde Übungsgruppe auflösen: Status %d, erwartet 200", res.StatusCode)
	}

	members := decodeJSON[[]struct{ ID int }](t,
		cgGet(t, mux, "/api/chat/team-groups/"+itoa(f.teamID)+"/spieler/members", tok))
	ids := []int{}
	for _, m := range members {
		ids = append(ids, m.ID)
	}
	if len(ids) == 0 {
		t.Fatal("Spieler-Gruppe von Team A leer aufgelöst")
	}
	res = cgPost(t, mux, "/api/chat/conversations", tok, map[string]any{"type": "group", "name": "Team A", "memberIds": ids})
	res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		t.Errorf("Gruppe aus fremder Kader-Gruppe: Status %d, erwartet 201", res.StatusCode)
	}
}

func TestNurChatGruppen_KeineMitteilungsZiele(t *testing.T) {
	f, mux := setupChatGruppen(t, "chat_gruppen")
	res := cgGet(t, mux, "/api/chat/broadcast-targets", testutil.DBToken(t, f.db, f.caller))
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Errorf("broadcast-targets ohne mitteilungen: Status %d, erwartet 403", res.StatusCode)
	}
}

func TestOhneBeideBloecke_KeinTeamfremderKontakt(t *testing.T) {
	f, mux := setupChatGruppen(t)
	res := cgPost(t, mux, "/api/chat/conversations", testutil.DBToken(t, f.db, f.caller),
		map[string]any{"type": "direct", "userId": f.spieler})
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Errorf("Direktnachricht ohne Reichweite: Status %d, erwartet 403", res.StatusCode)
	}
}
