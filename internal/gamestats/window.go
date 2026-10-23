package gamestats

import (
	"context"
	"database/sql"
	"time"

	"github.com/UlrichFrank/teamwerk-oss/internal/timez"
)

// PollDelay ist der Abstand zwischen frühestem Anwurf eines Spieltags und dem
// ersten Abrufversuch. Zwei Stunden decken Spiel plus Halbzeit plus die Zeit
// ab, die der Zeitnehmer für die Freigabe braucht.
const PollDelay = 2 * time.Hour

// PollInterval ist die Kadenz innerhalb des Fensters.
const PollInterval = 15 * time.Minute

// ResultPollDelay ist der Abstand zwischen Anwurf einer EIGENEN Begegnung und
// dem ersten Abruf ihres Endstands. 60 Minuten decken die kürzesten
// Jugendspiele (2 × 20 min plus Pause), ohne die Schnittstelle zu früh zu fragen.
const ResultPollDelay = 60 * time.Minute

// ResultPollMax beendet das Ergebnis-Fenster, wenn ein Endstand nie kommt
// (Zeitnehmer gibt nicht frei) — danach gilt nur noch das Berichts-Fenster.
const ResultPollMax = 5 * time.Hour

// ResultPollInterval ist die Kadenz im Ergebnis-Fenster.
const ResultPollInterval = 5 * time.Minute

// CatchUpDays ist das Fenster, in dem Nachzügler früherer Tage nachgeholt
// werden. Ein Bericht, der am Spieltag nicht freigegeben wurde, soll nicht
// endgültig verloren sein.
const CatchUpDays = 3

// DueStaffel ist eine zum Abruf fällige Staffel samt Begründung.
type DueStaffel struct {
	Staffel Staffel
	Open    int    // Begegnungen ohne Bericht im betrachteten Zeitraum
	Reason  string // "ergebnis" | "spieltag" | "nachzug"
}

// DueStaffeln liefert die Staffeln, die jetzt abgerufen werden sollen.
//
// Eine Staffel ist im Ergebnis-Fenster fällig, wenn eine eigene Begegnung
// (game_id gesetzt) von heute noch keinen Endstand trägt und ihr Anwurf
// zwischen ResultPollDelay und ResultPollMax zurückliegt; Kadenz
// ResultPollInterval. Sonst ist sie im Berichts-Fenster fällig, wenn sie heute
// mindestens eine Begegnung hat, der früheste Anwurf des Tages mindestens
// PollDelay zurückliegt und mindestens eine Begegnung des Tages noch kein sGID
// trägt; Kadenz PollInterval.
//
// Der Zustand wird vollständig aus bwhv_games abgeleitet — es gibt bewusst
// KEIN Poll-Zustandsfeld, das von der Wirklichkeit abweichen könnte
// (design.md §4). polled_at begrenzt nur die Kadenz.
func (s *Store) DueStaffeln(ctx context.Context, seasonID int, now time.Time) ([]DueStaffel, error) {
	staffeln, err := s.ListStaffeln(ctx, seasonID)
	if err != nil {
		return nil, err
	}
	local := now.In(timez.Berlin())
	today := local.Format("2006-01-02")

	var out []DueStaffel
	for _, st := range staffeln {
		due, err := s.dueFor(ctx, st, local, today)
		if err != nil {
			return nil, err
		}
		if due != nil {
			out = append(out, *due)
		}
	}
	return out, nil
}

func (s *Store) dueFor(ctx context.Context, st Staffel, local time.Time, today string) (*DueStaffel, error) {
	if recent, err := s.polledWithin(ctx, st.ID, local, ResultPollInterval); err != nil || recent {
		return nil, err
	}
	if n, err := s.openOwnResults(ctx, st.ID, local, today); err != nil {
		return nil, err
	} else if n > 0 {
		return &DueStaffel{Staffel: st, Open: n, Reason: "ergebnis"}, nil
	}
	if recent, err := s.polledWithin(ctx, st.ID, local, PollInterval); err != nil || recent {
		return nil, err
	}

	// COALESCE um das SUM: über null Zeilen liefert SUM NULL, nicht 0 — ein
	// Tag ohne Begegnung ließe den Scan sonst mit einem Konvertierungsfehler
	// auflaufen statt die Staffel schlicht zu überspringen.
	var earliest sql.NullString
	var open int
	err := s.db.QueryRowContext(ctx, `
		SELECT MIN(NULLIF(TRIM(time), '')),
		       COALESCE(SUM(CASE WHEN TRIM(sgid) = '' THEN 1 ELSE 0 END), 0)
		  FROM bwhv_games WHERE staffel_id = ? AND date = ?`, st.ID, today).Scan(&earliest, &open)
	if err != nil {
		return nil, err
	}
	if open > 0 && earliest.Valid {
		anwurf := timez.ParseDT(today, earliest.String, timez.Berlin())
		if !local.Before(anwurf.Add(PollDelay)) {
			return &DueStaffel{Staffel: st, Open: open, Reason: "spieltag"}, nil
		}
		return nil, nil
	}

	// Nachzug: offene Begegnungen der Vortage innerhalb des Nachholfensters.
	from := local.AddDate(0, 0, -CatchUpDays).Format("2006-01-02")
	var stale int
	if err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM bwhv_games
		 WHERE staffel_id = ? AND date >= ? AND date < ? AND TRIM(sgid) = ''`,
		st.ID, from, today).Scan(&stale); err != nil {
		return nil, err
	}
	if stale > 0 {
		return &DueStaffel{Staffel: st, Open: stale, Reason: "nachzug"}, nil
	}
	return nil, nil
}

// openOwnResults zählt die eigenen Begegnungen von heute ohne Endstand, deren
// Anwurf im Ergebnis-Fenster liegt. Die Uhrzeit steht als Text in
// bwhv_games.time, deshalb wird das Fenster in Go geprüft, nicht in SQL.
func (s *Store) openOwnResults(ctx context.Context, staffelID int, local time.Time, today string) (int, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT time FROM bwhv_games
		 WHERE staffel_id = ? AND date = ? AND game_id IS NOT NULL
		   AND (home_goals IS NULL OR guest_goals IS NULL) AND TRIM(time) <> ''`, staffelID, today)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var clockTime string
		if err := rows.Scan(&clockTime); err != nil {
			return 0, err
		}
		anwurf := timez.ParseDT(today, clockTime, timez.Berlin())
		since := local.Sub(anwurf)
		if since >= ResultPollDelay && since <= ResultPollMax {
			n++
		}
	}
	return n, rows.Err()
}

// polledWithin meldet, ob die Staffel innerhalb der Kadenz schon abgerufen wurde.
func (s *Store) polledWithin(ctx context.Context, staffelID int, now time.Time, d time.Duration) (bool, error) {
	var raw sql.NullString
	if err := s.db.QueryRowContext(ctx,
		`SELECT polled_at FROM bwhv_staffeln WHERE id = ?`, staffelID).Scan(&raw); err != nil {
		return false, err
	}
	if !raw.Valid || raw.String == "" {
		return false, nil
	}
	t, err := time.Parse(time.RFC3339, raw.String)
	if err != nil {
		return false, nil
	}
	return now.Sub(t) < d, nil
}
