package childprotection

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/UlrichFrank/teamwerk-oss/internal/auth"
	"github.com/UlrichFrank/teamwerk-oss/internal/httpx"
	"github.com/UlrichFrank/teamwerk-oss/internal/hub"
	"github.com/UlrichFrank/teamwerk-oss/internal/rights"
)

// Event ist das SSE-Event jeder Änderung.
const Event = "child-protection"

// Handler bedient die Kinderschutz-Routen.
type Handler struct {
	db  *sql.DB
	hub *hub.EventHub
}

// NewHandler baut den Handler.
func NewHandler(db *sql.DB, h *hub.EventHub) *Handler { return &Handler{db: db, hub: h} }

func (h *Handler) broadcast() {
	if h.hub != nil {
		h.hub.Broadcast(Event)
	}
}

// overviewEntry ist eine Zeile der Übersicht.
type overviewEntry struct {
	Person
	Open  bool   `json:"open"`
	Items []Item `json:"items"`
}

// List — GET /api/child-protection[?open=1]. Tier: kinderschutz: read.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	people, err := RequiredPeople(ctx, h.db)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	months, err := Months(ctx, h.db)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	recs, err := allRecords(ctx, h.db)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	onlyOpen := r.URL.Query().Get("open") == "1"
	now := today()
	out := []overviewEntry{}
	for _, p := range people {
		items := Compute(recs[p.MemberID], months, now)
		open := Open(items)
		if onlyOpen && !open {
			continue
		}
		out = append(out, overviewEntry{Person: p, Open: open, Items: items})
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": out})
}

// memberDetail ist der Stand einer Person samt Verlauf.
type memberDetail struct {
	MemberID  int      `json:"member_id"`
	Name      string   `json:"name"`
	Required  bool     `json:"required"`
	Functions []string `json:"functions"`
	Items     []Item   `json:"items"`
	Records   []Record `json:"records,omitempty"`
}

// detail lädt Stand und Verlauf eines Mitglieds; ok=false, wenn es das
// Mitglied nicht gibt.
func (h *Handler) detail(r *http.Request, memberID int, withRecords bool) (memberDetail, bool, error) {
	ctx := r.Context()
	var first, last string
	err := h.db.QueryRowContext(ctx, `SELECT first_name, last_name FROM members WHERE id = ?`, memberID).Scan(&first, &last)
	if errors.Is(err, sql.ErrNoRows) {
		return memberDetail{}, false, nil
	}
	if err != nil {
		return memberDetail{}, false, err
	}
	d := memberDetail{MemberID: memberID, Name: strings.TrimSpace(first + " " + last), Functions: []string{}}
	p, req, err := RequiredPerson(ctx, h.db, memberID)
	if err != nil {
		return memberDetail{}, false, err
	}
	if req {
		d.Required, d.Functions = true, p.Functions
	}
	recs, err := RecordsByMember(ctx, h.db, memberID)
	if err != nil {
		return memberDetail{}, false, err
	}
	months, err := Months(ctx, h.db)
	if err != nil {
		return memberDetail{}, false, err
	}
	d.Items = Compute(recs, months, today())
	if withRecords {
		d.Records = recs
	}
	return d, true, nil
}

// Member — GET /api/members/{id}/child-protection. Tier: authenticated;
// ohne kinderschutz: read antwortet die Route mit 404 (Existenz nicht
// erratbar).
func (h *Handler) Member(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	id, ok := httpx.PathID(r, "id")
	if !ok {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, nil)
		return
	}
	if claims == nil || !claims.Can(rights.Kinderschutz, rights.Read) {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return
	}
	d, found, err := h.detail(r, id, true)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if !found {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, d)
}

// Me — GET /api/me/child-protection. Eigener Stand ohne Verlauf und ohne
// erfassende Person.
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	empty := map[string]any{"required": false, "items": []Item{}}
	if claims == nil {
		httpx.WriteJSON(w, http.StatusOK, empty)
		return
	}
	var memberID int
	err := h.db.QueryRowContext(r.Context(),
		`SELECT id FROM members WHERE user_id = ? ORDER BY id LIMIT 1`, claims.UserID).Scan(&memberID)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.WriteJSON(w, http.StatusOK, empty)
		return
	}
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	d, _, err := h.detail(r, memberID, false)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	hasRecords := false
	for _, it := range d.Items {
		if it.Status != StatusMissing {
			hasRecords = true
		}
	}
	if !d.Required && !hasRecords {
		httpx.WriteJSON(w, http.StatusOK, empty)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"required": d.Required, "items": d.Items})
}

// Create — POST /api/members/{id}/child-protection. Tier: kinderschutz: write.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	id, ok := httpx.PathID(r, "id")
	if !ok {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, nil)
		return
	}
	var exists bool
	if err := h.db.QueryRowContext(r.Context(), `SELECT COUNT(*) > 0 FROM members WHERE id = ?`, id).Scan(&exists); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if !exists {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return
	}
	var in NewRecord
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidBody, nil)
		return
	}
	if err := in.validate(today()); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeValidation, nil)
		return
	}
	var issued any
	if in.Kind == Fuehrungszeugnis {
		issued = in.IssuedOn
	}
	res, err := h.db.ExecContext(r.Context(), `
		INSERT INTO child_protection_records (member_id, kind, done_on, issued_on, no_relevant_entry, recorded_by)
		VALUES (?, ?, ?, ?, ?, ?)`,
		id, string(in.Kind), in.DoneOn, issued, in.Kind == Fuehrungszeugnis && in.NoRelevantEntry, claims.UserID)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	newID, _ := res.LastInsertId()
	h.broadcast()
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"id": newID})
}

// DeleteRecord — DELETE /api/child-protection/records/{id}. Tier:
// kinderschutz: write.
func (h *Handler) DeleteRecord(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(r, "id")
	if !ok {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, nil)
		return
	}
	res, err := h.db.ExecContext(r.Context(), `DELETE FROM child_protection_records WHERE id = ?`, id)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return
	}
	h.broadcast()
	w.WriteHeader(http.StatusNoContent)
}

// GetSettings — GET /api/settings/child-protection. Tier: kinderschutz: read.
func (h *Handler) GetSettings(w http.ResponseWriter, r *http.Request) {
	months, err := Months(r.Context(), h.db)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, months)
}

// PutSettings — PUT /api/settings/child-protection mit allen vier Arten in
// Monaten (0–120). Tier: kinderschutz: write.
func (h *Handler) PutSettings(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	var in map[Kind]int
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidBody, nil)
		return
	}
	if len(in) != len(Kinds) {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeValidation, nil)
		return
	}
	for k, v := range in {
		if !k.Valid() || v < 0 || v > MaxMonths {
			httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeValidation, nil)
			return
		}
	}
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	defer tx.Rollback() //nolint:errcheck // nach Commit wirkungslos
	for _, k := range Kinds {
		if _, err := tx.ExecContext(r.Context(), `
			INSERT INTO system_settings (key, value, updated_by) VALUES (?, ?, ?)
			ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_by = excluded.updated_by,
			       updated_at = CURRENT_TIMESTAMP`, settingKey(k), strconv.Itoa(in[k]), claims.UserID); err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	h.broadcast()
	w.WriteHeader(http.StatusNoContent)
}
