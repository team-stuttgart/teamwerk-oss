package scoreboard

import (
	"context"
	"database/sql"
	"time"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	appdb "github.com/team-stuttgart/teamwerk-oss/internal/db"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
	"github.com/team-stuttgart/teamwerk-oss/internal/timez"
)

// canOperate meldet, ob der Aufrufer die Tafel dieses Spiels bedienen darf:
//   - Zeitnehmer: eine Dienst-Zuweisung (assigned/fulfilled) für genau dieses Spiel auf
//     einem Diensttyp mit grants_scoreboard = 1 (Vorbild videos.CanUploadForGameViaDuty;
//     das Recht hängt am Merkmal, nie am Namen „Zeitnehmer“). cash_substitute zählt
//     nicht: wer den Dienst durch Geld abgelöst hat, bedient nicht (wie bei matchreports),
//   - vereinsweit Spiele schreiben (Seed: vorstand, sportliche_leitung; plus admin),
//   - Trainer einer beteiligten Mannschaft (Notausgang, wenn niemand eingeteilt ist).
func (h *Handler) canOperate(ctx context.Context, claims *auth.Claims, gameID int) (bool, error) {
	if claims == nil {
		return false, nil
	}
	if claims.Can(rights.Spielbetrieb, rights.Write) {
		return true, nil
	}
	var n int
	if err := h.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM duty_assignments da
		JOIN duty_slots ds ON ds.id = da.duty_slot_id
		JOIN duty_types dt ON dt.id = ds.duty_type_id
		WHERE da.user_id = ? AND ds.game_id = ? AND dt.grants_scoreboard = 1
		  AND da.status IN ('assigned','fulfilled')`,
		claims.UserID, gameID).Scan(&n); err != nil {
		return false, err
	}
	if n > 0 {
		return true, nil
	}
	if !claims.CanAny(rights.Spielbetrieb, rights.Write) {
		return false, nil
	}
	err := h.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM `+appdb.StaffMembershipsOf(rights.Spielbetrieb, rights.Write)+` trm
		JOIN members m ON m.id = trm.member_id AND m.user_id = ?
		JOIN game_teams gt ON gt.team_id = trm.team_id AND gt.game_id = ?`,
		claims.UserID, gameID).Scan(&n)
	return n > 0, err
}

// closedAt meldet, ob die Tafel abgeschlossen ist: ab dem Tag nach dem
// Spieldatum (Zeitzone des Vereins) ist sie schreibgeschützt, auch für admin.
// games.date kommt als ISO-Zeitstempel, verglichen wird nur der Tag.
func closedAt(gameDate string, now time.Time) bool {
	if len(gameDate) < 10 {
		return false
	}
	return now.In(timez.Berlin()).Format("2006-01-02") > gameDate[:10]
}

// scan-Helfer: ein Zeitstempel der Tafel-Tabellen (UTC, „2006-01-02 15:04:05“).
const dbTime = "2006-01-02 15:04:05"

func parseDBTime(ns sql.NullString) (time.Time, bool) {
	if !ns.Valid || ns.String == "" {
		return time.Time{}, false
	}
	t, err := time.ParseInLocation(dbTime, ns.String, time.UTC)
	if err != nil {
		t, err = time.Parse(time.RFC3339, ns.String)
		if err != nil {
			return time.Time{}, false
		}
	}
	return t.UTC(), true
}
