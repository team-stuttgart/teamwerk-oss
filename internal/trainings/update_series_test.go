package trainings_test

import (
	"database/sql"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
	"github.com/team-stuttgart/teamwerk-oss/internal/trainings"
)

func venue(t *testing.T, db *sql.DB, name string) int {
	t.Helper()
	res, err := db.Exec(`INSERT INTO venues (name, street, city, postal_code) VALUES (?, 'Musterweg 1', 'Musterstadt', '12345')`, name)
	if err != nil {
		t.Fatalf("venue: %v", err)
	}
	id, _ := res.LastInsertId()
	return int(id)
}

func venueOf(t *testing.T, db *sql.DB, sessionID int) int {
	t.Helper()
	var v sql.NullInt64
	if err := db.QueryRow(`SELECT venue_id FROM training_sessions WHERE id=?`, sessionID).Scan(&v); err != nil {
		t.Fatalf("venueOf(%d): %v", sessionID, err)
	}
	return int(v.Int64)
}

// putSeries ändert die Serie (mittwochs 18:00) zum Zeitpunkt now auf den Ort venueID.
func putSeries(t *testing.T, db *sql.DB, now time.Time, seriesID, venueID int, token, scope, fromDate string) int {
	t.Helper()
	h := trainings.NewHandler(db, testutil.TestConfig(), hub.NewHub())
	h.SetNow(func() time.Time { return now })
	srv := testServer(t, h)
	body := updateSeriesBody("Test Series", 2, "18:00")
	body["venue_id"] = venueID
	body["scope"] = scope
	body["from_date"] = fromDate
	res := testutil.Do(t, srv, http.MethodPut, "/api/training-series/"+strconv.Itoa(seriesID), token, body)
	res.Body.Close()
	return res.StatusCode
}

// Mittwoch, 14.01.2026, 12:00 Uhr in Berlin.
var berlinNoon = time.Date(2026, 1, 14, 11, 0, 0, 0, time.UTC)

// Der gemeldete Fall: ein neuer Ort für die Serie darf vergangene Einheiten samt
// Anwesenheit und Rückmeldung nicht anfassen.
func TestUpdateSeries_VergangeneTermineBleibenUnveraendert(t *testing.T) {
	for _, tc := range []struct{ name, scope, from string }{
		{"alle", "all", ""},
		{"ab vergangenem Datum", "this_and_following", "2026-01-07"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := testutil.NewDB(t)
			seasonID := testutil.CreateSeason(t, db, "2025/26")
			teamID := testutil.CreateTeam(t, db, "Team A")
			adminID := testutil.CreateUser(t, db, "admin")
			seriesID := testutil.CreateTrainingSeries(t, db, teamID, seasonID, adminID)
			alt, neu := venue(t, db, "Alte Halle"), venue(t, db, "Neue Halle")
			pastID := testutil.CreateTrainingSessionForSeries(t, db, teamID, seasonID, seriesID, "2026-01-07")
			memberID := testutil.CreateMember(t, db, 0)
			if _, err := db.Exec(`UPDATE training_sessions SET venue_id=?, attendance_tracked=1 WHERE id=?`, alt, pastID); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(`INSERT INTO training_attendances (training_id, member_id, present) VALUES (?, ?, 0)`, pastID, memberID); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(`INSERT INTO training_responses (training_id, member_id, responded_by, status) VALUES (?, ?, ?, 'declined')`, pastID, memberID, adminID); err != nil {
				t.Fatal(err)
			}

			if got := putSeries(t, db, berlinNoon, seriesID, neu, testutil.Token(t, adminID, "admin", nil), tc.scope, tc.from); got != http.StatusOK {
				t.Fatalf("status %d, want 200", got)
			}

			if got := venueOf(t, db, pastID); got != alt {
				t.Errorf("Ort der vergangenen Einheit = %d, want %d", got, alt)
			}
			var attendances, responses, past int
			db.QueryRow(`SELECT COUNT(*) FROM training_attendances WHERE training_id=?`, pastID).Scan(&attendances)
			db.QueryRow(`SELECT COUNT(*) FROM training_responses WHERE training_id=?`, pastID).Scan(&responses)
			db.QueryRow(`SELECT COUNT(*) FROM training_sessions WHERE series_id=? AND date < '2026-01-14'`, seriesID).Scan(&past)
			if attendances != 1 || responses != 1 {
				t.Errorf("Anwesenheiten = %d, Rückmeldungen = %d, want je 1", attendances, responses)
			}
			if past != 1 {
				t.Errorf("Einheiten vor heute = %d, want 1 (keine rückwirkend erzeugen)", past)
			}
		})
	}
}

