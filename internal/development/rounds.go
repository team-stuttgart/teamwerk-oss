package development

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
)

// KaderEntry ist ein Kader in der Auswahl der Spielerentwicklung.
type KaderEntry struct {
	ID         int    `json:"id"`
	TeamID     *int   `json:"team_id"`
	Name       string `json:"name"`
	Players    int    `json:"players"`
	OpenRounds int    `json:"open_rounds"`
	CanWrite   bool   `json:"can_write"`
}

// ListKader — GET /api/player-development/kader[?season_id=]: Mannschaftskader
// der Saison (Standard: aktive), für die der Aufrufer lesen darf. Tier:
// spielerentwicklung: read (irgendwo).
func (h *Handler) ListKader(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	seasonFilter := `k.season_id = (SELECT id FROM seasons WHERE is_active = 1 LIMIT 1)`
	args := []any{}
	if s := r.URL.Query().Get("season_id"); s != "" {
		id, err := strconv.Atoi(s)
		if err != nil || id <= 0 {
			httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, nil)
			return
		}
		seasonFilter, args = `k.season_id = ?`, append(args, id)
	}
	rows, err := h.db.QueryContext(r.Context(), `
		SELECT k.id, k.team_id, COALESCE(`+kaderNameSQL("k")+`, ''),
			(SELECT COUNT(*) FROM kader_members km JOIN members m ON m.id = km.member_id
			  WHERE km.kader_id = k.id AND m.status <> 'ausgetreten')
			+ (SELECT COUNT(*) FROM kader_extended_members kem JOIN members m ON m.id = kem.member_id
			  WHERE kem.kader_id = k.id AND m.status <> 'ausgetreten'),
			(SELECT COUNT(*) FROM development_rounds dr WHERE dr.kader_id = k.id AND dr.status = 'open')
		FROM kader k
		WHERE k.kind = 'team' AND `+seasonFilter+`
		ORDER BY k.age_class, k.gender, k.team_number, k.id`, args...)
	if err != nil {
		internal(w, r, err)
		return
	}
	defer rows.Close()
	out := []KaderEntry{}
	for rows.Next() {
		var k KaderEntry
		var team sql.NullInt64
		if err := rows.Scan(&k.ID, &team, &k.Name, &k.Players, &k.OpenRounds); err != nil {
			internal(w, r, err)
			return
		}
		a := kaderAccess(claims, k.ID)
		if a == accessNone {
			continue
		}
		if team.Valid {
			t := int(team.Int64)
			k.TeamID = &t
		}
		k.CanWrite = a == accessWrite
		out = append(out, k)
	}
	if err := rows.Err(); err != nil {
		internal(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": out})
}

// Round ist eine Bewertungsrunde.
type Round struct {
	ID          int     `json:"id"`
	KaderID     int     `json:"kader_id"`
	KaderName   string  `json:"kader_name"`
	Title       string  `json:"title"`
	HeldOn      string  `json:"held_on"`
	Status      string  `json:"status"`
	ClosedAt    *string `json:"closed_at"`
	Assessments int     `json:"assessments"`
	Players     int     `json:"assessed_players"`
}

var roundQuery = `SELECT r.id, r.kader_id, COALESCE(` + kaderNameSQL("k") + `, ''), r.title, r.held_on, r.status, r.closed_at,
	(SELECT COUNT(*) FROM development_assessments a WHERE a.round_id = r.id),
	(SELECT COUNT(DISTINCT a.member_id) FROM development_assessments a WHERE a.round_id = r.id)
	FROM development_rounds r JOIN kader k ON k.id = r.kader_id`

func scanRound(sc interface{ Scan(...any) error }) (Round, error) {
	var rd Round
	var closed sql.NullString
	err := sc.Scan(&rd.ID, &rd.KaderID, &rd.KaderName, &rd.Title, &rd.HeldOn, &rd.Status, &closed, &rd.Assessments, &rd.Players)
	if closed.Valid {
		rd.ClosedAt = &closed.String
	}
	if len(rd.HeldOn) > 10 {
		rd.HeldOn = rd.HeldOn[:10]
	}
	return rd, err
}

// loadRound lädt die Runde; found=false, wenn es sie nicht gibt.
func (h *Handler) loadRound(ctx context.Context, id int) (Round, bool, error) {
	rd, err := scanRound(h.db.QueryRowContext(ctx, roundQuery+` WHERE r.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return rd, false, nil
	}
	return rd, err == nil, err
}

// roundFor lädt die Runde und prüft das Recht am Kader. Bei false ist die
// Antwort geschrieben (404 ohne Zugriff, 403 für Leser bei need=write).
func (h *Handler) roundFor(w http.ResponseWriter, r *http.Request, need access) (Round, access, bool) {
	id, ok := httpx.PathID(r, "id")
	if !ok {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, nil)
		return Round{}, accessNone, false
	}
	rd, found, err := h.loadRound(r.Context(), id)
	if err != nil {
		internal(w, r, err)
		return rd, accessNone, false
	}
	a := kaderAccess(auth.ClaimsFromCtx(r.Context()), rd.KaderID)
	if !found || a == accessNone {
		notFound(w, r)
		return rd, accessNone, false
	}
	if a < need {
		forbidden(w, r)
		return rd, a, false
	}
	return rd, a, true
}

// kaderFor prüft das Recht am Kader aus {id}; wie roundFor.
func (h *Handler) kaderFor(w http.ResponseWriter, r *http.Request, need access) (kaderInfo, bool) {
	id, ok := httpx.PathID(r, "id")
	if !ok {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, nil)
		return kaderInfo{}, false
	}
	k, found, err := h.loadKader(r.Context(), id)
	if err != nil {
		internal(w, r, err)
		return k, false
	}
	a := kaderAccess(auth.ClaimsFromCtx(r.Context()), id)
	if !found || a == accessNone {
		notFound(w, r)
		return k, false
	}
	if a < need {
		forbidden(w, r)
		return k, false
	}
	return k, true
}

// ListRounds — GET /api/kader/{id}/development-rounds. Tier:
// spielerentwicklung: read (irgendwo), Objekt: Kader.
func (h *Handler) ListRounds(w http.ResponseWriter, r *http.Request) {
	k, ok := h.kaderFor(w, r, accessRead)
	if !ok {
		return
	}
	rows, err := h.db.QueryContext(r.Context(), roundQuery+` WHERE r.kader_id = ? ORDER BY r.held_on DESC, r.id DESC`, k.ID)
	if err != nil {
		internal(w, r, err)
		return
	}
	defer rows.Close()
	out := []Round{}
	for rows.Next() {
		rd, err := scanRound(rows)
		if err != nil {
			internal(w, r, err)
			return
		}
		out = append(out, rd)
	}
	if err := rows.Err(); err != nil {
		internal(w, r, err)
		return
	}
	claims := auth.ClaimsFromCtx(r.Context())
	// Mit Runden: Ø und eigener Stand der jüngsten Runde, Trend gegen die
	// vorherige abgeschlossene.
	latestID := 0
	if len(out) > 0 {
		latestID = out[0].ID
	}
	players, err := h.kaderPlayers(r.Context(), k.ID, latestID, claims.UserID)
	if err != nil {
		internal(w, r, err)
		return
	}
	if latestID > 0 {
		if err := h.fillTrend(r.Context(), players, out); err != nil {
			internal(w, r, err)
			return
		}
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"latest_round_id": latestID,
		"kader":           map[string]any{"id": k.ID, "name": k.Name, "kind": k.Kind},
		"rounds":          out,
		"players":         players,
		"can_write":       kaderAccess(claims, k.ID) == accessWrite,
	})
}

type roundInput struct {
	Title  *string `json:"title"`
	HeldOn *string `json:"held_on"`
	Status *string `json:"status"`
}

// CreateRound — POST /api/kader/{id}/development-rounds mit title, held_on.
// Friert die aktiven Kompetenzen ein. Tier: spielerentwicklung: write
// (irgendwo), Objekt: Kader.
func (h *Handler) CreateRound(w http.ResponseWriter, r *http.Request) {
	k, ok := h.kaderFor(w, r, accessWrite)
	if !ok {
		return
	}
	if k.Kind != "team" {
		conflict(w, r, CodePracticeGroup)
		return
	}
	var in roundInput
	if !decode(w, r, &in) {
		return
	}
	title, okT := cleanText(deref(in.Title), maxTitle)
	heldOn := deref(in.HeldOn)
	if !okT || title == "" || !validDate(heldOn) {
		validation(w, r)
		return
	}
	ctx := r.Context()
	tx, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		internal(w, r, err)
		return
	}
	defer tx.Rollback() //nolint:errcheck // nach Commit wirkungslos
	var active int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM competencies WHERE archived_at IS NULL`).Scan(&active); err != nil {
		internal(w, r, err)
		return
	}
	if active == 0 {
		conflict(w, r, CodeNoCompetencies)
		return
	}
	claims := auth.ClaimsFromCtx(ctx)
	res, err := tx.ExecContext(ctx, `INSERT INTO development_rounds (kader_id, title, held_on, created_by) VALUES (?, ?, ?, ?)`,
		k.ID, title, heldOn, claims.UserID)
	if err != nil {
		internal(w, r, err)
		return
	}
	id, _ := res.LastInsertId()
	if _, err := tx.ExecContext(ctx, `INSERT INTO development_round_competencies (round_id, competency_id, sort_order)
		SELECT ?, id, ROW_NUMBER() OVER (ORDER BY sort_order, id) FROM competencies WHERE archived_at IS NULL`, id); err != nil {
		internal(w, r, err)
		return
	}
	if err := tx.Commit(); err != nil {
		internal(w, r, err)
		return
	}
	h.broadcast()
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"id": id})
}

