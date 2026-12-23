package dutynudge

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/team-stuttgart/teamwerk-oss/internal/dutyfairness"
)

// target ist ein Konto, das eingeladen werden darf, mit den Teams, in denen
// eine seiner Positionen (Kind oder eigenes Mitglied) unter der Schwelle liegt.
type target struct {
	UserID int
	Teams  []int
}

// belowThreshold: Teams je Konto, in denen eine verbundene Position unter
// Schwelle% des Solls liegt (geleistet + eingetragen). Teams ohne Soll zählen nicht.
func belowThreshold(snap *dutyfairness.Snapshot, pct int) map[int][]int {
	out := map[int][]int{}
	for _, tid := range snap.TeamOrder {
		team := snap.Teams[tid]
		if team.Soll <= 0 {
			continue
		}
		limit := float64(pct) / 100 * team.Soll
		for _, pos := range team.Members {
			if dutyfairness.Round2(pos.Geleistet+pos.Vorhersage) >= dutyfairness.Round2(limit) {
				continue
			}
			for _, uid := range snap.AccountsOf(pos.Member.MemberID) {
				if !slices.Contains(out[uid], tid) {
					out[uid] = append(out[uid], tid)
				}
			}
		}
	}
	return out
}

// findTargets wendet auf die Konten unter der Schwelle die Filter an:
// login-fähig, nicht geschlossen, keine ausgenommene Funktion am eigenen
// Mitglied und — mit since — keine Einladung seit since. Ergebnis nach user_id.
func findTargets(ctx context.Context, db *sql.DB, snap *dutyfairness.Snapshot, st Settings, since *time.Time) ([]target, error) {
	below := belowThreshold(snap, st.ThresholdPct)
	if len(below) == 0 {
		return nil, nil
	}
	ids := make([]int, 0, len(below))
	for uid := range below {
		ids = append(ids, uid)
	}
	idsJSON, _ := json.Marshal(ids)
	exemptJSON, _ := json.Marshal(dedupe(st.ExemptFunctions))

	q := `
		SELECT u.id FROM users u
		WHERE u.id IN (SELECT value FROM json_each(?))
		  AND u.can_login = 1 AND u.closed_at IS NULL
		  AND NOT EXISTS (
			SELECT 1 FROM members m
			JOIN member_club_functions mcf ON mcf.member_id = m.id
			JOIN club_functions cf ON cf.key = mcf.function AND cf.archived_at IS NULL
			WHERE m.user_id = u.id AND mcf.function IN (SELECT value FROM json_each(?))
		  )`
	args := []any{string(idsJSON), string(exemptJSON)}
	if since != nil {
		q += ` AND NOT EXISTS (SELECT 1 FROM duty_nudges dn WHERE dn.user_id = u.id AND dn.created_at > ?)`
		args = append(args, since.UTC().Format("2006-01-02 15:04:05"))
	}
	q += ` ORDER BY u.id`
	rows, err := db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("dutynudge targets: %w", err)
	}
	defer rows.Close()
	var out []target
	for rows.Next() {
		var uid int
		if err := rows.Scan(&uid); err != nil {
			return nil, fmt.Errorf("dutynudge targets scan: %w", err)
		}
		teams := slices.Clone(below[uid])
		slices.Sort(teams)
		out = append(out, target{UserID: uid, Teams: teams})
	}
	return out, rows.Err()
}

// activeSeason liefert die aktive Saison (0 = keine).
func activeSeason(ctx context.Context, db *sql.DB) (int, error) {
	var id int
	err := db.QueryRowContext(ctx, `SELECT id FROM seasons WHERE is_active = 1 LIMIT 1`).Scan(&id)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return id, err
}
