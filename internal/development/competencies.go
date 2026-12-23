package development

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
)

// Competency ist ein Eintrag des Kompetenzprofils.
type Competency struct {
	ID          int    `json:"id"`
	Label       string `json:"label"`
	Description string `json:"description"`
	SortOrder   int    `json:"sort_order"`
	Archived    bool   `json:"archived"`
	// Used: eine Runde verweist auf die Kompetenz — Löschen geht dann nicht.
	Used bool `json:"used"`
}

// ListCompetencies — GET /api/competencies[?archived=1]. Tier:
// spielerentwicklung: read (irgendwo).
func (h *Handler) ListCompetencies(w http.ResponseWriter, r *http.Request) {
	q := `SELECT c.id, c.label, c.description, c.sort_order, c.archived_at IS NOT NULL,
		EXISTS (SELECT 1 FROM development_round_competencies rc WHERE rc.competency_id = c.id)
		OR EXISTS (SELECT 1 FROM development_notes dn WHERE dn.competency_id = c.id)
		FROM competencies c`
	if r.URL.Query().Get("archived") != "1" {
		q += ` WHERE c.archived_at IS NULL`
	}
	q += ` ORDER BY c.archived_at IS NOT NULL, c.sort_order, c.id`
	rows, err := h.db.QueryContext(r.Context(), q)
	if err != nil {
		internal(w, r, err)
		return
	}
	defer rows.Close()
	out := []Competency{}
	for rows.Next() {
		var c Competency
		if err := rows.Scan(&c.ID, &c.Label, &c.Description, &c.SortOrder, &c.Archived, &c.Used); err != nil {
			internal(w, r, err)
			return
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		internal(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": out})
}

type competencyInput struct {
	Label       *string `json:"label"`
	Description *string `json:"description"`
	Archived    *bool   `json:"archived"`
}

// labelTaken prüft eine Bezeichnung gegen die nicht archivierten Kompetenzen,
// ohne Groß-/Kleinschreibung (auch Umlaute; SQLite lower() kennt nur ASCII).
func (h *Handler) labelTaken(ctx context.Context, label string, exceptID int) (bool, error) {
	rows, err := h.db.QueryContext(ctx, `SELECT id, label FROM competencies WHERE archived_at IS NULL AND id <> ?`, exceptID)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int
		var l string
		if err := rows.Scan(&id, &l); err != nil {
			return false, err
		}
		if strings.EqualFold(l, label) {
			return true, nil
		}
	}
	return false, rows.Err()
}

// CreateCompetency — POST /api/competencies. Tier: spielerentwicklung: write
// vereinsweit.
func (h *Handler) CreateCompetency(w http.ResponseWriter, r *http.Request) {
	var in competencyInput
	if !decode(w, r, &in) {
		return
	}
	if in.Label == nil {
		validation(w, r)
		return
	}
	label, ok := cleanText(*in.Label, maxLabel)
	desc, okD := cleanText(deref(in.Description), maxDescription)
	if !ok || !okD || label == "" {
		validation(w, r)
		return
	}
	taken, err := h.labelTaken(r.Context(), label, 0)
	if err != nil {
		internal(w, r, err)
		return
	}
	if taken {
		conflict(w, r, CodeCompetencyDuplicate)
		return
	}
	res, err := h.db.ExecContext(r.Context(), `INSERT INTO competencies (label, description, sort_order)
		VALUES (?, ?, (SELECT COALESCE(MAX(sort_order), 0) + 1 FROM competencies))`, label, desc)
	if err != nil {
		internal(w, r, err)
		return
	}
	id, _ := res.LastInsertId()
	h.broadcast()
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"id": id})
}

