package dutynudge

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/dutyfairness"
	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
	"github.com/team-stuttgart/teamwerk-oss/internal/push"
)

// feedMaxAge: so lange bleibt eine ungesehene Einladung im Feed.
const feedMaxAge = 7 * 24 * time.Hour

// Handler bedient Feed, Antwort und Einstellungen der Dienst-Motivation.
type Handler struct {
	db  *sql.DB
	hub *hub.EventHub
}

func NewHandler(db *sql.DB, hub *hub.EventHub) *Handler { return &Handler{db: db, hub: hub} }

type gameDTO struct {
	ID       int    `json:"id"`
	Date     string `json:"date"`
	Time     string `json:"time"`
	Opponent string `json:"opponent"`
	Venue    string `json:"venue"`
}

type nudgeDTO struct {
	ID     int        `json:"id"`
	Kind   string     `json:"kind"`
	TeamID int        `json:"team_id"`
	Team   string     `json:"team"`
	Day    string     `json:"day,omitempty"`
	Game   *gameDTO   `json:"game,omitempty"`
	Slots  []openSlot `json:"slots"`
	// Progress: Teamziel = Plätze des Teams in der Saison, Countdown = Plätze
	// des Heimspieltags. Nie die Bilanz einer Familie.
	Progress *progress `json:"progress,omitempty"`
	// Helpers: Kinder der Mannschaft, deren Familien schon mitgeholfen haben
	// (Danke-Karte).
	Helpers int `json:"helpers"`
}

type pendingResponse struct {
	Items         []nudgeDTO `json:"items"`
	ThanksEnabled bool       `json:"thanks_enabled"`
}

// Pending — GET /api/duty-nudges/pending: eigene ungesehene Einladungen der
// letzten 7 Tage, Inhalt live gerechnet; Einladungen ohne freien Dienst
// fallen weg. Anzeige-Schalter aus → leer.
func (h *Handler) Pending(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	ctx := r.Context()
	st, err := LoadSettings(ctx, h.db)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	resp := pendingResponse{Items: []nudgeDTO{}, ThanksEnabled: st.Thanks}
	if !push.DisplayEnabled(h.db, claims.UserID, Category) {
		httpx.WriteJSON(w, http.StatusOK, resp)
		return
	}
	items, err := h.pending(ctx, claims.UserID, time.Now())
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	resp.Items = items
	httpx.WriteJSON(w, http.StatusOK, resp)
}

type storedNudge struct {
	id, teamID, gameID, slotID int
	kind, day                  string
}

func (h *Handler) pending(ctx context.Context, userID int, now time.Time) ([]nudgeDTO, error) {
	rows, err := h.db.QueryContext(ctx, `
		SELECT id, kind, COALESCE(team_id, 0), COALESCE(game_id, 0), COALESCE(slot_id, 0), COALESCE(day, '')
		FROM duty_nudges
		WHERE user_id = ? AND seen_at IS NULL AND created_at > ?
		ORDER BY id`, userID, now.Add(-feedMaxAge).UTC().Format("2006-01-02 15:04:05"))
	if err != nil {
		return nil, fmt.Errorf("dutynudge pending: %w", err)
	}
	var stored []storedNudge
	for rows.Next() {
		var n storedNudge
		if err := rows.Scan(&n.id, &n.kind, &n.teamID, &n.gameID, &n.slotID, &n.day); err != nil {
			rows.Close()
			return nil, err
		}
		stored = append(stored, n)
	}
	rows.Close()
	if err := rows.Err(); err != nil || len(stored) == 0 {
		return []nudgeDTO{}, err
	}

	seasonID, err := activeSeason(ctx, h.db)
	if err != nil || seasonID == 0 {
		return []nudgeDTO{}, err
	}
	data, err := loadRunData(ctx, h.db, seasonID, now)
	if err != nil {
		return nil, err
	}
	names, err := teamLongNames(ctx, h.db)
	if err != nil {
		return nil, err
	}
	snap, err := dutyfairness.Compute(ctx, h.db, seasonID)
	if err != nil {
		return nil, err
	}

	out := []nudgeDTO{}
	for _, n := range stored {
		dto := nudgeDTO{ID: n.id, Kind: n.kind, TeamID: n.teamID, Team: names[n.teamID], Day: n.day,
			Helpers: helpers(snap, n.teamID)}
		switch n.kind {
		case KindEinladung:
			dto.Slots = slotsWhere(data.slots, func(s openSlot) bool { return s.GameID == n.gameID }, n.slotID)
			if g, err := h.game(ctx, n.gameID); err == nil {
				dto.Game = g
			}
		case KindCountdown:
			dto.Slots = slotsWhere(data.slots, func(s openSlot) bool {
				return s.Date == n.day && s.home() && slices.Contains(s.Teams, n.teamID)
			}, 0)
			p := data.days[n.day]
			if p.Total == 0 {
				p, _ = dayProgress(ctx, h.db, seasonID, n.day)
			}
			dto.Progress = &p
		case KindTeamziel:
			dto.Slots = slotsWhere(data.slots, func(s openSlot) bool { return slices.Contains(s.Teams, n.teamID) }, 0)
			p := data.progress[n.teamID]
			dto.Progress = &p
		}
		if len(dto.Slots) == 0 {
			continue
		}
		out = append(out, dto)
	}
	return out, nil
}

