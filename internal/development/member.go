package development

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/UlrichFrank/teamwerk-oss/internal/auth"
	"github.com/UlrichFrank/teamwerk-oss/internal/httpx"
)

// Positions ist die feste Liste der Handball-Positionen; die erste gewählte
// ist die Hauptposition.
var Positions = []string{"Tor", "Linksaußen", "Rechtsaußen", "Rückraum links", "Rückraum Mitte", "Rückraum rechts", "Kreis", "Universal"}

var throwingHands = map[string]bool{"": true, "rechts": true, "links": true, "beidseitig": true}

// Profile ist das trainerinterne Entwicklungsprofil eines Spielers.
type Profile struct {
	Positions        []string `json:"positions"`
	ThrowingHand     string   `json:"throwing_hand"`
	Strengths        string   `json:"strengths"`
	DevelopmentAreas string   `json:"development_areas"`
	CurrentGoal      string   `json:"current_goal"`
	UpdatedByName    *string  `json:"updated_by_name"`
	UpdatedAt        *string  `json:"updated_at"`
}

func (h *Handler) loadProfile(ctx context.Context, memberID int) (Profile, error) {
	p := Profile{Positions: []string{}}
	var positions string
	var by, at sql.NullString
	err := h.db.QueryRowContext(ctx, `SELECT positions, throwing_hand, strengths, development_areas, current_goal,
		CASE WHEN updated_by IS NULL THEN NULL ELSE `+raterNameSQL("updated_by")+` END, updated_at
		FROM player_development_profiles WHERE member_id = ?`, memberID).
		Scan(&positions, &p.ThrowingHand, &p.Strengths, &p.DevelopmentAreas, &p.CurrentGoal, &by, &at)
	if errors.Is(err, sql.ErrNoRows) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	if err := json.Unmarshal([]byte(positions), &p.Positions); err != nil || p.Positions == nil {
		p.Positions = []string{}
	}
	if by.Valid {
		p.UpdatedByName = &by.String
	}
	if at.Valid {
		p.UpdatedAt = &at.String
	}
	return p, nil
}

// SeriesPoint ist eine Runde im Entwicklungsverlauf.
type SeriesPoint struct {
	RoundID    int      `json:"round_id"`
	Title      string   `json:"title"`
	HeldOn     string   `json:"held_on"`
	Status     string   `json:"status"`
	KaderName  string   `json:"kader_name"`
	SeasonName string   `json:"season_name"`
	Average    *float64 `json:"average"`
}

// ProfileItem ist eine Kompetenz im Kompetenzprofil.
type ProfileItem struct {
	CompetencyID int      `json:"competency_id"`
	Label        string   `json:"label"`
	Average      *float64 `json:"average"`
}

// Observation ist eine dokumentierte Beobachtung.
type Observation struct {
	RoundID     int    `json:"round_id"`
	Title       string `json:"title"`
	HeldOn      string `json:"held_on"`
	RaterName   string `json:"rater_name"`
	Observation string `json:"observation"`
	NextGoal    string `json:"next_goal"`
}

