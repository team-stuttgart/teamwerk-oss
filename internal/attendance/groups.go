package attendance

import (
	"context"
	"database/sql"
	"errors"
	appdb "github.com/team-stuttgart/teamwerk-oss/internal/db"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
	"net/http"
	"strconv"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
)

// Anwesenheitsauswertung für Übungsgruppen (kader.kind='practice').
//
// Eine Übungsgruppe hat keinen teams-Zwilling, ihre Trainings tragen
// team_id NULL. Die Team-Routen erreichen sie deshalb nie (Gate, siehe
// docs/agent/06-gotchas.md „Übungsgruppen"). Diese Routen holen die Fläche
// bewusst herein, indem sie auf kader_id ankern: gezählt werden nur Trainings
// mit ts.kader_id = Gruppe. Spiele gibt es für Gruppen nicht, und die
// Mannschafts- und Mitglieds-Statistik bleiben unverändert team-gebunden.

// groupStatsResponse ist die Antwortstruktur von
// GET /api/practice-groups/{id}/attendance-stats.
type groupStatsResponse struct {
	GroupID   int            `json:"group_id"`
	GroupName string         `json:"group_name"`
	SeasonID  int            `json:"season_id"`
	StartDate string         `json:"start_date"`
	EndDate   string         `json:"end_date"`
	Members   []memberCounts `json:"members"`
	Averages  averages       `json:"averages"`
}

// loadGroup liefert Name und Saison einer Übungsgruppe. Ein Mannschaftskader
// unter derselben ID gilt als nicht gefunden.
func (h *Handler) loadGroup(ctx context.Context, groupID int) (name string, seasonID int, err error) {
	err = h.db.QueryRowContext(ctx,
		`SELECT name, season_id FROM kader WHERE id = ? AND kind = 'practice'`,
		groupID).Scan(&name, &seasonID)
	return name, seasonID, err
}

// canSeeGroupStats spiegelt canSeeTeamStats: admin, sportliche_leitung,
// vorstand (alle Gruppen) oder Trainer der Gruppe (kader_staff) in der
// aktiven Saison.
func (h *Handler) canSeeGroupStats(ctx context.Context, claims *auth.Claims, groupID int) (bool, error) {
	if claims == nil {
		return false, nil
	}
	if seesAllStats(claims) {
		return true, nil
	}
	if !claims.CanAny(rights.Training, rights.Read) {
		return false, nil
	}
	var n int
	err := h.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM `+appdb.StaffOf(rights.Training, rights.Read)+` kt
		JOIN kader k ON k.id = kt.kader_id
		JOIN seasons s ON s.id = k.season_id AND s.is_active = 1
		JOIN members m ON m.id = kt.member_id AND m.user_id = ?
		WHERE kt.kader_id = ?`,
		claims.UserID, groupID).Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// authorizeGroup lädt die Gruppe und prüft das Leserecht. Bei false ist die
// Antwort bereits geschrieben.
func (h *Handler) authorizeGroup(w http.ResponseWriter, r *http.Request) (groupID int, name string, seasonID int, ok bool) {
	groupID, ok = httpx.PathID(r, "id")
	if !ok {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, nil)
		return 0, "", 0, false
	}
	name, seasonID, err := h.loadGroup(r.Context(), groupID)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return 0, "", 0, false
	}
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return 0, "", 0, false
	}
	allowed, err := h.canSeeGroupStats(r.Context(), auth.ClaimsFromCtx(r.Context()), groupID)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return 0, "", 0, false
	}
	if !allowed {
		httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden, nil)
		return 0, "", 0, false
	}
	return groupID, name, seasonID, true
}

// GetGroupStats — GET /api/practice-groups/{id}/attendance-stats
// Zählt die Trainings der Gruppe in ihrer eigenen Saison (eine Übungsgruppe
// gehört genau einer Saison, ?season= entfällt deshalb).
func (h *Handler) GetGroupStats(w http.ResponseWriter, r *http.Request) {
	groupID, name, groupSeason, ok := h.authorizeGroup(w, r)
	if !ok {
		return
	}
	seasonID, startDate, endDate, err := h.resolveSeason(r.Context(), strconv.Itoa(groupSeason))
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}

	memberJoin := `
		JOIN kader_members km ON km.member_id = m.id
		JOIN kader k ON k.id = km.kader_id AND k.id = ?`
	byID, order, err := h.loadTrainingCounts(r.Context(), memberJoin, "ts.kader_id = k.id", "",
		[]any{groupID, startDate, endDate})
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	members := make([]memberCounts, 0, len(order))
	for _, id := range order {
		members = append(members, *byID[id])
	}

	httpx.WriteJSON(w, http.StatusOK, groupStatsResponse{
		GroupID:   groupID,
		GroupName: name,
		SeasonID:  seasonID,
		StartDate: startDate,
		EndDate:   endDate,
		Members:   members,
		Averages:  computeAverages(members),
	})
}

// GetGroupOpen — GET /api/practice-groups/{id}/attendance-open
// Vergangene, nicht abgesagte Trainings der Gruppe ohne Erfassung, getrennt
// nach offen und ausgeschlossen (wie GetTeamOpen, ohne Spiele).
func (h *Handler) GetGroupOpen(w http.ResponseWriter, r *http.Request) {
	groupID, _, groupSeason, ok := h.authorizeGroup(w, r)
	if !ok {
		return
	}
	_, startDate, _, err := h.resolveSeason(r.Context(), strconv.Itoa(groupSeason))
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}

	rows, err := h.db.QueryContext(r.Context(), `
		SELECT ts.id, ts.date,
		       COALESCE(NULLIF(ts.title, ''), 'Training'),
		       ts.attendance_excluded
		FROM training_sessions ts
		WHERE ts.kader_id = ?
		  AND ts.status != 'cancelled'
		  AND date(ts.date) >= date(?)
		  AND date(ts.date) < date('now')
		  AND ts.attendance_tracked = 0
		ORDER BY ts.date, ts.id`,
		groupID, startDate)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	defer rows.Close()

	resp := openResponse{Open: []openItem{}, Excluded: []openItem{}}
	for rows.Next() {
		it := openItem{EventType: "training"}
		var excluded int
		if err := rows.Scan(&it.EventID, &it.Date, &it.Title, &excluded); err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
			return
		}
		if excluded == 1 {
			resp.Excluded = append(resp.Excluded, it)
		} else {
			resp.Open = append(resp.Open, it)
		}
	}
	if err := rows.Err(); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, resp)
}
