package db

import (
	"context"
	"database/sql"
	"slices"
)

// Rangstufen der Mannschaften eines Accounts — die Reihenfolge, in der
// Mannschaftsfilter und -auswahlen sie anbieten (Change
// mannschaften-eigene-zuerst). Kleinere Zahl = weiter oben. Innerhalb einer
// Stufe bleibt die kanonische Reihenfolge (Altersklasse, Geschlecht, Nummer)
// des Aufrufers erhalten.
const (
	// TeamRankOwn: eigene Hauptmannschaften — das eigene Mitglied steht im
	// Stammkader oder trägt eine Mannschaftsfunktion (kader_staff, z. B.
	// Trainer). Ein Trainer sieht seine trainierten Mannschaften damit vor
	// denen seiner Kinder.
	TeamRankOwn = 0
	// TeamRankChild: Stammkader der eigenen Kinder (family_links).
	TeamRankChild = 1
	// TeamRankExtended: Nebenmannschaften — eigenes Mitglied oder Kind im
	// erweiterten Kader (Aushilfe). Ausgetretene zählen nicht (wie
	// TeamsExtended).
	TeamRankExtended = 2
	// TeamRankOther: keine eigene Verbindung (vereinsweite Sicht).
	TeamRankOther = 3
)

// teamRankSQL liefert je Team der aktiven Saison die beste Rangstufe des
// Accounts `?` (fünf Platzhalter, alle userID).
const teamRankSQL = `
	SELECT team_id, MIN(rnk) FROM (
		SELECT k.team_id, 0 AS rnk FROM kader_members km
		JOIN kader k ON k.id = km.kader_id
		JOIN members m ON m.id = km.member_id
		WHERE m.user_id = ?
		  AND k.team_id IS NOT NULL AND k.season_id = (SELECT id FROM seasons WHERE is_active = 1)
		UNION ALL
		SELECT k.team_id, 0 FROM ` + AllStaff + ` ks
		JOIN kader k ON k.id = ks.kader_id
		JOIN members m ON m.id = ks.member_id
		WHERE m.user_id = ?
		  AND k.team_id IS NOT NULL AND k.season_id = (SELECT id FROM seasons WHERE is_active = 1)
		UNION ALL
		SELECT k.team_id, 1 FROM kader_members km
		JOIN kader k ON k.id = km.kader_id
		WHERE km.member_id IN (SELECT member_id FROM family_links WHERE parent_user_id = ?)
		  AND k.team_id IS NOT NULL AND k.season_id = (SELECT id FROM seasons WHERE is_active = 1)
		UNION ALL
		SELECT k.team_id, 2 FROM kader_extended_members kem
		JOIN kader k ON k.id = kem.kader_id
		JOIN members m ON m.id = kem.member_id
		WHERE m.status <> 'ausgetreten'
		  AND (m.user_id = ? OR m.id IN (SELECT member_id FROM family_links WHERE parent_user_id = ?))
		  AND k.team_id IS NOT NULL AND k.season_id = (SELECT id FROM seasons WHERE is_active = 1)
	) GROUP BY team_id`

// UserTeamRanks liefert die Rangstufe je Team (aktive Saison), mit dem der
// Account verbunden ist. Teams ohne Eintrag haben TeamRankOther.
func UserTeamRanks(ctx context.Context, db *sql.DB, userID int) (map[int]int, error) {
	rows, err := db.QueryContext(ctx, teamRankSQL, userID, userID, userID, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ranks := map[int]int{}
	for rows.Next() {
		var teamID, rank int
		if err := rows.Scan(&teamID, &rank); err != nil {
			return nil, err
		}
		ranks[teamID] = rank
	}
	return ranks, rows.Err()
}

// SortByTeamRank sortiert items stabil nach der Rangstufe ihres Teams; die
// bisherige Reihenfolge bleibt innerhalb einer Stufe erhalten.
func SortByTeamRank[T any](items []T, ranks map[int]int, teamID func(T) int) {
	slices.SortStableFunc(items, func(a, b T) int {
		return TeamRankOf(ranks, teamID(a)) - TeamRankOf(ranks, teamID(b))
	})
}

// TeamRankOf liefert die Stufe eines Teams aus UserTeamRanks; ohne Eintrag
// (oder ranks == nil) TeamRankOther.
func TeamRankOf(ranks map[int]int, teamID int) int {
	if r, ok := ranks[teamID]; ok {
		return r
	}
	return TeamRankOther
}