// GetMemberDevelopment — GET /api/members/{id}/development[?rater=<userId>]:
// Entwicklungsprofil, Verlauf, Kompetenzprofil der jüngsten abgeschlossenen
// Runde, Vergleich der Bewertenden und Beobachtungen. Tier: authenticated;
// ohne Recht am Spieler 404.
func (h *Handler) GetMemberDevelopment(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	claims := auth.ClaimsFromCtx(ctx)
	id, ok := httpx.PathID(r, "id")
	if !ok {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, nil)
		return
	}
	a, err := h.memberAccess(ctx, claims, id)
	if err != nil {
		internal(w, r, err)
		return
	}
	if a == accessNone {
		notFound(w, r)
		return
	}
	rater := 0
	if s := r.URL.Query().Get("rater"); s != "" {
		if rater, err = strconv.Atoi(s); err != nil || rater <= 0 {
			validation(w, r)
			return
		}
	}
	var name string
	if err := h.db.QueryRowContext(ctx, `SELECT first_name || ' ' || last_name FROM members WHERE id = ?`, id).Scan(&name); err != nil {
		internal(w, r, err)
		return
	}
	profile, err := h.loadProfile(ctx, id)
	if err != nil {
		internal(w, r, err)
		return
	}

	// Runden, in denen der Spieler eine Bewertung hat, in zeitlicher Folge.
	rows, err := h.db.QueryContext(ctx, `SELECT DISTINCT r.id, r.title, r.held_on, r.status,
		COALESCE(`+kaderNameSQL("k")+`, ''), COALESCE(s.name, '')
		FROM development_assessments a
		JOIN development_rounds r ON r.id = a.round_id
		JOIN kader k ON k.id = r.kader_id
		LEFT JOIN seasons s ON s.id = k.season_id
		WHERE a.member_id = ?
		ORDER BY r.held_on, r.id`, id)
	if err != nil {
		internal(w, r, err)
		return
	}
	var rounds []SeriesPoint
	for rows.Next() {
		var m SeriesPoint
		if err := rows.Scan(&m.RoundID, &m.Title, &m.HeldOn, &m.Status, &m.KaderName, &m.SeasonName); err != nil {
			rows.Close()
			internal(w, r, err)
			return
		}
		if len(m.HeldOn) > 10 {
			m.HeldOn = m.HeldOn[:10]
		}
		rounds = append(rounds, m)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		internal(w, r, err)
		return
	}

	// Alle Werte und Bewertungen des Spielers.
	all := []score{}
	srows, err := h.db.QueryContext(ctx, `SELECT a.round_id, a.rater_user_id, s.competency_id, s.score
		FROM development_assessments a JOIN development_scores s ON s.assessment_id = a.id
		WHERE a.member_id = ?`, id)
	if err != nil {
		internal(w, r, err)
		return
	}
	for srows.Next() {
		var s score
		if err := srows.Scan(&s.RoundID, &s.RaterUserID, &s.CompetencyID, &s.Value); err != nil {
			srows.Close()
			internal(w, r, err)
			return
		}
		all = append(all, s)
	}
	srows.Close()
	if err := srows.Err(); err != nil {
		internal(w, r, err)
		return
	}

	names := map[int]string{}
	observations := []Observation{}
	orows, err := h.db.QueryContext(ctx, `SELECT a.round_id, r.title, r.held_on, a.rater_user_id,
		`+raterNameSQL("a.rater_user_id")+`, a.observation, a.next_goal
		FROM development_assessments a JOIN development_rounds r ON r.id = a.round_id
		WHERE a.member_id = ?
		ORDER BY r.held_on DESC, r.id DESC, a.updated_at DESC`, id)
	if err != nil {
		internal(w, r, err)
		return
	}
	for orows.Next() {
		var o Observation
		var uid int
		if err := orows.Scan(&o.RoundID, &o.Title, &o.HeldOn, &uid, &o.RaterName, &o.Observation, &o.NextGoal); err != nil {
			orows.Close()
			internal(w, r, err)
			return
		}
		names[uid] = o.RaterName
		if len(o.HeldOn) > 10 {
			o.HeldOn = o.HeldOn[:10]
		}
		if (o.Observation != "" || o.NextGoal != "") && (rater == 0 || uid == rater) {
			observations = append(observations, o)
		}
	}
	orows.Close()
	if err := orows.Err(); err != nil {
		internal(w, r, err)
		return
	}

	// Verlauf (gefiltert), Runden ohne Werte des Filters entfallen.
	filtered := byRound(onlyRater(all, rater))
	series := []SeriesPoint{}
	for _, m := range rounds {
		if o := summarize(filtered[m.RoundID]).Overall; o != nil {
			p := m
			p.Average = o
			series = append(series, p)
		}
	}

	// Kompetenzprofil: jüngste abgeschlossene Runde mit Werten (ungefiltert).
	unfiltered := byRound(all)
	var latest map[string]any
	for i := len(rounds) - 1; i >= 0; i-- {
		m := rounds[i]
		if m.Status != "closed" || len(unfiltered[m.RoundID]) == 0 {
			continue
		}
		comps, err := h.roundCompetencies(ctx, m.RoundID)
		if err != nil {
			internal(w, r, err)
			return
		}
		sum := summarize(unfiltered[m.RoundID])
		items := []ProfileItem{}
		for _, c := range comps {
			it := ProfileItem{CompetencyID: c.ID, Label: c.Label}
			if v, ok := sum.PerCompetency[c.ID]; ok {
				it.Average = &v
			}
			items = append(items, it)
		}
		latest = map[string]any{"round_id": m.RoundID, "title": m.Title, "held_on": m.HeldOn, "items": items}
		break
	}

	raters := compareRaters(all, names)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"member":         map[string]any{"id": id, "name": name},
		"profile":        profile,
		"positions":      Positions,
		"can_write":      a == accessWrite,
		"raters":         raters,
		"series":         series,
		"latest_profile": latest,
		"observations":   observations,
	})
}

type profileInput struct {
	Positions        []string `json:"positions"`
	ThrowingHand     string   `json:"throwing_hand"`
	Strengths        string   `json:"strengths"`
	DevelopmentAreas string   `json:"development_areas"`
	CurrentGoal      string   `json:"current_goal"`
}

// PutProfile — PUT /api/members/{id}/development-profile. Tier:
// authenticated; ohne Recht am Spieler 404, nur lesend 403.
func (h *Handler) PutProfile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	claims := auth.ClaimsFromCtx(ctx)
	id, ok := httpx.PathID(r, "id")
	if !ok {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, nil)
		return
	}
	a, err := h.memberAccess(ctx, claims, id)
	if err != nil {
		internal(w, r, err)
		return
	}
	if a == accessNone {
		notFound(w, r)
		return
	}
	if a != accessWrite {
		forbidden(w, r)
		return
	}
	var in profileInput
	if !decode(w, r, &in) {
		return
	}
	valid := map[string]bool{}
	for _, p := range Positions {
		valid[p] = true
	}
	seen := map[string]bool{}
	if len(in.Positions) > 3 {
		validation(w, r)
		return
	}
	positions := []string{}
	for _, p := range in.Positions {
		if !valid[p] || seen[p] {
			validation(w, r)
			return
		}
		seen[p] = true
		positions = append(positions, p)
	}
	strengths, ok1 := cleanText(in.Strengths, maxText)
	areas, ok2 := cleanText(in.DevelopmentAreas, maxText)
	goal, ok3 := cleanText(in.CurrentGoal, maxText)
	if !ok1 || !ok2 || !ok3 || !throwingHands[in.ThrowingHand] {
		validation(w, r)
		return
	}
	posJSON, _ := json.Marshal(positions)
	if _, err := h.db.ExecContext(ctx, `INSERT INTO player_development_profiles
		(member_id, positions, throwing_hand, strengths, development_areas, current_goal, updated_by, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT (member_id) DO UPDATE SET positions = excluded.positions, throwing_hand = excluded.throwing_hand,
			strengths = excluded.strengths, development_areas = excluded.development_areas,
			current_goal = excluded.current_goal, updated_by = excluded.updated_by, updated_at = CURRENT_TIMESTAMP`,
		id, string(posJSON), in.ThrowingHand, strengths, areas, goal, claims.UserID); err != nil {
		internal(w, r, err)
		return
	}
	h.broadcast()
	w.WriteHeader(http.StatusNoContent)
}