// UpdateCompetency — PUT /api/competencies/{id} mit label, description,
// archived (jeweils optional). Tier: spielerentwicklung: write vereinsweit.
func (h *Handler) UpdateCompetency(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(r, "id")
	if !ok {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, nil)
		return
	}
	var in competencyInput
	if !decode(w, r, &in) {
		return
	}
	ctx := r.Context()
	var cur Competency
	err := h.db.QueryRowContext(ctx, `SELECT label, description, archived_at IS NOT NULL FROM competencies WHERE id = ?`, id).
		Scan(&cur.Label, &cur.Description, &cur.Archived)
	if errors.Is(err, sql.ErrNoRows) {
		notFound(w, r)
		return
	}
	if err != nil {
		internal(w, r, err)
		return
	}
	label, desc, archived := cur.Label, cur.Description, cur.Archived
	if in.Label != nil {
		l, ok := cleanText(*in.Label, maxLabel)
		if !ok || l == "" {
			validation(w, r)
			return
		}
		label = l
	}
	if in.Description != nil {
		d, ok := cleanText(*in.Description, maxDescription)
		if !ok {
			validation(w, r)
			return
		}
		desc = d
	}
	if in.Archived != nil {
		archived = *in.Archived
	}
	if !archived {
		taken, err := h.labelTaken(ctx, label, id)
		if err != nil {
			internal(w, r, err)
			return
		}
		if taken {
			conflict(w, r, CodeCompetencyDuplicate)
			return
		}
	}
	_, err = h.db.ExecContext(ctx, `UPDATE competencies SET label = ?, description = ?,
		archived_at = CASE WHEN ? THEN COALESCE(archived_at, CURRENT_TIMESTAMP) ELSE NULL END,
		sort_order = CASE WHEN archived_at IS NOT NULL AND NOT ?
			THEN (SELECT COALESCE(MAX(sort_order), 0) + 1 FROM competencies) ELSE sort_order END
		WHERE id = ?`, label, desc, archived, archived, id)
	if err != nil {
		internal(w, r, err)
		return
	}
	h.broadcast()
	w.WriteHeader(http.StatusNoContent)
}

// OrderCompetencies — PUT /api/competencies/order mit {"ids": [...]}: genau
// alle nicht archivierten Kompetenzen in neuer Reihenfolge. Tier:
// spielerentwicklung: write vereinsweit.
func (h *Handler) OrderCompetencies(w http.ResponseWriter, r *http.Request) {
	var in struct {
		IDs []int `json:"ids"`
	}
	if !decode(w, r, &in) {
		return
	}
	ctx := r.Context()
	tx, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		internal(w, r, err)
		return
	}
	defer tx.Rollback() //nolint:errcheck // nach Commit wirkungslos
	rows, err := tx.QueryContext(ctx, `SELECT id FROM competencies WHERE archived_at IS NULL`)
	if err != nil {
		internal(w, r, err)
		return
	}
	active := map[int]bool{}
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			internal(w, r, err)
			return
		}
		active[id] = true
	}
	rows.Close()
	seen := map[int]bool{}
	for _, id := range in.IDs {
		if !active[id] || seen[id] {
			validation(w, r)
			return
		}
		seen[id] = true
	}
	if len(seen) != len(active) {
		validation(w, r)
		return
	}
	for i, id := range in.IDs {
		if _, err := tx.ExecContext(ctx, `UPDATE competencies SET sort_order = ? WHERE id = ?`, i+1, id); err != nil {
			internal(w, r, err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		internal(w, r, err)
		return
	}
	h.broadcast()
	w.WriteHeader(http.StatusNoContent)
}

// DeleteCompetency — DELETE /api/competencies/{id}; nur solange keine Runde
// auf sie verweist (sonst 409 competency_in_use, archivieren geht weiter).
// Tier: spielerentwicklung: write vereinsweit.
func (h *Handler) DeleteCompetency(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(r, "id")
	if !ok {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, nil)
		return
	}
	ctx := r.Context()
	var exists, used bool
	if err := h.db.QueryRowContext(ctx, `SELECT
		EXISTS (SELECT 1 FROM competencies WHERE id = ?),
		EXISTS (SELECT 1 FROM development_round_competencies WHERE competency_id = ?)
		OR EXISTS (SELECT 1 FROM development_scores WHERE competency_id = ?)
		OR EXISTS (SELECT 1 FROM development_notes WHERE competency_id = ?)`, id, id, id, id).Scan(&exists, &used); err != nil {
		internal(w, r, err)
		return
	}
	if !exists {
		notFound(w, r)
		return
	}
	if used {
		conflict(w, r, CodeCompetencyInUse)
		return
	}
	if _, err := h.db.ExecContext(ctx, `DELETE FROM competencies WHERE id = ?`, id); err != nil {
		internal(w, r, err)
		return
	}
	h.broadcast()
	w.WriteHeader(http.StatusNoContent)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
