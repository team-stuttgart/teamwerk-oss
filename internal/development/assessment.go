package development

import (
	"net/http"
	"strconv"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
)

// RaterColumn ist die Bewertung eines Bewertenden für einen Spieler.
type RaterColumn struct {
	UserID      int            `json:"user_id"`
	Name        string         `json:"name"`
	Own         bool           `json:"own"`
	Observation string         `json:"observation"`
	NextGoal    string         `json:"next_goal"`
	UpdatedAt   string         `json:"updated_at"`
	Scores      map[string]int `json:"scores"`
}

// playerInRound prüft Runde (Recht) und Spieler (im Kader). Bei false ist
// die Antwort geschrieben.
func (h *Handler) playerInRound(w http.ResponseWriter, r *http.Request, need access) (Round, access, int, bool) {
	rd, a, ok := h.roundFor(w, r, need)
	if !ok {
		return rd, a, 0, false
	}
	memberID, ok := httpx.PathID(r, "memberId")
	if !ok {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, nil)
		return rd, a, 0, false
	}
	in, err := h.inKader(r.Context(), rd.KaderID, memberID)
	if err != nil {
		internal(w, r, err)
		return rd, a, 0, false
	}
	if !in {
		notFound(w, r)
		return rd, a, 0, false
	}
	return rd, a, memberID, true
}

// GetPlayerAssessments — GET /api/development-rounds/{id}/players/{memberId}:
// alle Spalten der Bewertenden samt Durchschnitten. Tier: spielerentwicklung:
// read (irgendwo), Objekt: Kader der Runde, Spieler im Kader.
func (h *Handler) GetPlayerAssessments(w http.ResponseWriter, r *http.Request) {
	rd, a, memberID, ok := h.playerInRound(w, r, accessRead)
	if !ok {
		return
	}
	ctx := r.Context()
	claims := auth.ClaimsFromCtx(ctx)
	var name string
	if err := h.db.QueryRowContext(ctx, `SELECT first_name || ' ' || last_name FROM members WHERE id = ?`, memberID).Scan(&name); err != nil {
		internal(w, r, err)
		return
	}
	comps, err := h.roundCompetencies(ctx, rd.ID)
	if err != nil {
		internal(w, r, err)
		return
	}
	rows, err := h.db.QueryContext(ctx, `SELECT a.id, a.rater_user_id, `+raterNameSQL("a.rater_user_id")+`,
		a.observation, a.next_goal, a.updated_at
		FROM development_assessments a WHERE a.round_id = ? AND a.member_id = ?
		ORDER BY a.rater_user_id = ? DESC, 3, a.rater_user_id`, rd.ID, memberID, claims.UserID)
	if err != nil {
		internal(w, r, err)
		return
	}
	cols := []RaterColumn{}
	byAssessment := map[int]int{}
	for rows.Next() {
		var id int
		var c RaterColumn
		if err := rows.Scan(&id, &c.UserID, &c.Name, &c.Observation, &c.NextGoal, &c.UpdatedAt); err != nil {
			rows.Close()
			internal(w, r, err)
			return
		}
		c.Own = c.UserID == claims.UserID
		c.Scores = map[string]int{}
		byAssessment[id] = len(cols)
		cols = append(cols, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		internal(w, r, err)
		return
	}
	srows, err := h.db.QueryContext(ctx, `SELECT s.assessment_id, s.competency_id, s.score FROM development_scores s
		JOIN development_assessments a ON a.id = s.assessment_id WHERE a.round_id = ? AND a.member_id = ?`, rd.ID, memberID)
	if err != nil {
		internal(w, r, err)
		return
	}
	var all []score
	for srows.Next() {
		var aid, cid, v int
		if err := srows.Scan(&aid, &cid, &v); err != nil {
			srows.Close()
			internal(w, r, err)
			return
		}
		if i, ok := byAssessment[aid]; ok {
			cols[i].Scores[strconv.Itoa(cid)] = v
			all = append(all, score{RoundID: rd.ID, RaterUserID: cols[i].UserID, CompetencyID: cid, Value: v})
		}
	}
	srows.Close()
	if err := srows.Err(); err != nil {
		internal(w, r, err)
		return
	}
	sum := summarize(all)
	avgs := map[string]float64{}
	for c, v := range sum.PerCompetency {
		avgs[strconv.Itoa(c)] = v
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"round":        rd,
		"member":       map[string]any{"id": memberID, "name": name},
		"competencies": comps,
		"raters":       cols,
		"averages":     avgs,
		"overall":      sum.Overall,
		"can_rate":     a == accessWrite && rd.Status == "open",
	})
}

