package members_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
	"github.com/team-stuttgart/teamwerk-oss/internal/members"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

func memberBody(fns ...string) map[string]any {
	return map[string]any{
		"first_name": "Max", "last_name": "Mustermann", "status": "aktiv",
		"join_date": "2026-01-01", "club_functions": fns,
	}
}

// TestMemberUpdate_VorstandEigeneFunktion403: ein Vorstand ändert die
// Funktionen seines eigenen Mitglieds nicht — weder hinzufügen noch entfernen
// (E6b); bei 403 bleiben auch die übrigen Felder unverändert.
func TestMemberUpdate_VorstandEigeneFunktion403(t *testing.T) {
	db := testutil.NewDB(t)
	uid := testutil.CreateUser(t, db, "standard")
	mid := testutil.CreateMember(t, db, uid)
	testutil.AddClubFunction(t, db, mid, "vorstand")
	tok := testutil.Token(t, uid, "standard", []string{"vorstand"})
	srv := newMembersServer(t, db)
	var before string
	db.QueryRow(`SELECT first_name FROM members WHERE id = ?`, mid).Scan(&before)

	for name, fns := range map[string][]string{
		"hinzufügen": {"vorstand", "kassierer"},
		"entfernen":  {},
	} {
		res := testutil.Do(t, srv, http.MethodPut, fmt.Sprintf("/api/members/%d", mid), tok, memberBody(fns...))
		res.Body.Close()
		if res.StatusCode != http.StatusForbidden {
			t.Errorf("%s: expected 403, got %d", name, res.StatusCode)
		}
	}
	var n int
	db.QueryRow(`SELECT COUNT(*) FROM member_club_functions WHERE member_id = ?`, mid).Scan(&n)
	var after string
	db.QueryRow(`SELECT first_name FROM members WHERE id = ?`, mid).Scan(&after)
	if n != 1 || after != before {
		t.Errorf("nach 403 verändert: %d Funktionen, Vorname %q → %q", n, before, after)
	}
	// Unveränderte Funktionen: das eigene Mitglied bleibt sonst bearbeitbar.
	res := testutil.Do(t, srv, http.MethodPut, fmt.Sprintf("/api/members/%d", mid), tok, memberBody("vorstand"))
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Errorf("eigene Daten ohne Funktionsänderung: expected 204, got %d", res.StatusCode)
	}
}

// TestMemberUpdate_VorstandKassiererZuweisen204: einem anderen Mitglied darf
// der Vorstand auch sensible Funktionen zuweisen (E6a); dessen Sitzung
// bekommt permissions-changed.
func TestMemberUpdate_VorstandKassiererZuweisen204(t *testing.T) {
	db := testutil.NewDB(t)
	eh := hub.NewHub()
	h := members.NewHandler(db, eh)
	srv := testutil.NewServer(t, func(r chi.Router) { r.Put("/api/members/{id}", h.Update) })
	vorstand := testutil.CreateUser(t, db, "standard")
	testutil.AddClubFunction(t, db, testutil.CreateMember(t, db, vorstand), "vorstand")
	other := testutil.CreateUser(t, db, "standard")
	otherMember := testutil.CreateMember(t, db, other)
	sub := eh.SubscribeUser(other)
	defer eh.UnsubscribeUser(other, sub)

	res := testutil.Do(t, srv, http.MethodPut, fmt.Sprintf("/api/members/%d", otherMember),
		testutil.Token(t, vorstand, "standard", []string{"vorstand"}), memberBody("kassierer"))
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", res.StatusCode)
	}
	var n int
	db.QueryRow(`SELECT COUNT(*) FROM member_club_functions WHERE member_id = ? AND function = 'kassierer'`, otherMember).Scan(&n)
	if n != 1 {
		t.Error("kassierer nicht zugewiesen")
	}
	deadline := time.After(time.Second)
	for got := false; !got; {
		select {
		case ev := <-sub:
			got = ev == "permissions-changed"
		case <-deadline:
			t.Fatal("betroffenes Mitglied bekam kein permissions-changed")
		}
	}
}

// TestMemberUpdate_AdminSelbst204: die System-Rolle admin darf die eigenen
// Funktionen ändern.
func TestMemberUpdate_AdminSelbst204(t *testing.T) {
	db := testutil.NewDB(t)
	uid := testutil.CreateUser(t, db, "admin")
	mid := testutil.CreateMember(t, db, uid)
	srv := newMembersServer(t, db)
	res := testutil.Do(t, srv, http.MethodPut, fmt.Sprintf("/api/members/%d", mid),
		testutil.Token(t, uid, "admin", nil), memberBody("vorstand"))
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", res.StatusCode)
	}
}

