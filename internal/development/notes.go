package development

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
)

const maxNote = 500

// NoteRetentionMonths ist die Löschfrist der Schnellnotizen.
const NoteRetentionMonths = 12

// Note ist eine Schnellnotiz des Stabs zu einem Spieler.
type Note struct {
	ID                int     `json:"id"`
	MemberID          int     `json:"member_id"`
	KaderID           int     `json:"kader_id"`
	KaderName         string  `json:"kader_name"`
	NotedOn           string  `json:"noted_on"`
	Text              string  `json:"text"`
	CompetencyID      *int    `json:"competency_id"`
	Competency        string  `json:"competency"`
	TrainingSessionID *int    `json:"training_session_id"`
	GameID            *int    `json:"game_id"`
	Event             string  `json:"event"`
	AuthorName        string  `json:"author_name"`
	Own               bool    `json:"own"`
	UpdatedAt         *string `json:"updated_at"`
}

// noteSelect liefert Notizen mit Anzeigefeldern; der Aufrufer hängt WHERE an.
var noteSelect = `SELECT n.id, n.member_id, n.kader_id, COALESCE(` + kaderNameSQL("k") + `, ''), n.noted_on, n.text,
	n.competency_id, COALESCE(c.label, ''), n.training_session_id, n.game_id,
	CASE WHEN n.training_session_id IS NOT NULL THEN COALESCE(NULLIF(ts.title, ''), 'Training')
	     WHEN n.game_id IS NOT NULL THEN CASE WHEN g.is_home = 1 THEN 'vs. ' ELSE '@ ' END || g.opponent
	     ELSE '' END,
	` + raterNameSQL("n.author_user_id") + `, COALESCE(n.author_user_id, 0), n.updated_at
	FROM development_notes n
	JOIN kader k ON k.id = n.kader_id
	LEFT JOIN competencies c ON c.id = n.competency_id
	LEFT JOIN training_sessions ts ON ts.id = n.training_session_id
	LEFT JOIN games g ON g.id = n.game_id`

func scanNote(sc interface{ Scan(...any) error }, userID int) (Note, error) {
	var n Note
	var comp, ts, game sql.NullInt64
	var author int
	var updated sql.NullString
	err := sc.Scan(&n.ID, &n.MemberID, &n.KaderID, &n.KaderName, &n.NotedOn, &n.Text, &comp, &n.Competency,
		&ts, &game, &n.Event, &n.AuthorName, &author, &updated)
	if comp.Valid {
		v := int(comp.Int64)
		n.CompetencyID = &v
	}
	if ts.Valid {
		v := int(ts.Int64)
		n.TrainingSessionID = &v
	}
	if game.Valid {
		v := int(game.Int64)
		n.GameID = &v
	}
	if updated.Valid {
		n.UpdatedAt = &updated.String
	}
	if len(n.NotedOn) > 10 {
		n.NotedOn = n.NotedOn[:10]
	}
	n.Own = author != 0 && author == userID
	return n, err
}