type assessmentInput struct {
	Scores      map[string]int `json:"scores"`
	Observation string         `json:"observation"`
	NextGoal    string         `json:"next_goal"`
}

// PutAssessment — PUT /api/development-rounds/{id}/players/{memberId}/assessment:
// die eigene Spalte des Aufrufers ersetzen. Ohne Werte und Texte wird sie
// zurückgezogen. Tier: spielerentwicklung: write (irgendwo), Objekt: Kader
// der Runde, Spieler im Kader; geschlossene Runde → 409.
func (h *Handler) PutAssessment(w http.ResponseWriter, r *http.Request) {
	rd, _, memberID, ok := h.playerInRound(w, r, accessWrite)
	if !ok {
		return
	}
	var in assessmentInput
	if !decode(w, r, &in) {
		return
	}
	ctx := r.Context()
	comps, err := h.roundCompetencies(ctx, rd.ID)
	if err != nil {
		internal(w, r, err)
		return
	}
	inRound := map[int]bool{}
	for _, c := range comps {
		inRound[c.ID] = true
	}
	scores := map[int]int{}
	for k, v := range in.Scores {
		id, err := strconv.Atoi(k)
		if err != nil || !inRound[id] || v < minScore || v > maxScore {
			validation(w, r)
			return
		}
		scores[id] = v
	}
	obs, okO := cleanText(in.Observation, maxText)
	goal, okG := cleanText(in.NextGoal, maxText)
	if !okO || !okG {
		validation(w, r)
		return
	}
	if rd.Status != "open" {
		conflict(w, r, CodeRoundClosed)
		return
	}
	rater := auth.ClaimsFromCtx(ctx).UserID
	tx, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		internal(w, r, err)
		return
	}
	defer tx.Rollback() //nolint:errcheck // nach Commit wirkungslos
	if len(scores) == 0 && obs == "" && goal == "" {
		if _, err := tx.ExecContext(ctx, `DELETE FROM development_assessments WHERE round_id = ? AND member_id = ? AND rater_user_id = ?`,
			rd.ID, memberID, rater); err != nil {
			internal(w, r, err)
			return
		}
	} else {
		if _, err := tx.ExecContext(ctx, `INSERT INTO development_assessments (round_id, member_id, rater_user_id, observation, next_goal)
			VALUES (?, ?, ?, ?, ?)
			ON CONFLICT (round_id, member_id, rater_user_id) DO UPDATE
			SET observation = excluded.observation, next_goal = excluded.next_goal, updated_at = CURRENT_TIMESTAMP`,
			rd.ID, memberID, rater, obs, goal); err != nil {
			internal(w, r, err)
			return
		}
		var aid int
		if err := tx.QueryRowContext(ctx, `SELECT id FROM development_assessments WHERE round_id = ? AND member_id = ? AND rater_user_id = ?`,
			rd.ID, memberID, rater).Scan(&aid); err != nil {
			internal(w, r, err)
			return
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM development_scores WHERE assessment_id = ?`, aid); err != nil {
			internal(w, r, err)
			return
		}
		for c, v := range scores {
			if _, err := tx.ExecContext(ctx, `INSERT INTO development_scores (assessment_id, competency_id, score) VALUES (?, ?, ?)`,
				aid, c, v); err != nil {
				internal(w, r, err)
				return
			}
		}
	}
	if err := tx.Commit(); err != nil {
		internal(w, r, err)
		return
	}
	h.broadcast()
	w.WriteHeader(http.StatusNoContent)
}