// UpdateRound — PUT /api/development-rounds/{id} mit title, held_on, status
// (open|closed), jeweils optional. Tier: spielerentwicklung: write
// (irgendwo), Objekt: Kader der Runde.
func (h *Handler) UpdateRound(w http.ResponseWriter, r *http.Request) {
	rd, _, ok := h.roundFor(w, r, accessWrite)
	if !ok {
		return
	}
	var in roundInput
	if !decode(w, r, &in) {
		return
	}
	title, heldOn, status := rd.Title, rd.HeldOn, rd.Status
	if in.Title != nil {
		t, ok := cleanText(*in.Title, maxTitle)
		if !ok || t == "" {
			validation(w, r)
			return
		}
		title = t
	}
	if in.HeldOn != nil {
		if !validDate(*in.HeldOn) {
			validation(w, r)
			return
		}
		heldOn = *in.HeldOn
	}
	if in.Status != nil {
		if *in.Status != "open" && *in.Status != "closed" {
			validation(w, r)
			return
		}
		status = *in.Status
	}
	if _, err := h.db.ExecContext(r.Context(), `UPDATE development_rounds SET title = ?, held_on = ?, status = ?,
		closed_at = CASE WHEN ? = 'closed' THEN COALESCE(closed_at, CURRENT_TIMESTAMP) ELSE NULL END
		WHERE id = ?`, title, heldOn, status, status, rd.ID); err != nil {
		internal(w, r, err)
		return
	}
	h.broadcast()
	w.WriteHeader(http.StatusNoContent)
}

