package gamestats

import (
	"context"
	"database/sql"
	"log/slog"
	"time"

	"github.com/team-stuttgart/teamwerk-oss/internal/bwhv"
	"github.com/team-stuttgart/teamwerk-oss/internal/timez"
)

// TickerGame ist eine laufende eigene Begegnung im Ticker-Fenster.
type TickerGame struct {
	BwhvGameID int
	StaffelID  int
	GameNo     string
	Token      string // leer, solange der Dienst noch keines geliefert hat
	HomeGoals  *int
	GuestGoals *int
	Kickoff    time.Time
}

// tickerGames liefert die Begegnungen im Ticker-Fenster: eigene (Vereinsbezug,
// kein Spiel zweier eigener Mannschaften), heute, Anwurf erreicht und höchstens
// TickerPollMax her, ohne Ergebnis-Meldung. staffelID 0 meint alle Staffeln.
//
// Das Fenster ist abgeleitet, nicht gespeichert: mit der Meldung (oder nach
// TickerPollMax) fällt die Begegnung von selbst heraus. Die Uhrzeit steht als
// Text in bwhv_games.time, deshalb prüft Go das Zeitfenster, nicht SQL.
func (s *Store) tickerGames(ctx context.Context, local time.Time, staffelID int) ([]TickerGame, error) {
	today := local.Format("2006-01-02")
	rows, err := s.db.QueryContext(ctx, `
		SELECT bg.id, bg.staffel_id, bg.game_no, bg.ticker_token, bg.home_goals, bg.guest_goals, bg.time
		  FROM bwhv_games bg
		 WHERE bg.date = ? AND bg.game_id IS NOT NULL AND TRIM(bg.time) <> ''
		   AND (? = 0 OR bg.staffel_id = ?)
		   AND (SELECT COUNT(*) FROM game_teams gt WHERE gt.game_id = bg.game_id) = 1
		   AND NOT EXISTS (SELECT 1 FROM result_announcements ra WHERE ra.bwhv_game_id = bg.id)`,
		today, staffelID, staffelID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TickerGame
	for rows.Next() {
		var g TickerGame
		var hg, gg sql.NullInt64
		var clock string
		if err := rows.Scan(&g.BwhvGameID, &g.StaffelID, &g.GameNo, &g.Token, &hg, &gg, &clock); err != nil {
			return nil, err
		}
		g.Kickoff = timez.ParseDT(today, clock, timez.Berlin())
		since := local.Sub(g.Kickoff)
		if since < 0 || since > TickerPollMax {
			continue
		}
		if hg.Valid {
			v := int(hg.Int64)
			g.HomeGoals = &v
		}
		if gg.Valid {
			v := int(gg.Int64)
			g.GuestGoals = &v
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

// TickerStep fragt den Ticker jeder laufenden eigenen Begegnung mit Token ab
// und legt die Ergebnis-Meldung an, sobald er das Spielende nach der
// 2. Halbzeit zeigt. Weicht der gespeicherte Stand vom Ticker-Endstand ab,
// gilt der Ticker: er ist das Protokoll des Zeitnehmers, der Spielplan hinkt
// hinterher oder ist gedrosselt (25.10.2026: gespeichert 16:7 aus Minute 24,
// Ticker-Ende 45:26, die Meldung blieb aus). Der Endstand wird deshalb in
// bwhv_games geschrieben, denn der Feed liest ihn live von dort.
//
// Gibt die Zahl neu angelegter Meldungen zurück. Ein Ticker-Fehler ist kein
// Spielende: er wird protokolliert und der Spielbericht bleibt der Rückfall.
func (s *Store) TickerStep(ctx context.Context, client *bwhv.Client, now time.Time) int {
	local := now.In(timez.Berlin())
	games, err := s.tickerGames(ctx, local, 0)
	if err != nil {
		slog.Error("bwhv: Ticker-Kandidaten nicht ermittelbar", "error", err)
		return 0
	}
	created := 0
	for _, g := range games {
		d := tickerDiag{game: g, minutes: int(local.Sub(g.Kickoff).Minutes()), tokenKnown: g.Token != ""}
		if g.Token == "" {
			d.decision = decNoToken
			s.recordDiag(d, now)
			continue
		}
		msgs, err := client.FetchTicker(ctx, g.Token)
		if err != nil {
			// Handball4All begrenzt die Anfragen (HTTP 429, so auch auf der Homepage
			// beobachtet): nach dem ersten Fehler in diesem Tick nicht weiter bedrängen.
			slog.Warn("bwhv: Ticker nicht abrufbar", "game_no", g.GameNo, "error", err)
			d.fetchErr, d.decision = err, decTickerError
			s.recordDiag(d, now)
			break
		}
		d.msgs = msgs
		home, guest, ok := bwhv.FinishedTicker(msgs)
		if !ok {
			d.decision = decNotFinished
			s.recordDiag(d, now)
			continue
		}
		d.ended, d.endHome, d.endGuest = true, home, guest
		scoreTaken := g.HomeGoals == nil || g.GuestGoals == nil || *g.HomeGoals != home || *g.GuestGoals != guest
		n, err := s.announceFinished(ctx, g, home, guest)
		if err != nil {
			slog.Error("bwhv: Ergebnis-Meldung nicht angelegt", "game_no", g.GameNo, "error", err)
			continue
		}
		d.decision = decAlready
		if n > 0 {
			d.decision = decAnnounced
			if scoreTaken {
				d.decision = decScoreTaken
			}
			slog.Info("bwhv: Ticker: Spielende erkannt", "game_no", g.GameNo,
				"minuten_nach_anwurf", d.minutes)
		}
		s.recordDiag(d, now)
		created += n
	}
	return created
}

// announceFinished schreibt den Ticker-Endstand und legt die Meldung über
// denselben Schreibweg an wie der Spielbericht-Auslöser; INSERT OR IGNORE über bwhv_game_id UNIQUE macht beide
// Auslöser idempotent.
func (s *Store) announceFinished(ctx context.Context, g TickerGame, home, guest int) (int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx,
		`UPDATE bwhv_games SET home_goals = ?, guest_goals = ? WHERE id = ?`, home, guest, g.BwhvGameID); err != nil {
		return 0, err
	}
	before := 0
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM result_announcements WHERE kind = 'result'`).Scan(&before); err != nil {
		return 0, err
	}
	if err := announceResult(ctx, tx, g.StaffelID, g.GameNo); err != nil {
		return 0, err
	}
	after := 0
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM result_announcements WHERE kind = 'result'`).Scan(&after); err != nil {
		return 0, err
	}
	return after - before, tx.Commit()
}
