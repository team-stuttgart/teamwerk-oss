package development

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
)

// TrainingGoal ist das aktuelle Entwicklungsziel eines Spielers im Training.
type TrainingGoal struct {
	MemberID int    `json:"member_id"`
	Name     string `json:"name"`
	Goal     string `json:"goal"`
	Present  bool   `json:"present"`
}

// GetTrainingGoals — GET /api/training-sessions/{id}/development-goals: die
// Ziele der Spieler des Kaders, die anwesend sind (Anwesenheit erfasst) bzw.
// zugesagt haben (ohne Rückmeldung gilt die Voreinstellung des Trainings). Nur Spieler mit Ziel.
// Tier: spielerentwicklung: read (irgendwo), Objekt: Kader des Trainings;
// ohne Recht dort 404.
func (h *Handler) GetTrainingGoals(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, ok := httpx.PathID(r, "id")
	if !ok {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, nil)
		return
	}
	var kader sql.NullInt64
	var tracked bool
	var defPlayers, defExtended string
	err := h.db.QueryRowContext(ctx, `SELECT kader_id, attendance_tracked, rsvp_default_players, rsvp_default_extended
		FROM training_sessions WHERE id = ?`, id).Scan(&kader, &tracked, &defPlayers, &defExtended)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !kader.Valid) {
		notFound(w, r)
		return
	}
	if err != nil {
		internal(w, r, err)
		return
	}
	kaderID := int(kader.Int64)
	if kaderAccess(auth.ClaimsFromCtx(ctx), kaderID) == accessNone {
		notFound(w, r)
		return
	}
	rows, err := h.db.QueryContext(ctx, `
		SELECT m.id, m.first_name || ' ' || m.last_name, pdp.current_goal,
			COALESCE(ta.present, 0), tr.status, p.extended
		FROM (SELECT member_id, 0 AS extended FROM kader_members WHERE kader_id = ?
		      UNION SELECT member_id, 1 FROM kader_extended_members WHERE kader_id = ?
		        AND member_id NOT IN (SELECT member_id FROM kader_members WHERE kader_id = ?)) p
		JOIN members m ON m.id = p.member_id
		JOIN player_development_profiles pdp ON pdp.member_id = m.id AND trim(pdp.current_goal) <> ''
		LEFT JOIN training_attendances ta ON ta.training_id = ? AND ta.member_id = m.id
		LEFT JOIN training_responses tr ON tr.training_id = ? AND tr.member_id = m.id
		WHERE m.status <> 'ausgetreten'
		ORDER BY m.last_name, m.first_name, m.id`, kaderID, kaderID, kaderID, id, id)
	if err != nil {
		internal(w, r, err)
		return
	}
	defer rows.Close()
	out := []TrainingGoal{}
	for rows.Next() {
		var g TrainingGoal
		var status sql.NullString
		var extended bool
		if err := rows.Scan(&g.MemberID, &g.Name, &g.Goal, &g.Present, &status, &extended); err != nil {
			internal(w, r, err)
			return
		}
		var coming bool
		switch {
		case tracked:
			coming = g.Present
		case status.Valid:
			coming = status.String == "confirmed"
		case extended:
			coming = defExtended == "confirmed"
		default:
			coming = defPlayers == "confirmed"
		}
		if coming {
			out = append(out, g)
		}
	}
	if err := rows.Err(); err != nil {
		internal(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": out, "attendance_tracked": tracked})
}
