package games

import (
	"context"
	"database/sql"
	"strings"

	appdb "github.com/team-stuttgart/teamwerk-oss/internal/db"
)

// rsvpCounts sind die drei Kopfzähler eines Spiels (Zusage, Absage, Vielleicht).
type rsvpCounts struct{ confirmed, declined, maybe int }

// rsvpCountsFor rechnet die Kopfzähler für viele Spiele in einem Statement.
// Semantik identisch zu gameRsvpCountCols (die GetGame weiter je Spiel nutzt):
// explizite Antworten ohne Stab, dazu je nach rsvp_default_players/_extended
// die Stamm- bzw. nur-erweiterten Kader-Mitglieder ohne Antwort; 'none' und
// Vielleicht haben keine Voreinstellung. Stab, Stamm- und erweiterter Kader
// beziehen sich auf die Kader aller Teams des Spiels in dessen Saison.
//
// Als korrelierte Spalten liefen dieselben Zähler je Ergebniszeile (bei
// ListGames vor dem LIMIT für alle Treffer) und materialisierten den Stab
// jedes Mal neu — Saisonliste eines Funktionsträgers: mehrere Sekunden.
// Spiele ohne Antworten und ohne Voreinstellungs-Treffer fehlen in der Map.
func rsvpCountsFor(ctx context.Context, db *sql.DB, gameIDs []int) (map[int]rsvpCounts, error) {
	out := make(map[int]rsvpCounts, len(gameIDs))
	if len(gameIDs) == 0 {
		return out, nil
	}
	args := make([]any, len(gameIDs))
	for i, id := range gameIDs {
		args[i] = id
	}
	rows, err := db.QueryContext(ctx, `
		WITH gs AS (
		  SELECT id, season_id, rsvp_default_players AS dp, rsvp_default_extended AS de
		  FROM games WHERE id IN (?`+strings.Repeat(",?", len(gameIDs)-1)+`)
		),
		gk AS MATERIALIZED (
		  SELECT DISTINCT gs.id AS game_id, k.id AS kader_id
		  FROM gs
		  JOIN game_teams gt ON gt.game_id = gs.id
		  JOIN kader k ON k.team_id = gt.team_id AND k.season_id = gs.season_id
		),
		staff AS MATERIALIZED (
		  SELECT DISTINCT gk.game_id, kt.member_id
		  FROM gk JOIN `+appdb.AllStaff+` kt ON kt.kader_id = gk.kader_id
		),
		reg AS MATERIALIZED (
		  SELECT DISTINCT gk.game_id, km.member_id
		  FROM gk JOIN kader_members km ON km.kader_id = gk.kader_id
		),
		ext AS MATERIALIZED (
		  SELECT DISTINCT gk.game_id, kem.member_id
		  FROM gk JOIN kader_extended_members kem ON kem.kader_id = gk.kader_id
		),
		resp AS MATERIALIZED (
		  SELECT gr.game_id, gr.member_id, gr.status
		  FROM game_responses gr JOIN gs ON gs.id = gr.game_id
		)
		SELECT r.game_id, r.status, COUNT(*)
		FROM resp r
		WHERE NOT EXISTS (SELECT 1 FROM staff s WHERE s.game_id = r.game_id AND s.member_id = r.member_id)
		GROUP BY r.game_id, r.status
		UNION ALL
		SELECT gs.id, gs.dp, COUNT(*)
		FROM gs JOIN reg ON reg.game_id = gs.id
		WHERE gs.dp IN ('confirmed', 'declined')
		  AND NOT EXISTS (SELECT 1 FROM resp r WHERE r.game_id = reg.game_id AND r.member_id = reg.member_id)
		  AND NOT EXISTS (SELECT 1 FROM staff s WHERE s.game_id = reg.game_id AND s.member_id = reg.member_id)
		GROUP BY gs.id
		UNION ALL
		SELECT gs.id, gs.de, COUNT(*)
		FROM gs JOIN ext ON ext.game_id = gs.id
		WHERE gs.de IN ('confirmed', 'declined')
		  AND NOT EXISTS (SELECT 1 FROM resp r WHERE r.game_id = ext.game_id AND r.member_id = ext.member_id)
		  AND NOT EXISTS (SELECT 1 FROM reg WHERE reg.game_id = ext.game_id AND reg.member_id = ext.member_id)
		  AND NOT EXISTS (SELECT 1 FROM staff s WHERE s.game_id = ext.game_id AND s.member_id = ext.member_id)
		GROUP BY gs.id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var gameID, n int
		var status string
		if err := rows.Scan(&gameID, &status, &n); err != nil {
			return nil, err
		}
		c := out[gameID]
		switch status {
		case "confirmed":
			c.confirmed += n
		case "declined":
			c.declined += n
		case "maybe":
			c.maybe += n
		}
		out[gameID] = c
	}
	return out, rows.Err()
}