// Kommende Einheiten bekommen den neuen Ort, behalten aber ID, Rückmeldungen,
// Absage und eigenen Hinweis; fehlende Solldaten werden ergänzt.
func TestUpdateSeries_KommendeTermineWerdenAnOrtUndStelleGeaendert(t *testing.T) {
	db := testutil.NewDB(t)
	seasonID := testutil.CreateSeason(t, db, "2025/26")
	teamID := testutil.CreateTeam(t, db, "Team A")
	adminID := testutil.CreateUser(t, db, "admin")
	seriesID := testutil.CreateTrainingSeries(t, db, teamID, seasonID, adminID)
	neu := venue(t, db, "Neue Halle")
	futureID := testutil.CreateTrainingSessionForSeries(t, db, teamID, seasonID, seriesID, "2026-01-21")
	offRhythmID := testutil.CreateTrainingSessionForSeries(t, db, teamID, seasonID, seriesID, "2026-01-22")
	memberID := testutil.CreateMember(t, db, 0)
	if _, err := db.Exec(`UPDATE training_sessions SET status='cancelled', cancel_reason='Hallensperrung', note='Eigener Hinweis' WHERE id=?`, futureID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO training_responses (training_id, member_id, responded_by, status) VALUES (?, ?, ?, 'declined')`, futureID, memberID, adminID); err != nil {
		t.Fatal(err)
	}

	if got := putSeries(t, db, berlinNoon, seriesID, neu, testutil.Token(t, adminID, "admin", nil), "all", ""); got != http.StatusOK {
		t.Fatalf("status %d, want 200", got)
	}

	if got := venueOf(t, db, futureID); got != neu {
		t.Errorf("Ort = %d, want %d", got, neu)
	}
	var status, note string
	var responses, sameDay, offRhythm, today int
	db.QueryRow(`SELECT status, note FROM training_sessions WHERE id=?`, futureID).Scan(&status, &note)
	db.QueryRow(`SELECT COUNT(*) FROM training_responses WHERE training_id=?`, futureID).Scan(&responses)
	db.QueryRow(`SELECT COUNT(*) FROM training_sessions WHERE series_id=? AND date='2026-01-21'`, seriesID).Scan(&sameDay)
	db.QueryRow(`SELECT COUNT(*) FROM training_sessions WHERE id=?`, offRhythmID).Scan(&offRhythm)
	db.QueryRow(`SELECT COUNT(*) FROM training_sessions WHERE series_id=? AND date='2026-01-14'`, seriesID).Scan(&today)
	if status != "cancelled" || note != "Eigener Hinweis" || responses != 1 {
		t.Errorf("status=%q note=%q Rückmeldungen=%d: Einheit wurde zurückgesetzt", status, note, responses)
	}
	if sameDay != 1 {
		t.Errorf("Einheiten am 21.01. = %d, want 1 (keine Dublette)", sameDay)
	}
	if offRhythm != 0 {
		t.Errorf("Einheit außerhalb des Rhythmus blieb bestehen")
	}
	if today != 1 {
		t.Errorf("fehlendes Solldatum heute = %d, want 1", today)
	}
}

// Das Training von heute Abend ist schon gelaufen, wenn der Trainer danach die
// Serie ändert: es behält den Ort und wird nicht doppelt angelegt.
func TestUpdateSeries_HeuteBegonnenerTerminBleibt(t *testing.T) {
	db := testutil.NewDB(t)
	seasonID := testutil.CreateSeason(t, db, "2025/26")
	teamID := testutil.CreateTeam(t, db, "Team A")
	adminID := testutil.CreateUser(t, db, "admin")
	seriesID := testutil.CreateTrainingSeries(t, db, teamID, seasonID, adminID)
	alt, neu := venue(t, db, "Alte Halle"), venue(t, db, "Neue Halle")
	todayID := testutil.CreateTrainingSessionForSeries(t, db, teamID, seasonID, seriesID, "2026-01-14")
	if _, err := db.Exec(`UPDATE training_sessions SET venue_id=? WHERE id=?`, alt, todayID); err != nil {
		t.Fatal(err)
	}

	// 19:00 Berlin, Beginn war 18:00.
	if got := putSeries(t, db, time.Date(2026, 1, 14, 18, 0, 0, 0, time.UTC), seriesID, neu, testutil.Token(t, adminID, "admin", nil), "all", ""); got != http.StatusOK {
		t.Fatalf("status %d, want 200", got)
	}

	if got := venueOf(t, db, todayID); got != alt {
		t.Errorf("Ort = %d, want %d", got, alt)
	}
	var count int
	db.QueryRow(`SELECT COUNT(*) FROM training_sessions WHERE series_id=? AND date='2026-01-14'`, seriesID).Scan(&count)
	if count != 1 {
		t.Errorf("Einheiten heute = %d, want 1", count)
	}
}

// Fehlerfall: scope fehlt, nichts wird geändert.
func TestUpdateSeries_UngueltigerScope400(t *testing.T) {
	db := testutil.NewDB(t)
	seasonID := testutil.CreateSeason(t, db, "2025/26")
	teamID := testutil.CreateTeam(t, db, "Team A")
	adminID := testutil.CreateUser(t, db, "admin")
	seriesID := testutil.CreateTrainingSeries(t, db, teamID, seasonID, adminID)
	if got := putSeries(t, db, berlinNoon, seriesID, venue(t, db, "Halle"), testutil.Token(t, adminID, "admin", nil), "alles", ""); got != http.StatusBadRequest {
		t.Fatalf("status %d, want 400", got)
	}
}

// putSeriesUntil ändert nur das Serienende (Umfang „Alle der Serie").
func putSeriesUntil(t *testing.T, db *sql.DB, seriesID int, token, validUntil string) int {
	t.Helper()
	h := trainings.NewHandler(db, testutil.TestConfig(), hub.NewHub())
	h.SetNow(func() time.Time { return berlinNoon })
	srv := testServer(t, h)
	body := updateSeriesBody("Test Series", 2, "18:00")
	body["valid_until"] = validUntil
	res := testutil.Do(t, srv, http.MethodPut, "/api/training-series/"+strconv.Itoa(seriesID), token, body)
	res.Body.Close()
	return res.StatusCode
}

// Der gemeldete Fall: eine Serie endet vor dem Jahreswechsel und soll bis März
// weiterlaufen, ohne eine neue Serie anzulegen.
func TestUpdateSeries_VerlaengertesEndeErzeugtNeueTermine(t *testing.T) {
	db := testutil.NewDB(t)
	seasonID := testutil.CreateSeason(t, db, "2025/26")
	teamID := testutil.CreateTeam(t, db, "Team A")
	adminID := testutil.CreateUser(t, db, "admin")
	seriesID := testutil.CreateTrainingSeries(t, db, teamID, seasonID, adminID)
	token := testutil.Token(t, adminID, "admin", nil)

	if got := putSeriesUntil(t, db, seriesID, token, "2026-02-04"); got != http.StatusOK {
		t.Fatalf("Verkürzen: status %d, want 200", got)
	}
	if got := putSeriesUntil(t, db, seriesID, token, "2026-03-25"); got != http.StatusOK {
		t.Fatalf("Verlängern: status %d, want 200", got)
	}

	var until string
	var march, last int
	db.QueryRow(`SELECT valid_until FROM training_series WHERE id=?`, seriesID).Scan(&until)
	db.QueryRow(`SELECT COUNT(*) FROM training_sessions WHERE series_id=? AND date >= '2026-03-01'`, seriesID).Scan(&march)
	db.QueryRow(`SELECT COUNT(*) FROM training_sessions WHERE series_id=? AND date='2026-03-25'`, seriesID).Scan(&last)
	if until[:10] != "2026-03-25" {
		t.Errorf("valid_until = %q, want 2026-03-25", until)
	}
	// Mittwoche im März 2026: 4., 11., 18., 25.
	if march != 4 || last != 1 {
		t.Errorf("Termine im März = %d (letzter: %d), want 4 (1)", march, last)
	}
	var later int
	db.QueryRow(`SELECT COUNT(*) FROM training_sessions WHERE series_id=? AND date > '2026-03-25'`, seriesID).Scan(&later)
	if later != 0 {
		t.Errorf("Termine nach dem neuen Ende = %d, want 0", later)
	}
}

// Fehlerfall: ein Ende vor dem Serienbeginn ist kein Bearbeiten, sondern
// Löschen — der PUT lehnt ab und lässt Serie und Termine unverändert.
func TestUpdateSeries_EndeVorBeginn400(t *testing.T) {
	db := testutil.NewDB(t)
	seasonID := testutil.CreateSeason(t, db, "2025/26")
	teamID := testutil.CreateTeam(t, db, "Team A")
	adminID := testutil.CreateUser(t, db, "admin")
	seriesID := testutil.CreateTrainingSeries(t, db, teamID, seasonID, adminID)
	futureID := testutil.CreateTrainingSessionForSeries(t, db, teamID, seasonID, seriesID, "2026-01-21")

	if got := putSeriesUntil(t, db, seriesID, testutil.Token(t, adminID, "admin", nil), "2025-09-30"); got != http.StatusBadRequest {
		t.Fatalf("status %d, want 400", got)
	}
	var until string
	var n int
	db.QueryRow(`SELECT valid_until FROM training_series WHERE id=?`, seriesID).Scan(&until)
	db.QueryRow(`SELECT COUNT(*) FROM training_sessions WHERE id=?`, futureID).Scan(&n)
	if until[:10] != "2026-06-30" || n != 1 {
		t.Errorf("valid_until=%q Termin vorhanden=%d: Serie wurde trotz 400 geändert", until, n)
	}
}
