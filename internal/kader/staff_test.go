package kader_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil/prodserver"
)

// TestKaderStaff_ZuordnenUndLesen: der Trainer des Kaders ordnet ein Mitglied
// als Teammanager zu; GET liefert die Zuordnung mit Label, ohne Trainer.
func TestKaderStaff_ZuordnenUndLesen(t *testing.T) {
	db := testutil.NewDB(t)
	season := testutil.CreateSeason(t, db, "2025/26")
	kader := testutil.CreateKader(t, db, testutil.CreateTeam(t, db, "Team A"), season)
	testutil.CreateTeamFunction(t, db, "teammanager", map[string]string{"training": "read"})
	trainer := testutil.CreateUser(t, db, "standard")
	tm := testutil.CreateMember(t, db, trainer)
	testutil.AddClubFunction(t, db, tm, "trainer")
	testutil.AddKaderTrainer(t, db, kader, tm)
	target := testutil.CreateMember(t, db, testutil.CreateUser(t, db, "standard"))
	srv := prodserver.New(t, db)
	tok := testutil.DBToken(t, db, trainer)

	res := testutil.Do(t, srv, http.MethodPut, fmt.Sprintf("/api/kader/%d", kader), tok,
		map[string]any{"staff_add": []map[string]any{{"member_id": target, "function": "teammanager"}}})
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("Zuordnen: expected 204, got %d", res.StatusCode)
	}
	res = testutil.Get(t, srv, fmt.Sprintf("/api/kader/%d", kader), tok)
	defer res.Body.Close()
	var body struct {
		Staff []struct {
			ID       int    `json:"id"`
			Function string `json:"function"`
			Label    string `json:"label"`
		} `json:"staff"`
		Trainers []struct {
			ID int `json:"id"`
		} `json:"trainers"`
	}
	json.NewDecoder(res.Body).Decode(&body)
	if len(body.Staff) != 1 || body.Staff[0].ID != target || body.Staff[0].Function != "teammanager" || body.Staff[0].Label != "teammanager" {
		t.Errorf("staff = %+v", body.Staff)
	}
	if len(body.Trainers) != 1 {
		t.Errorf("trainers = %+v (Trainer bleiben getrennt)", body.Trainers)
	}

	res = testutil.Do(t, srv, http.MethodPut, fmt.Sprintf("/api/kader/%d", kader), tok,
		map[string]any{"staff_remove": []map[string]any{{"member_id": target, "function": "teammanager"}}})
	res.Body.Close()
	var n int
	db.QueryRow(`SELECT COUNT(*) FROM kader_staff WHERE member_id = ?`, target).Scan(&n)
	if res.StatusCode != http.StatusNoContent || n != 0 {
		t.Errorf("Lösen: %d, verbleibende Zuordnungen %d", res.StatusCode, n)
	}
}

// TestKaderStaff_Regeln: fremder Kader 403, eigene Person 403, Systemfunktion
// und unbekannte Funktion 400.
func TestKaderStaff_Regeln(t *testing.T) {
	db := testutil.NewDB(t)
	season := testutil.CreateSeason(t, db, "2025/26")
	kaderA := testutil.CreateKader(t, db, testutil.CreateTeam(t, db, "Team A"), season)
	kaderB := testutil.CreateKader(t, db, testutil.CreateTeam(t, db, "Team B"), season)
	testutil.CreateTeamFunction(t, db, "teammanager", map[string]string{"training": "read"})
	trainer := testutil.CreateUser(t, db, "standard")
	tm := testutil.CreateMember(t, db, trainer)
	testutil.AddClubFunction(t, db, tm, "trainer")
	testutil.AddKaderTrainer(t, db, kaderA, tm)
	target := testutil.CreateMember(t, db, testutil.CreateUser(t, db, "standard"))
	srv := prodserver.New(t, db)
	tok := testutil.DBToken(t, db, trainer)

	put := func(kader, member int, fn string) int {
		res := testutil.Do(t, srv, http.MethodPut, fmt.Sprintf("/api/kader/%d", kader), tok,
			map[string]any{"staff_add": []map[string]any{{"member_id": member, "function": fn}}})
		res.Body.Close()
		return res.StatusCode
	}
	// Eine Funktion mit mehr Rechten, als der Trainer im Kader selbst hat.
	testutil.CreateTeamFunction(t, db, "teamleitung", map[string]string{"mitglieder": "write"})
	externMember := testutil.CreateMember(t, db, 0)
	db.Exec(`UPDATE members SET status = 'extern' WHERE id = ?`, externMember)
	cases := []struct {
		name          string
		kader, member int
		fn            string
		want          int
	}{
		{"fremder Kader", kaderB, target, "teammanager", http.StatusForbidden},
		{"mehr Rechte als der Trainer", kaderA, target, "teamleitung", http.StatusForbidden},
		{"extern ohne extern erlaubt", kaderA, externMember, "teammanager", http.StatusBadRequest},
		{"eigene Person", kaderA, tm, "teammanager", http.StatusForbidden},
		{"Systemfunktion", kaderA, target, "trainer", http.StatusBadRequest},
		{"vereinsweite Funktion", kaderA, target, "vorstand", http.StatusBadRequest},
		{"unbekannte Funktion", kaderA, target, "gibtsnicht", http.StatusBadRequest},
	}
	for _, c := range cases {
		if got := put(c.kader, c.member, c.fn); got != c.want {
			t.Errorf("%s: %d, erwartet %d", c.name, got, c.want)
		}
	}
	var n int
	db.QueryRow(`SELECT COUNT(*) FROM kader_staff WHERE function_key <> 'trainer'`).Scan(&n)
	if n != 0 {
		t.Errorf("%d Zuordnungen trotz Ablehnung geschrieben", n)
	}
}