// notesOf liefert die Notizen eines Spielers, neueste zuerst; since (optional,
// "2006-01-02") begrenzt auf noted_on >= since.
func (h *Handler) notesOf(ctx context.Context, memberID int, since string, userID int) ([]Note, error) {
	q := noteSelect + ` WHERE n.member_id = ?`
	args := []any{memberID}
	if since != "" {
		q += ` AND n.noted_on >= ?`
		args = append(args, since)
	}
	rows, err := h.db.QueryContext(ctx, q+` ORDER BY n.noted_on DESC, n.id DESC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Note{}
	for rows.Next() {
		n, err := scanNote(rows, userID)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// ListNotes — GET /api/members/{id}/development-notes. Tier: authenticated;
// ohne Recht am Spieler 404 (Spieler selbst und Eltern eingeschlossen).
func (h *Handler) ListNotes(w http.ResponseWriter, r *http.Request) {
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
	notes, err := h.notesOf(ctx, id, "", claims.UserID)
	if err != nil {
		internal(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": notes})
}

type noteInput struct {
	KaderID           *int    `json:"kader_id"`
	Text              *string `json:"text"`
	CompetencyID      *int    `json:"competency_id"`
	TrainingSessionID *int    `json:"training_session_id"`
	GameID            *int    `json:"game_id"`
}

// errNoteInput ist eine fachlich ungültige Eingabe (400).
var errNoteInput = errors.New("ungültige Notiz")

// noteTarget prüft Kompetenz und Termin und bestimmt Kader und Datum. Der
// Kader ist der des Trainings, sonst ein Kader des Spiels bzw. der angegebene,
// jeweils nur aus writeKader (Kader, in denen der Aufrufer schreiben darf und
// der Spieler steht).
func (h *Handler) noteTarget(ctx context.Context, in noteInput, writeKader []int) (kaderID int, notedOn string, err error) {
	if in.TrainingSessionID != nil && in.GameID != nil {
		return 0, "", errNoteInput
	}
	if in.CompetencyID != nil {
		var active bool
		err := h.db.QueryRowContext(ctx, `SELECT archived_at IS NULL FROM competencies WHERE id = ?`, *in.CompetencyID).Scan(&active)
		if errors.Is(err, sql.ErrNoRows) || (err == nil && !active) {
			return 0, "", errNoteInput
		}
		if err != nil {
			return 0, "", err
		}
	}
	allowed := map[int]bool{}
	for _, k := range writeKader {
		allowed[k] = true
	}
	pick := func(candidates []int) int {
		for _, c := range candidates {
			if allowed[c] && (in.KaderID == nil || *in.KaderID == c) {
				return c
			}
		}
		return 0
	}
	switch {
	case in.TrainingSessionID != nil:
		var k sql.NullInt64
		err := h.db.QueryRowContext(ctx, `SELECT kader_id, date FROM training_sessions WHERE id = ?`, *in.TrainingSessionID).Scan(&k, &notedOn)
		if errors.Is(err, sql.ErrNoRows) {
			return 0, "", errNoteInput
		}
		if err != nil {
			return 0, "", err
		}
		if k.Valid {
			kaderID = pick([]int{int(k.Int64)})
		}
	case in.GameID != nil:
		err := h.db.QueryRowContext(ctx, `SELECT date FROM games WHERE id = ?`, *in.GameID).Scan(&notedOn)
		if errors.Is(err, sql.ErrNoRows) {
			return 0, "", errNoteInput
		}
		if err != nil {
			return 0, "", err
		}
		ks, err := h.gameKader(ctx, *in.GameID)
		if err != nil {
			return 0, "", err
		}
		kaderID = pick(ks)
	default:
		notedOn = time.Now().Format("2006-01-02")
		kaderID = pick(writeKader)
	}
	if kaderID == 0 {
		return 0, "", errNoteInput
	}
	if len(notedOn) > 10 {
		notedOn = notedOn[:10]
	}
	return kaderID, notedOn, nil
}

// gameKader liefert die Mannschaftskader eines Spiels: Kader der Saison des
// Spiels, deren Mannschaft am Spiel beteiligt ist.
func (h *Handler) gameKader(ctx context.Context, gameID int) ([]int, error) {
	rows, err := h.db.QueryContext(ctx, `SELECT k.id FROM games g
		JOIN game_teams gt ON gt.game_id = g.id
		JOIN kader k ON k.team_id = gt.team_id AND k.season_id = g.season_id AND k.kind = 'team'
		WHERE g.id = ? ORDER BY k.id`, gameID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// writeKaderOf: Kader der aktiven Saison des Spielers, in denen der Aufrufer
// spielerentwicklung: write hat.
func (h *Handler) writeKaderOf(ctx context.Context, claims *auth.Claims, memberID int) ([]int, error) {
	ks, err := h.activeKaderOf(ctx, memberID)
	if err != nil {
		return nil, err
	}
	out := []int{}
	for _, k := range ks {
		if kaderAccess(claims, k) == accessWrite {
			out = append(out, k)
		}
	}
	return out, nil
}

// CreateNote — POST /api/members/{id}/development-notes mit text und optional
// kader_id, competency_id, training_session_id oder game_id. Tier:
// spielerentwicklung: write (irgendwo), Objekt: Kader des Spielers.
func (h *Handler) CreateNote(w http.ResponseWriter, r *http.Request) {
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
	writeKader, err := h.writeKaderOf(ctx, claims, id)
	if err != nil {
		internal(w, r, err)
		return
	}
	if len(writeKader) == 0 {
		forbidden(w, r)
		return
	}
	var in noteInput
	if !decode(w, r, &in) {
		return
	}
	text, okT := cleanText(deref(in.Text), maxNote)
	if !okT || text == "" {
		validation(w, r)
		return
	}
	kaderID, notedOn, err := h.noteTarget(ctx, in, writeKader)
	if errors.Is(err, errNoteInput) {
		validation(w, r)
		return
	}
	if err != nil {
		internal(w, r, err)
		return
	}
	res, err := h.db.ExecContext(ctx, `INSERT INTO development_notes
		(member_id, kader_id, author_user_id, training_session_id, game_id, competency_id, noted_on, text)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		id, kaderID, claims.UserID, in.TrainingSessionID, in.GameID, in.CompetencyID, notedOn, text)
	if err != nil {
		internal(w, r, err)
		return
	}
	noteID, _ := res.LastInsertId()
	h.broadcast()
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"id": noteID})
}

