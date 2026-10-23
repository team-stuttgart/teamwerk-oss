package gamestats

import (
	"context"
	"database/sql"
	"time"

	"github.com/UlrichFrank/teamwerk-oss/internal/bwhv"
	"github.com/UlrichFrank/teamwerk-oss/internal/timez"
)

// clock ist die Uhr der Ergebnis-Meldung; Tests stellen sie fest.
var clock = time.Now

// placementCatchUpDays begrenzt Platzierungs-Meldungen auf Staffeln, deren
// letzte Begegnung höchstens so viele Tage zurückliegt. Sonst meldete die
// Einrichtung einer Staffel, deren Saison längst vorbei ist, deren Abschluss.
const placementCatchUpDays = CatchUpDays

// placementAbandonDays: erst nach so vielen Tagen gilt eine Begegnung ohne
// Endstand als abgesetzt und hält die Staffel nicht mehr offen. Deutlich länger
// als CatchUpDays, weil ein Urteil der Spielleitung oder ein verspätet
// eingetragenes Ergebnis Tage dauern kann — eine Platzierung auf einer
// vorläufigen Tabelle ließe sich nicht zurücknehmen.
const placementAbandonDays = 21

// announceSince ist das früheste Spieldatum, dessen erster Endstand noch
// gemeldet wird: gestern (Berlin). Ältere Endstände kommen beim ersten Abruf
// einer Staffel oder beim manuellen Komplettabruf auf einmal herein; sie zu
// melden hieße, die halbe Saison als Push-Flut zu verschicken.
func announceSince() string {
	return clock().In(timez.Berlin()).AddDate(0, 0, -1).Format("2006-01-02")
}

// resultsBefore liefert je Spielnummer, ob die Begegnung schon einen Endstand
// trug. Eine Abfrage je Staffel statt einer je Begegnung.
func resultsBefore(ctx context.Context, tx *sql.Tx, staffelID int) (map[string]bool, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT game_no FROM bwhv_games WHERE staffel_id = ? AND home_goals IS NOT NULL`, staffelID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var no string
		if err := rows.Scan(&no); err != nil {
			return nil, err
		}
		out[no] = true
	}
	return out, rows.Err()
}

// announceResult legt die Ergebnis-Meldung einer eben gespeicherten
// Begegnung an — nur mit Vereinsbezug (game_id), höchstens einmal
// (bwhv_game_id UNIQUE). Der Bezug kommt aus der gespeicherten Zeile, nicht
// aus dem Lookup dieses Laufs: game_id bleibt per COALESCE erhalten, auch wenn
// external_id inzwischen fehlt. Ein Termin mit zwei eigenen Mannschaften
// (Vereinsderby) wird nicht gemeldet: welche Seite welche ist, verrät
// games.is_home nicht.
func announceResult(ctx context.Context, tx *sql.Tx, staffelID int, gameNo string) error {
	_, err := tx.ExecContext(ctx, `
		INSERT OR IGNORE INTO result_announcements (kind, bwhv_game_id, game_id)
		SELECT 'result', id, game_id FROM bwhv_games
		 WHERE staffel_id = ? AND game_no = ? AND game_id IS NOT NULL
		   AND (SELECT COUNT(*) FROM game_teams gt WHERE gt.game_id = bwhv_games.game_id) = 1`, staffelID, gameNo)
	return err
}

// announcePlacements legt für eine abgeschlossene Staffel die Platzierung jeder
// eigenen Mannschaft an (1–3 mit Pokal/Medaille, ab Platz 4 Holzmedaille).
//
// Abgeschlossen heißt: mindestens eine Begegnung, keine ohne Endstand. Die
// eigenen Mannschaften kommen aus den verknüpften Begegnungen — dieselbe
// Ableitung wie ownTeams, nur ohne Nutzerfilter. Ein Namensabgleich gegen
// teams.name wäre ein Fehlschluss, der nicht auffällt (domains/bwhv.md (4)).
// Der Platz kommt aus der Tabelle dieses Abrufs (Position aus der Reihenfolge).
func announcePlacements(ctx context.Context, tx *sql.Tx, staffelID int, table []bwhv.TableRow) error {
	if len(table) == 0 {
		return nil
	}
	// Offen ist eine Begegnung ohne Endstand, die noch kommt oder höchstens
	// placementAbandonDays zurückliegt (Endstand kann nachgereicht werden).
	// Ältere ohne Endstand (spielfrei, abgesetzt, nie eingetragen) halten die
	// Staffel nicht offen — sonst gäbe es zu ihr nie eine Platzierung.
	// „Letzte Begegnung" ist die letzte MIT Endstand.
	cutoff := clock().In(timez.Berlin()).AddDate(0, 0, -placementCatchUpDays).Format("2006-01-02")
	abandoned := clock().In(timez.Berlin()).AddDate(0, 0, -placementAbandonDays).Format("2006-01-02")
	var played, open int
	var last sql.NullString
	if err := tx.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(CASE WHEN home_goals IS NOT NULL AND guest_goals IS NOT NULL THEN 1 ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN (home_goals IS NULL OR guest_goals IS NULL) AND date >= ? THEN 1 ELSE 0 END), 0),
		       MAX(CASE WHEN home_goals IS NOT NULL AND guest_goals IS NOT NULL THEN date END)
		  FROM bwhv_games WHERE staffel_id = ?`, abandoned, staffelID).Scan(&played, &open, &last); err != nil {
		return err
	}
	if played == 0 || open > 0 || !last.Valid || dateOnly(last.String) < cutoff {
		return nil
	}

	place := map[string]int{}
	for _, r := range table {
		place[r.TeamName] = r.Position
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT DISTINCT CASE WHEN own.is_home = 1 THEN bg.home_team ELSE bg.guest_team END, gt.team_id
		  FROM bwhv_games bg
		  JOIN games own ON own.id = bg.game_id
		  JOIN game_teams gt ON gt.game_id = own.id
		 WHERE bg.staffel_id = ? AND own.is_training = 0`, staffelID)
	if err != nil {
		return err
	}
	type own struct {
		name   string
		teamID int
	}
	var owns []own
	for rows.Next() {
		var o own
		if err := rows.Scan(&o.name, &o.teamID); err != nil {
			rows.Close()
			return err
		}
		owns = append(owns, o)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, o := range owns {
		p := place[o.name]
		if p < 1 {
			continue
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT OR IGNORE INTO result_announcements (kind, staffel_id, team_id, team_name, place)
			VALUES ('placement', ?, ?, ?, ?)`, staffelID, o.teamID, o.name, p); err != nil {
			return err
		}
	}
	return nil
}

// dateOnly kürzt einen als Timestamp gescannten DATE-Wert auf "2006-01-02"
// (Gotcha „SQLite DATE-Felder").
func dateOnly(s string) string {
	if len(s) > 10 {
		return s[:10]
	}
	return s
}
