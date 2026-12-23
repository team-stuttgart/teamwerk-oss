//go:build rightsdiff

// Differenz-Prüfung „Original gegen Branch“ (vereinsfunktionen-rechte): Seed
// eines synthetischen Vereins auf dem Schema des Originals (Migration 077).
// Aufruf über scripts/rightsdiff.sh, nicht Teil von make test.
package permissions_test

import (
	"database/sql"
	"encoding/json"
	"os"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/sqlite3"
	"github.com/golang-migrate/migrate/v4/source/iofs"

	appdb "github.com/team-stuttgart/teamwerk-oss/internal/db"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// rightsDiffBaseVersion ist die letzte Migration des Originals.
const rightsDiffBaseVersion = 77

// TestRightsDiffSeed legt RIGHTSDIFF_DB an (Schema 077) und schreibt die
// Personas als <db>.personas.json (Kürzel → user_id). Nur synthetische Daten.
func TestRightsDiffSeed(t *testing.T) {
	path := os.Getenv("RIGHTSDIFF_DB")
	if path == "" {
		t.Skip("RIGHTSDIFF_DB nicht gesetzt")
	}
	os.Remove(path)
	db, err := appdb.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	migrateTo(t, db, rightsDiffBaseVersion)

	personas := map[string]int{}
	user := func(label, role string, fns ...string) (uid, mid int) {
		uid = testutil.CreateUser(t, db, role)
		mid = testutil.CreateMember(t, db, uid)
		for _, f := range fns {
			testutil.AddClubFunction(t, db, mid, f)
		}
		personas[label] = uid
		return
	}
	player := func(kader int) int {
		mid := testutil.CreateMember(t, db, testutil.CreateUser(t, db, "standard"))
		testutil.AddClubFunction(t, db, mid, "spieler")
		testutil.AddKaderMember(t, db, kader, mid)
		return mid
	}

	old := testutil.CreateSeason(t, db, "2024/25")
	season := testutil.CreateSeason(t, db, "2025/26") // aktiv
	teamA := testutil.CreateTeam(t, db, "Team A")
	teamB := testutil.CreateTeam(t, db, "Team B")
	teamC := testutil.CreateTeam(t, db, "Team C")
	kaderA := testutil.CreateKader(t, db, teamA, season)
	kaderB := testutil.CreateKader(t, db, teamB, season)
	kaderC := testutil.CreateKader(t, db, teamC, season)
	kaderAOld := testutil.CreateKader(t, db, teamA, old)
	group := testutil.CreatePracticeGroup(t, db, season, "Übungsgruppe")

	// Personas: jede Funktion allein, typische Kombinationen, Eltern, Grenzfälle.
	personas["admin"] = testutil.CreateUser(t, db, "admin")
	user("vorstand", "standard", "vorstand")
	_, vt := user("vorstand_trainer_b", "standard", "vorstand", "trainer")
	testutil.AddKaderTrainer(t, db, kaderB, vt)
	user("beisitzer", "standard", "vorstand_beisitzer")
	user("kassierer", "standard", "kassierer")
	user("medien", "standard", "medien")
	user("sl", "standard", "sportliche_leitung")
	slParent, _ := user("sl_parent_c", "standard", "sportliche_leitung")
	_, ta := user("trainer_a", "standard", "trainer")
	testutil.AddKaderTrainer(t, db, kaderA, ta)
	testutil.AddKaderTrainer(t, db, kaderAOld, ta)
	tap, tapm := user("trainer_a_parent_b", "standard", "trainer")
	testutil.AddKaderTrainer(t, db, kaderA, tapm)
	_, tpg := user("trainer_gruppe", "standard", "trainer")
	testutil.AddKaderTrainer(t, db, group, tpg)
	_, te := user("trainer_extern_c", "standard", "trainer")
	db.Exec(`UPDATE members SET status = 'extern' WHERE id = ?`, te)
	testutil.AddKaderTrainer(t, db, kaderC, te)
	user("trainer_ohne_kader", "standard", "trainer")
	_, reg := user("eingetragen_ohne_funktion_a", "standard")
	testutil.AddKaderTrainer(t, db, kaderA, reg)
	_, sa := user("spieler_a", "standard", "spieler")
	testutil.AddKaderMember(t, db, kaderA, sa)
	testutil.AddKaderMember(t, db, group, sa)
	_, sb := user("spieler_b_erweitert_a", "standard", "spieler")
	testutil.AddKaderMember(t, db, kaderB, sb)
	db.Exec(`INSERT INTO kader_extended_members (kader_id, member_id) VALUES (?, ?)`, kaderA, sb)
	parentA, _ := user("eltern_a", "standard")
	user("mitglied_ohne_funktion", "standard")
	personas["nutzer_ohne_mitglied"] = testutil.CreateUser(t, db, "standard")

	// Kinder und Mitspieler.
	childA := player(kaderA)
	testutil.AddFamilyLink(t, db, parentA, childA)
	childB := player(kaderB)
	testutil.AddFamilyLink(t, db, tap, childB)
	childC := player(kaderC)
	testutil.AddFamilyLink(t, db, slParent, childC)
	others := []int{player(kaderA), player(kaderB), player(kaderC)}
	testutil.AddKaderMember(t, db, group, others[0])

	// Termine mit Rückmeldungen und Absagegründen.
	dutyPlayers := testutil.CreateDutyType(t, db, "Kasse", 1)
	dutyParents := testutil.CreateDutyType(t, db, "Kuchen", 1)
	db.Exec(`UPDATE duty_types SET audiences = '["eltern"]' WHERE id = ?`, dutyParents)
	dutyTrainer := testutil.CreateDutyType(t, db, "Zeitnehmer", 1)
	db.Exec(`UPDATE duty_types SET target_role = 'trainer', audiences = '["trainer"]' WHERE id = ?`, dutyTrainer)
	respond := func(table, col string, eventID int, members ...int) {
		for _, m := range members {
			db.Exec(`INSERT OR IGNORE INTO `+table+` (`+col+`, member_id, responded_by, status, reason, responded_at)
				VALUES (?, ?, 1, 'declined', 'Grund', CURRENT_TIMESTAMP)`, eventID, m)
		}
	}
	for i, k := range []struct{ team, kader int }{{teamA, kaderA}, {teamB, kaderB}, {teamC, kaderC}} {
		for j, date := range []string{"2026-03-07", "2026-04-11"} {
			g := testutil.CreateGame(t, db, season, k.team, date)
			respond("game_responses", "game_id", g, childA, childB, childC, others[i])
			slot := testutil.CreateDutySlot(t, db, []int{dutyPlayers, dutyParents, dutyTrainer}[j%3], season, k.team, g, date)
			db.Exec(`INSERT INTO duty_assignments (duty_slot_id, user_id, actor_name) VALUES (?, ?, 'Max Mustermann')`, slot, parentA)
			if j == 0 {
				testutil.CreateMatchReport(t, db, g, personas["spieler_a"], 0)
			}
		}
		s := testutil.CreateTrainingSessionForKader(t, db, k.kader, season, "2026-03-10", "Training")
		respond("training_responses", "training_id", s, childA, childB, childC, others[i])
		testutil.CreateTrainingSeries(t, db, k.team, season, personas["admin"])
		testutil.CreateVideo(t, db, k.team, season, personas["admin"], "ready")
		testutil.CreateAbsence(t, db, others[i], "injury", "2026-03-01", "2026-03-20", personas["admin"])
		testutil.CreateTrainingDiaryEntry(t, db, others[i], season, "2026-03-02", 45, 6)
	}
	gs := testutil.CreateTrainingSessionForKader(t, db, group, season, "2026-03-11", "Gruppe")
	respond("training_responses", "training_id", gs, others[0], sa)
	testutil.CreateTrainingDiaryEntry(t, db, sa, season, "2026-03-03", 30, 5)

	// Dokumente mit Ordnerrechten über Funktionen.
	root := testutil.CreateFolder(t, db, "Vorstand", 0, personas["admin"])
	db.Exec(`INSERT INTO folder_permissions (folder_id, principal_type, principal_ref, can_read, can_write)
		VALUES (?, 'club_function', 'vorstand', 1, 1), (?, 'club_function', 'trainer', 1, 0)`, root, root)
	testutil.CreateFile(t, db, root, personas["admin"], "Protokoll.pdf")

	out, _ := json.MarshalIndent(personas, "", "  ")
	if err := os.WriteFile(path+".personas.json", out, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Logf("%d Personas, DB %s", len(personas), path)
}

func migrateTo(t *testing.T, db *sql.DB, version uint) {
	t.Helper()
	db.SetMaxOpenConns(1)
	db.Exec(`PRAGMA foreign_keys = OFF`)
	defer db.Exec(`PRAGMA foreign_keys = ON`)
	src, err := iofs.New(appdb.MigrationsFS, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	driver, err := sqlite3.WithInstance(db, &sqlite3.Config{})
	if err != nil {
		t.Fatal(err)
	}
	m, err := migrate.NewWithInstance("iofs", src, "sqlite3", driver)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Migrate(version); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate %d: %v", version, err)
	}
}