// slotsWhere: bis zu feedMaxSlots passende Slots, der bevorzugte zuerst.
func slotsWhere(all []openSlot, keep func(openSlot) bool, preferred int) []openSlot {
	var out []openSlot
	for _, s := range all {
		if keep(s) {
			out = append(out, s)
		}
	}
	if i := slices.IndexFunc(out, func(s openSlot) bool { return s.ID == preferred }); i > 0 {
		s := out[i]
		out = slices.Delete(out, i, i+1)
		out = slices.Insert(out, 0, s)
	}
	if len(out) > feedMaxSlots {
		out = out[:feedMaxSlots]
	}
	return out
}

// helpers zählt die Kinder des Teams, für die schon ein Dienst geleistet oder
// eingetragen ist — für das Danke, ohne Namen.
func helpers(snap *dutyfairness.Snapshot, teamID int) int {
	team := snap.Teams[teamID]
	if team == nil {
		return 0
	}
	n := 0
	for _, p := range team.Members {
		if p.Geleistet+p.Vorhersage > 0 {
			n++
		}
	}
	return n
}

func (h *Handler) game(ctx context.Context, id int) (*gameDTO, error) {
	var g gameDTO
	err := h.db.QueryRowContext(ctx, `
		SELECT g.id, substr(g.date, 1, 10), g.time, g.opponent, COALESCE(v.name, '')
		FROM games g LEFT JOIN venues v ON v.id = g.venue_id WHERE g.id = ?`, id).
		Scan(&g.ID, &g.Date, &g.Time, &g.Opponent, &g.Venue)
	if err != nil {
		return nil, err
	}
	return &g, nil
}

var validResponses = []string{"accepted", "declined", "seen"}

// Respond — POST /api/duty-nudges/{id}/respond {response}: markiert die eigene
// Einladung als gesehen und hält accepted/declined fest. Fremd oder unbekannt
// → 404 (vor der Validierung des Bodys, damit 400 keine Existenz verrät).
func (h *Handler) Respond(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	id, ok := httpx.PathID(r, "id")
	if !ok {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, nil)
		return
	}
	var owner int
	err := h.db.QueryRowContext(r.Context(), `SELECT user_id FROM duty_nudges WHERE id = ?`, id).Scan(&owner)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && owner != claims.UserID) {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return
	}
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	var req struct {
		Response string `json:"response"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || !slices.Contains(validResponses, req.Response) {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidBody, err)
		return
	}
	var response any
	if req.Response != "seen" {
		response = req.Response
	}
	if _, err := h.db.ExecContext(r.Context(), `
		UPDATE duty_nudges
		SET seen_at = COALESCE(seen_at, CURRENT_TIMESTAMP),
		    response = COALESCE(?, response),
		    responded_at = CASE WHEN ? IS NULL THEN responded_at ELSE CURRENT_TIMESTAMP END
		WHERE id = ? AND user_id = ?`, response, response, id, claims.UserID); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	// Andere Geräte des Nutzers schließen das Sheet.
	h.hub.BroadcastToUser(claims.UserID, "duty-nudges")
	w.WriteHeader(http.StatusNoContent)
}

type functionOption struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

type settingsResponse struct {
	Settings
	Functions []functionOption `json:"functions"`
	// Candidates: Konten, die heute unter der Schwelle lägen (nach Ausnahmen,
	// ohne Mindestabstand und Varianten).
	Candidates int `json:"candidates"`
}

// GetSettings — GET /api/settings/duty-nudges.
func (h *Handler) GetSettings(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	st, err := LoadSettings(ctx, h.db)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	fns, err := h.functions(ctx)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	n, err := h.candidates(ctx, st)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, settingsResponse{Settings: st, Functions: fns, Candidates: n})
}

// PutSettings — PUT /api/settings/duty-nudges.
func (h *Handler) PutSettings(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	var st Settings
	if err := json.NewDecoder(r.Body).Decode(&st); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidBody, err)
		return
	}
	if st.Variants == nil {
		st.Variants = []string{}
	}
	if err := st.Validate(r.Context(), h.db); err != nil {
		if errors.Is(err, ErrValidation) {
			httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeValidation, err)
			return
		}
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if err := SaveSettings(r.Context(), h.db, st, claims.UserID); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	h.hub.Broadcast("duty-nudge-settings")
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) functions(ctx context.Context) ([]functionOption, error) {
	rows, err := h.db.QueryContext(ctx, `
		SELECT key, label FROM club_functions WHERE archived_at IS NULL ORDER BY sort_order, label`)
	if err != nil {
		return nil, fmt.Errorf("dutynudge functions: %w", err)
	}
	defer rows.Close()
	out := []functionOption{}
	for rows.Next() {
		var f functionOption
		if err := rows.Scan(&f.Key, &f.Label); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (h *Handler) candidates(ctx context.Context, st Settings) (int, error) {
	seasonID, err := activeSeason(ctx, h.db)
	if err != nil || seasonID == 0 {
		return 0, err
	}
	snap, err := dutyfairness.Compute(ctx, h.db, seasonID)
	if err != nil {
		return 0, err
	}
	targets, err := findTargets(ctx, h.db, snap, st, nil)
	return len(targets), err
}