// TestKaderTrainer_Regeln: ein Trainer trägt sich nicht selbst als Trainer ein
// und bearbeitet, löscht oder ändert nur den eigenen Kader; admin darf sich
// selbst eintragen.
func TestKaderTrainer_Regeln(t *testing.T) {
	db := testutil.NewDB(t)
	season := testutil.CreateSeason(t, db, "2025/26")
	kaderA := testutil.CreateKader(t, db, testutil.CreateTeam(t, db, "Team A"), season)
	kaderB := testutil.CreateKader(t, db, testutil.CreateTeam(t, db, "Team B"), season)
	trainer := testutil.CreateUser(t, db, "standard")
	tm := testutil.CreateMember(t, db, trainer)
	testutil.AddClubFunction(t, db, tm, "trainer")
	testutil.AddKaderTrainer(t, db, kaderA, tm)
	other := testutil.CreateMember(t, db, testutil.CreateUser(t, db, "standard"))
	srv := prodserver.New(t, db)
	tok := testutil.DBToken(t, db, trainer)

	do := func(method string, kader int, path string, body any) int {
		res := testutil.Do(t, srv, method, fmt.Sprintf("/api/kader/%d%s", kader, path), tok, body)
		res.Body.Close()
		return res.StatusCode
	}
	cases := []struct {
		name   string
		method string
		kader  int
		path   string
		body   any
		want   int
	}{
		{"Selbsteintrag als Trainer (eigener Kader)", http.MethodPut, kaderA, "", map[string]any{"trainers_add": []int{tm}}, http.StatusForbidden},
		{"fremder Kader: Trainer eintragen", http.MethodPut, kaderB, "", map[string]any{"trainers_add": []int{other}}, http.StatusForbidden},
		{"fremder Kader: löschen", http.MethodDelete, kaderB, "", nil, http.StatusForbidden},
		{"fremder Kader: Spiele pro Saison", http.MethodPatch, kaderB, "/games-per-season", map[string]any{"games_per_season": 5}, http.StatusForbidden},
		{"eigener Kader: anderen als Trainer eintragen", http.MethodPut, kaderA, "", map[string]any{"trainers_add": []int{other}}, http.StatusNoContent},
	}
	for _, c := range cases {
		if got := do(c.method, c.kader, c.path, c.body); got != c.want {
			t.Errorf("%s: %d, erwartet %d", c.name, got, c.want)
		}
	}
	// admin darf sich selbst eintragen.
	adminUser := testutil.CreateUser(t, db, "admin")
	adminMember := testutil.CreateMember(t, db, adminUser)
	res := testutil.Do(t, srv, http.MethodPut, fmt.Sprintf("/api/kader/%d", kaderA), testutil.DBToken(t, db, adminUser),
		map[string]any{"trainers_add": []int{adminMember}})
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Errorf("admin trägt sich selbst ein: %d, erwartet 204", res.StatusCode)
	}

	var n int
	db.QueryRow(`SELECT COUNT(*) FROM kader_trainers WHERE kader_id = ?`, kaderB).Scan(&n)
	if n != 0 {
		t.Errorf("%d Trainer trotz Ablehnung in fremdem Kader", n)
	}
}