// noteFor lädt eine Notiz für Änderungen: nur der Autor mit Schreibrecht im
// Kader der Notiz. Ohne Leserecht am Spieler 404, sonst 403.
func (h *Handler) noteFor(w http.ResponseWriter, r *http.Request) (int, bool) {
	ctx := r.Context()
	claims := auth.ClaimsFromCtx(ctx)
	id, ok := httpx.PathID(r, "id")
	if !ok {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, nil)
		return 0, false
	}
	var memberID, kaderID int
	var author sql.NullInt64
	err := h.db.QueryRowContext(ctx, `SELECT member_id, kader_id, author_user_id FROM development_notes WHERE id = ?`, id).
		Scan(&memberID, &kaderID, &author)
	if errors.Is(err, sql.ErrNoRows) {
		notFound(w, r)
		return 0, false
	}
	if err != nil {
		internal(w, r, err)
		return 0, false
	}
	a, err := h.memberAccess(ctx, claims, memberID)
	if err != nil {
		internal(w, r, err)
		return 0, false
	}
	if a == accessNone && kaderAccess(claims, kaderID) == accessNone {
		notFound(w, r)
		return 0, false
	}
	if !author.Valid || int(author.Int64) != claims.UserID || kaderAccess(claims, kaderID) != accessWrite {
		forbidden(w, r)
		return 0, false
	}
	return id, true
}

// UpdateNote — PUT /api/development-notes/{id} mit text und optional
// competency_id (null entfernt sie). Nur der Autor.
func (h *Handler) UpdateNote(w http.ResponseWriter, r *http.Request) {
	id, ok := h.noteFor(w, r)
	if !ok {
		return
	}
	var in noteInput
	if !decode(w, r, &in) {
		return
	}
	text, okT := cleanText(deref(in.Text), maxNote)
	if !okT || text == "" {
		validation(w, r)
		return
	}
	if in.CompetencyID != nil {
		var active bool
		err := h.db.QueryRowContext(r.Context(), `SELECT archived_at IS NULL FROM competencies WHERE id = ?`, *in.CompetencyID).Scan(&active)
		if errors.Is(err, sql.ErrNoRows) || (err == nil && !active) {
			validation(w, r)
			return
		}
		if err != nil {
			internal(w, r, err)
			return
		}
	}
	if _, err := h.db.ExecContext(r.Context(), `UPDATE development_notes SET text = ?, competency_id = ?,
		updated_at = CURRENT_TIMESTAMP WHERE id = ?`, text, in.CompetencyID, id); err != nil {
		internal(w, r, err)
		return
	}
	h.broadcast()
	w.WriteHeader(http.StatusNoContent)
}

// DeleteNote — DELETE /api/development-notes/{id}. Nur der Autor.
func (h *Handler) DeleteNote(w http.ResponseWriter, r *http.Request) {
	id, ok := h.noteFor(w, r)
	if !ok {
		return
	}
	res, err := h.db.ExecContext(r.Context(), `DELETE FROM development_notes WHERE id = ?`, id)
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

// PurgeExpiredNotes löscht Notizen, deren Datum länger als die Löschfrist
// zurückliegt, und liefert die Zahl der gelöschten.
func PurgeExpiredNotes(ctx context.Context, db *sql.DB) (int64, error) {
	res, err := db.ExecContext(ctx, `DELETE FROM development_notes WHERE noted_on < date('now', ?)`,
		fmt.Sprintf("-%d months", NoteRetentionMonths))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
