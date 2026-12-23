package members

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
)

// Sportprofil am Mitglied (Change spielerentwicklung-integriert): geordnete
// Positionen und Wurfhand, eine Quelle für Mitgliederliste, Stammdaten,
// Kaderplanung, Spielerakte und Entwicklungsansicht.

// sportProfileEvent: Live-Event der Entwicklungsansichten (development.Event);
// als Literal, weil Domain-Packages sich nicht importieren.
const sportProfileEvent = "player-development"

// SportProfile ist die Antwort von GET /api/members/{id}/sport-profile.
type SportProfile struct {
	Positions    PositionList `json:"positions"`
	ThrowingHand string       `json:"throwing_hand"`
	CanEdit      bool         `json:"can_edit"`
}

type sportAccess int

const (
	sportNone sportAccess = iota
	sportRead
	sportWrite
)

// activeKaderOfMember: Kader (Mannschaften und Übungsgruppen) der aktiven
// Saison, in deren Stamm- oder erweitertem Kader das Mitglied steht.
func (h *Handler) activeKaderOfMember(ctx context.Context, memberID int) ([]int, error) {
	rows, err := h.db.QueryContext(ctx, `
		SELECT k.id FROM kader k
		JOIN seasons s ON s.id = k.season_id AND s.is_active = 1
		WHERE EXISTS (SELECT 1 FROM kader_members km WHERE km.kader_id = k.id AND km.member_id = ?)
		   OR EXISTS (SELECT 1 FROM kader_extended_members kem WHERE kem.kader_id = k.id AND kem.member_id = ?)`,
		memberID, memberID)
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

// sportProfileAccess: schreiben mit vereinsweitem mitglieder: write oder
// kader: write für einen Kader der aktiven Saison des Mitglieds; lesen, wer das
// Mitglied ohnehin sieht (mitglieder: read, Kader- oder Entwicklungsrecht im
// Kader, das Mitglied selbst und seine Eltern). Sonst kein Zugriff (404).
func (h *Handler) sportProfileAccess(ctx context.Context, claims *auth.Claims, memberID int) (sportAccess, error) {
	if claims == nil {
		return sportNone, nil
	}
	if claims.Can(rights.Mitglieder, rights.Write) {
		return sportWrite, nil
	}
	kader, err := h.activeKaderOfMember(ctx, memberID)
	if err != nil {
		return sportNone, err
	}
	best := sportNone
	if claims.Can(rights.Mitglieder, rights.Read) || h.isOwnerOrParent(ctx, claims, memberID) {
		best = sportRead
	}
	for _, k := range kader {
		if claims.CanInKader(rights.Kader, rights.Write, k) {
			return sportWrite, nil
		}
		if claims.CanInKader(rights.Kader, rights.Read, k) || claims.CanInKader(rights.Spielerentwicklung, rights.Read, k) {
			best = sportRead
		}
	}
	return best, nil
}

func (h *Handler) loadSportProfile(ctx context.Context, memberID int) (SportProfile, error) {
	var sp SportProfile
	err := h.db.QueryRowContext(ctx, `SELECT positions, throwing_hand FROM members WHERE id = ?`, memberID).
		Scan(&sp.Positions, &sp.ThrowingHand)
	return sp, err
}

// GetSportProfile — GET /api/members/{id}/sport-profile (authenticated,
// Objektprüfung hier): Positionen, Wurfhand und ob der Aufrufer sie ändern darf.
func (h *Handler) GetSportProfile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, ok := httpx.PathID(r, "id")
	if !ok {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, nil)
		return
	}
	sp, err := h.loadSportProfile(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return
	}
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	a, err := h.sportProfileAccess(ctx, auth.ClaimsFromCtx(ctx), id)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if a == sportNone {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return
	}
	sp.CanEdit = a == sportWrite
	httpx.WriteJSON(w, http.StatusOK, sp)
}

type sportProfileInput struct {
	Positions    []string `json:"positions"`
	ThrowingHand string   `json:"throwing_hand"`
}

// PutSportProfile — PUT /api/members/{id}/sport-profile (authenticated,
// Objektprüfung hier). Fremdes Mitglied 404, sichtbares ohne Schreibrecht 403,
// unbekannte oder doppelte Position bzw. Wurfhand 400.
func (h *Handler) PutSportProfile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, ok := httpx.PathID(r, "id")
	if !ok {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, nil)
		return
	}
	var exists bool
	if err := h.db.QueryRowContext(ctx, `SELECT COUNT(*) > 0 FROM members WHERE id = ?`, id).Scan(&exists); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if !exists {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return
	}
	a, err := h.sportProfileAccess(ctx, auth.ClaimsFromCtx(ctx), id)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	switch a {
	case sportNone:
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return
	case sportRead:
		httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden, nil)
		return
	}
	var in sportProfileInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidBody, err)
		return
	}
	positions, err := ValidatePositions(in.Positions)
	if err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeValidation, nil)
		return
	}
	if ValidateThrowingHand(in.ThrowingHand) != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeValidation, nil)
		return
	}
	if _, err := h.db.ExecContext(ctx, `UPDATE members SET positions = ?, throwing_hand = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		positionsJSON(positions), in.ThrowingHand, id); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	h.broadcastMembers(ctx, []int{id})
	if h.hub != nil {
		h.hub.Broadcast(sportProfileEvent)
	}
	sp, err := h.loadSportProfile(ctx, id)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	sp.CanEdit = true
	httpx.WriteJSON(w, http.StatusOK, sp)
}
