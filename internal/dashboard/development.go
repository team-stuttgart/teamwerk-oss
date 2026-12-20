package dashboard

import (
	"context"
	"log/slog"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
)

// DevelopmentRound ist eine offene Bewertungsrunde für die Startseiten-Karte
// „Spielerentwicklung“ (Change spielerentwicklung-integration). Nur Runden
// in Kadern, in denen der Nutzer spielerentwicklung: write hat.
type DevelopmentRound struct {
	RoundID int `json:"roundId"`
	KaderID int `json:"kaderId"`
	// TeamID: Ziel des Links Mein Team › Entwicklung (spielerentwicklung-integriert).
	TeamID      int    `json:"teamId"`
	KaderName   string `json:"kaderName"`
	Title       string `json:"title"`
	HeldOn      string `json:"heldOn"`
	OwnAssessed int    `json:"ownAssessed"`
	Players     int    `json:"players"`
}

// queryDevelopmentRounds liefert die offenen Runden der aktiven Saison, die
// der Nutzer bewerten darf. Fehler werden geloggt; die Karte entfällt dann.
func (h *Handler) queryDevelopmentRounds(ctx context.Context, claims *auth.Claims, seasonID int) []DevelopmentRound {
	out := []DevelopmentRound{}
	if claims == nil || !claims.CanAny(rights.Spielerentwicklung, rights.Write) {
		return out
	}
	rows, err := h.db.QueryContext(ctx, `
		SELECT r.id, r.kader_id, COALESCE(k.team_id, 0), COALESCE(k.name, k.age_class || ' ' ||
			CASE k.gender WHEN 'm' THEN 'männlich' WHEN 'f' THEN 'weiblich' ELSE 'gemischt' END), r.title, r.held_on,
			(SELECT COUNT(DISTINCT a.member_id) FROM development_assessments a
			  WHERE a.round_id = r.id AND a.rater_user_id = ?
			    AND (a.member_id IN (SELECT member_id FROM kader_members WHERE kader_id = r.kader_id)
			      OR a.member_id IN (SELECT member_id FROM kader_extended_members WHERE kader_id = r.kader_id))),
			(SELECT COUNT(*) FROM members m WHERE m.status <> 'ausgetreten' AND (
				m.id IN (SELECT member_id FROM kader_members WHERE kader_id = r.kader_id)
				OR m.id IN (SELECT member_id FROM kader_extended_members WHERE kader_id = r.kader_id)))
		FROM development_rounds r
		JOIN kader k ON k.id = r.kader_id
		WHERE r.status = 'open' AND k.season_id = ? AND k.kind = 'team'
		ORDER BY r.held_on, r.id`, claims.UserID, seasonID)
	if err != nil {
		slog.Error("dashboard: Spielerentwicklung", "err", err)
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var d DevelopmentRound
		if err := rows.Scan(&d.RoundID, &d.KaderID, &d.TeamID, &d.KaderName, &d.Title, &d.HeldOn, &d.OwnAssessed, &d.Players); err != nil {
			slog.Error("dashboard: Spielerentwicklung", "err", err)
			return out
		}
		if !claims.CanInKader(rights.Spielerentwicklung, rights.Write, d.KaderID) {
			continue
		}
		if len(d.HeldOn) > 10 {
			d.HeldOn = d.HeldOn[:10]
		}
		out = append(out, d)
	}
	return out
}
