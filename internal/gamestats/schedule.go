package gamestats

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/team-stuttgart/teamwerk-oss/internal/bwhv"
	appdb "github.com/team-stuttgart/teamwerk-oss/internal/db"
	"github.com/team-stuttgart/teamwerk-oss/internal/timez"
)

// SaveSchedule schreibt Begegnungen und Tabellenstand einer Staffel.
//
// INVARIANTE: Diese Funktion legt NIEMALS eine Zeile in `games` an und ändert
// dort nichts. Der Staffel-Spielplan umfasst ~90 Begegnungen je Staffel,
// überwiegend fremder Vereine; als Termine würden sie in Spielplan,
// Dienst-Regeneration, iCal-Feed, RSVP und Anwesenheit lecken. Verknüpft wird
// nur in die andere Richtung: wo eine BWHV-Spielnummer einer vorhandenen
// games.external_id entspricht, wird bwhv_games.game_id gesetzt (design.md §7).
func (s *Store) SaveSchedule(ctx context.Context, staffelID int, sch *bwhv.Schedule) (changed int, err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	since := announceSince()

	for _, g := range sch.Games {
		gameID, err := lookupOwnGame(ctx, tx, g.GameNo)
		if err != nil {
			return 0, err
		}
		if gameID != nil {
			logTokenChange(ctx, tx, staffelID, g)
		}
		res, err := tx.ExecContext(ctx, `
			INSERT INTO bwhv_games (staffel_id, game_no, sgid, game_id, date, time,
				home_team, guest_team, home_goals, guest_goals,
				home_goals_ht, guest_goals_ht, hall_number, ticker_token)
			VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)
			ON CONFLICT (staffel_id, game_no) DO UPDATE SET
				sgid           = excluded.sgid,
				game_id        = COALESCE(excluded.game_id, bwhv_games.game_id),
				date           = excluded.date,
				time           = excluded.time,
				home_team      = excluded.home_team,
				guest_team     = excluded.guest_team,
				home_goals     = excluded.home_goals,
				guest_goals    = excluded.guest_goals,
				home_goals_ht  = excluded.home_goals_ht,
				guest_goals_ht = excluded.guest_goals_ht,
				hall_number    = excluded.hall_number
			WHERE bwhv_games.sgid           IS NOT excluded.sgid
			   OR bwhv_games.date           IS NOT excluded.date
			   OR bwhv_games.time           IS NOT excluded.time
			   OR bwhv_games.home_goals     IS NOT excluded.home_goals
			   OR bwhv_games.guest_goals    IS NOT excluded.guest_goals
			   OR bwhv_games.home_goals_ht  IS NOT excluded.home_goals_ht
			   OR bwhv_games.guest_goals_ht IS NOT excluded.guest_goals_ht
			   OR bwhv_games.home_team      IS NOT excluded.home_team
			   OR bwhv_games.guest_team     IS NOT excluded.guest_team`,
			staffelID, g.GameNo, g.SGID, gameID, g.Date, g.Time,
			g.HomeTeam, g.GuestTeam, g.HomeGoals, g.GuestGoals,
			g.HomeGoalsHT, g.GuestGoalsHT, g.HallNumber, g.Token)
		if err != nil {
			return 0, err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			changed++
		}
		// Das Ticker-Token steht außerhalb des Upserts: es gehört nicht zur
		// Änderungserkennung (ein neues Token allein ist kein Broadcast wert),
		// und es wird nur gesetzt, nie geleert — der Dienst nimmt es in der
		// Halbzeitpause zurück, der Ticker soll danach weiter abfragbar bleiben.
		if g.Token != "" {
			if _, err := tx.ExecContext(ctx,
				`UPDATE bwhv_games SET ticker_token = ? WHERE staffel_id = ? AND game_no = ? AND ticker_token <> ?`,
				g.Token, staffelID, g.GameNo, g.Token); err != nil {
				return 0, err
			}
		}
		// Gemeldet wird erst mit freigegebenem Spielbericht (sgid): die
		// Schnittstelle liefert den Spielstand schon während der Partie, ein
		// Zwischenstand wäre kein Endstand. Einmaligkeit sichert
		// result_announcements.bwhv_game_id UNIQUE, nicht ein Vorher-Nachher-Vergleich.
		if g.Played() && strings.TrimSpace(g.SGID) != "" && g.Date >= since {
			if err := announceResult(ctx, tx, staffelID, g.GameNo); err != nil {
				return 0, err
			}
		}
	}
	if err := announcePlacements(ctx, tx, staffelID, sch.Table); err != nil {
		return 0, err
	}

	tableJSON, err := json.Marshal(sch.Table)
	if err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE bwhv_staffeln SET table_json = ?, polled_at = ? WHERE id = ?`,
		string(tableJSON), clock().UTC().Format(time.RFC3339), staffelID); err != nil {
		return 0, err
	}
	return changed, tx.Commit()
}

// logTokenChange protokolliert für eigene Begegnungen, wann der Dienst das
// Ticker-Token liefert, wechselt oder zurücknimmt (Halbzeitpause), samt Live-Flag
// und Stand der Spielplan-Antwort. Zeile event="ticker_diag" source="ps": zeigt im
// Betrieb, wie sich Token und Stand im Spielplan tatsächlich verhalten. Läuft vor
// dem Upsert, damit der gespeicherte Wert noch der alte ist.
func logTokenChange(ctx context.Context, tx *sql.Tx, staffelID int, g bwhv.Game) {
	var stored string
	err := tx.QueryRowContext(ctx,
		`SELECT ticker_token FROM bwhv_games WHERE staffel_id = ? AND game_no = ?`, staffelID, g.GameNo).Scan(&stored)
	if err != nil && err != sql.ErrNoRows {
		return
	}
	var change string
	switch {
	case g.Token != "" && stored == "":
		change = "erhalten"
	case g.Token != "" && g.Token != stored:
		change = "gewechselt"
	case g.Token == "" && stored != "" && inTickerRange(g):
		change = "nicht_geliefert"
	default:
		return
	}
	slog.Info("bwhv: Ticker-Diagnose", "event", "ticker_diag", "source", "ps", "game_no", g.GameNo,
		"token_change", change, "ps_live", g.Live, "ps_sgid_set", g.SGID != "",
		"ps_score", scoreText(g.HomeGoals, g.GuestGoals), "stored_token_known", stored != "")
}

// inTickerRange: Anwurf erreicht und höchstens TickerPollMax + 1 h her. Außerhalb
// ist ein fehlendes Token der Normalfall und keine Zeile wert.
func inTickerRange(g bwhv.Game) bool {
	if g.Time == "" {
		return false
	}
	since := clock().Sub(timez.ParseDT(g.Date, g.Time, timez.Berlin()))
	return since >= 0 && since <= TickerPollMax+time.Hour
}

func scoreText(h, g *int) string {
	if h == nil || g == nil {
		return ""
	}
	return strconv.Itoa(*h) + ":" + strconv.Itoa(*g)
}

// lookupOwnGame sucht ein eigenes Spiel über die BWHV-Spielnummer. Das ist der
// einzige Berührungspunkt mit `games` — und er ist lesend.
func lookupOwnGame(ctx context.Context, tx *sql.Tx, gameNo string) (any, error) {
	var id int
	err := tx.QueryRowContext(ctx,
		`SELECT id FROM games WHERE external_id = ? LIMIT 1`, gameNo).Scan(&id)
	switch {
	case err == sql.ErrNoRows:
		return nil, nil
	case err != nil:
		return nil, err
	}
	return id, nil
}

// StaffelTable liest den gespeicherten Tabellenstand.
func (s *Store) StaffelTable(ctx context.Context, staffelID int) ([]bwhv.TableRow, error) {
	var raw string
	err := s.db.QueryRowContext(ctx,
		`SELECT table_json FROM bwhv_staffeln WHERE id = ?`, staffelID).Scan(&raw)
	if err != nil {
		return nil, err
	}
	if raw == "" {
		return nil, nil
	}
	var rows []bwhv.TableRow
	if err := json.Unmarshal([]byte(raw), &rows); err != nil {
		return nil, err
	}
	return rows, nil
}

// ScheduleGame ist eine gespeicherte Begegnung.
type ScheduleGame struct {
	ID           int
	StaffelID    int
	GameNo       string
	SGID         string
	GameID       *int
	Date         string
	Time         string
	HomeTeam     string
	GuestTeam    string
	HomeGoals    *int
	GuestGoals   *int
	HomeGoalsHT  *int
	GuestGoalsHT *int
	HallNumber   string
	// Venue ist die zur Hallennummer gehörende Halle aus /veranstaltungsorte;
	// nil, wenn keine Halle diese Nummer trägt (fremde Hallen, die der
	// Hallenimport nie gesehen hat) — dann zeigt die Oberfläche nur die Nummer.
	Venue     *ScheduleVenue
	HasReport bool
}

// ScheduleVenue trägt die Felder, die ein Karten-Link braucht.
type ScheduleVenue struct {
	Name       string   `json:"name"`
	Street     string   `json:"street"`
	City       string   `json:"city"`
	PostalCode string   `json:"postal_code"`
	Latitude   *float64 `json:"latitude,omitempty"`
	Longitude  *float64 `json:"longitude,omitempty"`
}

// scheduleFrom ist die gemeinsame FROM-Klausel. Die Hallennummer ist nur über
// einen Partial-Unique-Index eindeutig (venues.hall_number, Migration 042) —
// der LEFT JOIN kann deshalb nie eine Begegnung verdoppeln.
const scheduleFrom = `bwhv_games g LEFT JOIN venues v ON v.hall_number = g.hall_number AND g.hall_number <> ''`

const scheduleCols = `g.id, g.staffel_id, g.game_no, g.sgid, g.game_id, g.date, g.time,
	g.home_team, g.guest_team, g.home_goals, g.guest_goals,
	g.home_goals_ht, g.guest_goals_ht, g.hall_number,
	v.name, v.street, v.city, v.postal_code, v.latitude, v.longitude,
	EXISTS (SELECT 1 FROM bwhv_reports r WHERE r.bwhv_game_id = g.id AND r.state = 'parsed')`

func scanScheduleGames(rows *sql.Rows) ([]ScheduleGame, error) {
	defer rows.Close()
	var out []ScheduleGame
	for rows.Next() {
		var g ScheduleGame
		var gameID sql.NullInt64
		var vName, vStreet, vCity, vPostal sql.NullString
		var vLat, vLon sql.NullFloat64
		if err := rows.Scan(&g.ID, &g.StaffelID, &g.GameNo, &g.SGID, &gameID, &g.Date, &g.Time,
			&g.HomeTeam, &g.GuestTeam, &g.HomeGoals, &g.GuestGoals,
			&g.HomeGoalsHT, &g.GuestGoalsHT, &g.HallNumber,
			&vName, &vStreet, &vCity, &vPostal, &vLat, &vLon, &g.HasReport); err != nil {
			return nil, err
		}
		if vName.Valid {
			g.Venue = &ScheduleVenue{Name: vName.String, Street: vStreet.String,
				City: vCity.String, PostalCode: vPostal.String,
				Latitude: appdb.FloatPtr(vLat), Longitude: appdb.FloatPtr(vLon)}
		}
		if gameID.Valid {
			id := int(gameID.Int64)
			g.GameID = &id
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

// StaffelGames liefert den kompletten Spielplan einer Staffel.
func (s *Store) StaffelGames(ctx context.Context, staffelID int) ([]ScheduleGame, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+scheduleCols+` FROM `+scheduleFrom+` WHERE g.staffel_id = ? ORDER BY g.date, g.time, g.game_no`,
		staffelID)
	if err != nil {
		return nil, err
	}
	return scanScheduleGames(rows)
}

// GameByID liefert eine einzelne Begegnung.
func (s *Store) GameByID(ctx context.Context, id int) (*ScheduleGame, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+scheduleCols+` FROM `+scheduleFrom+` WHERE g.id = ?`, id)
	if err != nil {
		return nil, err
	}
	list, err := scanScheduleGames(rows)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, sql.ErrNoRows
	}
	return &list[0], nil
}

// BwhvGameForGame löst einen TeamWERK-Spieltermin auf die zugehörige
// BWHV-Begegnung auf.
func (s *Store) BwhvGameForGame(ctx context.Context, gameID int) (int, error) {
	var id int
	err := s.db.QueryRowContext(ctx,
		`SELECT id FROM bwhv_games WHERE game_id = ? LIMIT 1`, gameID).Scan(&id)
	return id, err
}