// TestLinkUser_VorstandEigenesKonto403: ohne admin verknüpft niemand das
// eigene Konto mit einem Mitglied, das Funktionen trägt, und löst es auch
// nicht (E6b); ein fremdes Konto zu verknüpfen bleibt erlaubt.
func TestLinkUser_VorstandEigenesKonto403(t *testing.T) {
	db := testutil.NewDB(t)
	vorstand := testutil.CreateUser(t, db, "standard")
	testutil.AddClubFunction(t, db, testutil.CreateMember(t, db, vorstand), "vorstand")
	tok := testutil.Token(t, vorstand, "standard", []string{"vorstand"})
	srv := newMembersServer(t, db)

	kasse := testutil.CreateMember(t, db, 0)
	testutil.AddClubFunction(t, db, kasse, "kassierer")
	link := func(memberID int, userID any) int {
		res := testutil.Do(t, srv, http.MethodPut, fmt.Sprintf("/api/members/%d/user", memberID), tok, map[string]any{"user_id": userID})
		res.Body.Close()
		return res.StatusCode
	}
	if code := link(kasse, vorstand); code != http.StatusForbidden {
		t.Errorf("eigenes Konto mit kassierer verknüpfen: expected 403, got %d", code)
	}
	var linked *int
	db.QueryRow(`SELECT user_id FROM members WHERE id = ?`, kasse).Scan(&linked)
	if linked != nil {
		t.Errorf("trotz 403 verknüpft: %v", *linked)
	}
	other := testutil.CreateUser(t, db, "standard")
	if code := link(kasse, other); code != http.StatusNoContent {
		t.Errorf("fremdes Konto verknüpfen: expected 204, got %d", code)
	}
	// Eigenes Mitglied (mit Funktion vorstand) lösen.
	var own int
	db.QueryRow(`SELECT id FROM members WHERE user_id = ?`, vorstand).Scan(&own)
	if code := link(own, nil); code != http.StatusForbidden {
		t.Errorf("eigenes Konto lösen: expected 403, got %d", code)
	}
	// Mitglied ohne Funktionen: kein Pflegerecht berührt.
	plain := testutil.CreateMember(t, db, 0)
	if code := link(plain, vorstand); code != http.StatusNoContent {
		t.Errorf("Mitglied ohne Funktionen: expected 204, got %d", code)
	}
}

// TestLinkUserUndUpdate_NichtKanonischeID400: eine ID wie "5.0" träfe im
// UPDATE per SQLite-Typaffinität Mitglied 5, die Prüfung auf eigene Funktionen
// aber nicht — deshalb 400 statt stiller Umgehung.
func TestLinkUserUndUpdate_NichtKanonischeID400(t *testing.T) {
	db := testutil.NewDB(t)
	vorstand := testutil.CreateUser(t, db, "standard")
	testutil.AddClubFunction(t, db, testutil.CreateMember(t, db, vorstand), "vorstand")
	tok := testutil.Token(t, vorstand, "standard", []string{"vorstand"})
	srv := newMembersServer(t, db)
	kasse := testutil.CreateMember(t, db, 0)
	testutil.AddClubFunction(t, db, kasse, "kassierer")

	for _, c := range []struct {
		path string
		body any
	}{
		{fmt.Sprintf("/api/members/%d.0/user", kasse), map[string]any{"user_id": vorstand}},
		{fmt.Sprintf("/api/members/%d.0", kasse), memberBody("kassierer")},
	} {
		res := testutil.Do(t, srv, http.MethodPut, c.path, tok, c.body)
		res.Body.Close()
		if res.StatusCode != http.StatusBadRequest {
			t.Errorf("%s: expected 400, got %d", c.path, res.StatusCode)
		}
	}
	var linked *int
	db.QueryRow(`SELECT user_id FROM members WHERE id = ?`, kasse).Scan(&linked)
	if linked != nil {
		t.Errorf("über nicht kanonische ID verknüpft: %v", *linked)
	}
}

// TestMemberUpdate_EntzogeneMannschaftsfunktionLoestZuordnung: wer eine
// (nicht System-)Mannschaftsfunktion verliert, verliert auch deren
// Kader-Zuordnungen; die Trainer-Eintragung bleibt wie bisher.
func TestMemberUpdate_EntzogeneMannschaftsfunktionLoestZuordnung(t *testing.T) {
	db := testutil.NewDB(t)
	season := testutil.CreateSeason(t, db, "2025/26")
	kader := testutil.CreateKader(t, db, testutil.CreateTeam(t, db, "Team"), season)
	testutil.CreateTeamFunction(t, db, "teammanager", map[string]string{"training": "read"})
	mid := testutil.CreateMember(t, db, testutil.CreateUser(t, db, "standard"))
	testutil.AddClubFunction(t, db, mid, "teammanager")
	testutil.AddClubFunction(t, db, mid, "trainer")
	testutil.AddKaderStaff(t, db, kader, mid, "teammanager")
	testutil.AddKaderTrainer(t, db, kader, mid)
	vorstand := testutil.CreateUser(t, db, "standard")
	srv := newMembersServer(t, db)

	res := testutil.Do(t, srv, http.MethodPut, fmt.Sprintf("/api/members/%d", mid),
		testutil.Token(t, vorstand, "standard", []string{"vorstand"}), memberBody())
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", res.StatusCode)
	}
	var tm, tr int
	db.QueryRow(`SELECT COUNT(*) FROM kader_staff WHERE member_id = ? AND function_key = 'teammanager'`, mid).Scan(&tm)
	db.QueryRow(`SELECT COUNT(*) FROM kader_trainers WHERE member_id = ?`, mid).Scan(&tr)
	if tm != 0 {
		t.Error("Teammanager-Zuordnung blieb nach Entzug der Funktion stehen")
	}
	if tr != 1 {
		t.Error("Trainer-Eintragung darf beim Entzug der Funktion bleiben")
	}
}