// DeleteRound — DELETE /api/development-rounds/{id} samt Bewertungen. Tier:
// spielerentwicklung: write (irgendwo), Objekt: Kader der Runde.
func (h *Handler) DeleteRound(w http.ResponseWriter, r *http.Request) {
	rd, _, ok := h.roundFor(w, r, accessWrite)
	if !ok {
		return
	}
	res, err := h.db.ExecContext(r.Context(), `DELETE FROM development_rounds WHERE id = ?`, rd.ID)
	if err != nil {
		internal(w, r, err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		notFound(w, r)
		return
	}
	h.broadcast()
	w.WriteHeader(http.StatusNoContent)
}

// RoundCompetency ist eine eingefrorene Kompetenz einer Runde.
type RoundCompetency struct {
	ID          int    `json:"id"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Archived    bool   `json:"archived"`
}

func (h *Handler) roundCompetencies(ctx context.Context, roundID int) ([]RoundCompetency, error) {
	rows, err := h.db.QueryContext(ctx, `SELECT c.id, c.label, c.description, c.archived_at IS NOT NULL
		FROM development_round_competencies rc JOIN competencies c ON c.id = rc.competency_id
		WHERE rc.round_id = ? ORDER BY rc.sort_order, c.id`, roundID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RoundCompetency{}
	for rows.Next() {
		var c RoundCompetency
		if err := rows.Scan(&c.ID, &c.Label, &c.Description, &c.Archived); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// roundScores lädt alle Werte einer Runde, optional für einen Spieler.
func (h *Handler) roundScores(ctx context.Context, roundID, memberID int) (map[int][]score, error) {
	q := `SELECT a.member_id, a.round_id, a.rater_user_id, s.competency_id, s.score
		FROM development_assessments a JOIN development_scores s ON s.assessment_id = a.id
		WHERE a.round_id = ?`
	args := []any{roundID}
	if memberID > 0 {
		q += ` AND a.member_id = ?`
		args = append(args, memberID)
	}
	rows, err := h.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int][]score{}
	for rows.Next() {
		var m int
		var s score
		if err := rows.Scan(&m, &s.RoundID, &s.RaterUserID, &s.CompetencyID, &s.Value); err != nil {
			return nil, err
		}
		out[m] = append(out[m], s)
	}
	return out, rows.Err()
}

// RoundPlayer ist ein Spieler in der Rundenansicht.
type RoundPlayer struct {
	MemberID int `json:"member_id"`
	// UserID des Kontos (0 = kein oder geschlossenes Konto), für den
	// Personen-Chip wie im Reiter „Team“.
	UserID       int      `json:"user_id"`
	Name         string   `json:"name"`
	JerseyNumber *int     `json:"jersey_number"`
	Extended     bool     `json:"extended"`
	Position     string   `json:"position"`
	Assessments  int      `json:"assessments"`
	Average      *float64 `json:"average"`
	OwnAssessed  bool     `json:"own_assessed"`
	// Nur in der Kader-Übersicht (ListRounds): Ø der vorherigen
	// abgeschlossenen Runde (Trend) und das aktuelle Entwicklungsziel.
	PreviousAverage *float64 `json:"previous_average,omitempty"`
	CurrentGoal     string   `json:"current_goal"`
}

// kaderPlayers liefert Stamm- und erweiterten Kader (ohne Ausgetretene) mit
// Hauptposition; mit roundID > 0 auch Zahl der Bewertungen und ob der
// Aufrufer schon bewertet hat.
func (h *Handler) kaderPlayers(ctx context.Context, kaderID, roundID, userID int) ([]RoundPlayer, error) {
	rows, err := h.db.QueryContext(ctx, `
		SELECT m.id, COALESCE(u.id, 0), m.first_name || ' ' || m.last_name, m.jersey_number, p.extended,
			COALESCE(json_extract(m.positions, '$[0]'), ''), COALESCE(pdp.current_goal, ''),
			(SELECT COUNT(*) FROM development_assessments a WHERE a.round_id = ? AND a.member_id = m.id),
			EXISTS (SELECT 1 FROM development_assessments a WHERE a.round_id = ? AND a.member_id = m.id AND a.rater_user_id = ?)
		FROM (SELECT member_id, 0 AS extended FROM kader_members WHERE kader_id = ?
		      UNION SELECT member_id, 1 FROM kader_extended_members WHERE kader_id = ?
		        AND member_id NOT IN (SELECT member_id FROM kader_members WHERE kader_id = ?)) p
		JOIN members m ON m.id = p.member_id
		LEFT JOIN users u ON u.id = m.user_id AND u.closed_at IS NULL
		LEFT JOIN player_development_profiles pdp ON pdp.member_id = m.id
		WHERE m.status <> 'ausgetreten'
		ORDER BY p.extended, m.first_name, m.last_name, m.id`,
		roundID, roundID, userID, kaderID, kaderID, kaderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	players := []RoundPlayer{}
	for rows.Next() {
		var p RoundPlayer
		var jersey sql.NullInt64
		if err := rows.Scan(&p.MemberID, &p.UserID, &p.Name, &jersey, &p.Extended, &p.Position, &p.CurrentGoal, &p.Assessments, &p.OwnAssessed); err != nil {
			return nil, err
		}
		if jersey.Valid {
			n := int(jersey.Int64)
			p.JerseyNumber = &n
		}
		players = append(players, p)
	}
	return players, rows.Err()
}

// fillTrend setzt Average (jüngste Runde, rounds[0]) und PreviousAverage
// (nächstältere abgeschlossene Runde) je Spieler.
func (h *Handler) fillTrend(ctx context.Context, players []RoundPlayer, rounds []Round) error {
	latest, err := h.roundScores(ctx, rounds[0].ID, 0)
	if err != nil {
		return err
	}
	var previous map[int][]score
	for _, rd := range rounds[1:] {
		if rd.Status == "closed" {
			if previous, err = h.roundScores(ctx, rd.ID, 0); err != nil {
				return err
			}
			break
		}
	}
	for i := range players {
		players[i].Average = summarize(latest[players[i].MemberID]).Overall
		if previous != nil {
			players[i].PreviousAverage = summarize(previous[players[i].MemberID]).Overall
		}
	}
	return nil
}

// GetRound — GET /api/development-rounds/{id}: Runde, Kompetenzen, Spieler
// mit Zahl der Bewertungen und Gesamtdurchschnitt. Tier: spielerentwicklung:
// read (irgendwo), Objekt: Kader der Runde.
func (h *Handler) GetRound(w http.ResponseWriter, r *http.Request) {
	rd, a, ok := h.roundFor(w, r, accessRead)
	if !ok {
		return
	}
	ctx := r.Context()
	comps, err := h.roundCompetencies(ctx, rd.ID)
	if err != nil {
		internal(w, r, err)
		return
	}
	scores, err := h.roundScores(ctx, rd.ID, 0)
	if err != nil {
		internal(w, r, err)
		return
	}
	players, err := h.kaderPlayers(ctx, rd.KaderID, rd.ID, auth.ClaimsFromCtx(ctx).UserID)
	if err != nil {
		internal(w, r, err)
		return
	}
	for i := range players {
		players[i].Average = summarize(scores[players[i].MemberID]).Overall
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"round":        rd,
		"competencies": comps,
		"players":      players,
		"can_write":    a == accessWrite,
		"can_rate":     a == accessWrite && rd.Status == "open",
	})
}
