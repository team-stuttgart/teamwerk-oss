// Package scoreboard: Anzeigetafel für Trainingsspiele (Change
// trainingsspiel-scoreboard). Der Zeitnehmer-Dienst bedient die Tafel, alle
// anderen mit Zugriff aufs Spiel lesen den Stand live. Die Spieluhr läuft im
// Browser; der Server speichert Ereignisse und den Uhrzustand zum Wiederherstellen.
package scoreboard

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
)

// operatorTTL: so lange ohne Aktion hält die Schreibsperre des Bedieners.
const operatorTTL = 10 * time.Minute

const (
	maxPeriods  = 20
	maxNameLen  = 40
	maxTeamName = 60
)

// Domänen-Fehlercodes, die das Frontend auswertet.
const (
	codeClosed        = "scoreboard_closed"
	codeOperatorBusy  = "operator_busy"
	codeNoScoreboard  = "scoreboard_missing"
	codePeriodHasEvts = "period_has_events"
	codeNotLatest     = "not_latest_event"
	codeInvalidPeriod = "invalid_period"
	codeLastPeriod    = "last_period"
)

type Handler struct {
	db  *sql.DB
	hub *hub.EventHub
	now func() time.Time
}

func NewHandler(db *sql.DB, h *hub.EventHub) *Handler {
	return &Handler{db: db, hub: h, now: time.Now}
}

type gameInfo struct {
	ID         int
	Date       string
	IsTraining bool
	IsHome     bool
	Opponent   string
}

func (h *Handler) loadGame(ctx context.Context, id int) (*gameInfo, error) {
	g := &gameInfo{ID: id}
	var training, home int
	err := h.db.QueryRowContext(ctx,
		`SELECT date, is_training, is_home, opponent FROM games WHERE id = ?`, id).
		Scan(&g.Date, &training, &home, &g.Opponent)
	if err != nil {
		return nil, err
	}
	g.IsTraining, g.IsHome = training == 1, home == 1
	return g, nil
}

// gate prüft, dass das Spiel ein sichtbares Trainingsspiel ist (sonst 404: die
// Existenz fremder Spiele bleibt unerratbar) und, bei needOperate, dass der
// Aufrufer bedienen darf (sonst 403). Bei false hat gate schon geantwortet.
func (h *Handler) gate(w http.ResponseWriter, r *http.Request, needOperate bool) (g *gameInfo, claims *auth.Claims, canOp, ok bool) {
	id, valid := httpx.PathID(r, "id")
	if !valid {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, nil)
		return
	}
	claims = auth.ClaimsFromCtx(r.Context())
	g, err := h.loadGame(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return
	}
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if !g.IsTraining {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return
	}
	canOp, err = h.canOperate(r.Context(), claims, id)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	visible := canOp
	if !visible {
		visible, err = auth.UserCanSeeGame(r.Context(), h.db, claims.UserID, id)
		if err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
			return
		}
	}
	if !visible {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return
	}
	if needOperate && !canOp {
		httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden, nil)
		return
	}
	return g, claims, canOp, true
}

// writeGate ist gate für Schreibrouten: Bedienrecht plus nicht abgeschlossen.
func (h *Handler) writeGate(w http.ResponseWriter, r *http.Request) (g *gameInfo, claims *auth.Claims, ok bool) {
	g, claims, _, ok = h.gate(w, r, true)
	if !ok {
		return nil, nil, false
	}
	// lidar:ignore nilaway:nil-panic -- bei ok=true aus gate sind g und claims gesetzt
	if closedAt(g.Date, h.now()) {
		httpx.WriteError(w, r, http.StatusConflict, codeClosed, nil)
		return nil, nil, false
	}
	return g, claims, true
}

// acquire setzt oder verlängert die Schreibsperre des Aufrufers. Hält ein
// anderer sie noch (innerhalb operatorTTL), ist das ein Konflikt.
func (h *Handler) acquire(ctx context.Context, tx *sql.Tx, gameID, userID int) (busy bool, err error) {
	var op sql.NullInt64
	var seen sql.NullString
	if err := tx.QueryRowContext(ctx,
		`SELECT operator_user_id, operator_seen_at FROM game_scoreboards WHERE game_id = ?`, gameID).
		Scan(&op, &seen); err != nil {
		return false, err
	}
	now := h.now().UTC()
	if op.Valid && int(op.Int64) != userID {
		if t, ok := parseDBTime(seen); ok && now.Sub(t) < operatorTTL {
			return true, nil
		}
	}
	_, err = tx.ExecContext(ctx,
		`UPDATE game_scoreboards SET operator_user_id = ?, operator_seen_at = ? WHERE game_id = ?`,
		userID, now.Format(dbTime), gameID)
	return false, err
}

// broadcastChanged meldet allen mit Zugriff aufs Spiel (und dem Bediener), dass
// sich die Tafel geändert hat.
func (h *Handler) broadcastChanged(ctx context.Context, gameID, actingUserID int) {
	if h.hub == nil {
		return
	}
	ids := hub.NewAudience(h.db).GameAudience(ctx, gameID)
	h.hub.BroadcastToUsers(append(ids, actingUserID), "scoreboard-changed")
}

func (h *Handler) respond(w http.ResponseWriter, r *http.Request, g *gameInfo, userID int, canOp bool, status int) {
	st, err := h.buildState(r.Context(), g, userID, canOp)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	httpx.WriteJSON(w, status, st)
}

// GET /api/games/{id}/scoreboard
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	g, claims, canOp, ok := h.gate(w, r, false)
	if !ok {
		return
	}
	// lidar:ignore nilaway:nil-panic -- bei ok=true aus gate sind g und claims gesetzt
	h.respond(w, r, g, claims.UserID, canOp, http.StatusOK)
}

type periodIn struct {
	ID      *int   `json:"id"`
	Name    string `json:"name"`
	Minutes *int   `json:"minutes"`
}

type putRequest struct {
	HomeName *string     `json:"home_name"`
	AwayName *string     `json:"away_name"`
	Periods  *[]periodIn `json:"periods"`
}

func validName(s string, max int) bool {
	n := utf8.RuneCountInString(strings.TrimSpace(s))
	return n >= 1 && n <= max
}

// PUT /api/games/{id}/scoreboard — Einrichten und Konfigurieren (Namen, Abschnitte).
func (h *Handler) Put(w http.ResponseWriter, r *http.Request) {
	g, claims, ok := h.writeGate(w, r)
	if !ok {
		return
	}
	var req putRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidBody, nil)
		return
	}
	if req.HomeName != nil && !validName(*req.HomeName, maxTeamName) ||
		req.AwayName != nil && !validName(*req.AwayName, maxTeamName) {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeValidation, nil)
		return
	}
	if req.Periods != nil {
		ps := *req.Periods
		if len(ps) < 1 || len(ps) > maxPeriods {
			httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeValidation, nil)
			return
		}
		for _, p := range ps {
			if !validName(p.Name, maxNameLen) || p.Minutes != nil && (*p.Minutes < 1 || *p.Minutes > 180) {
				httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeValidation, nil)
				return
			}
		}
	}

	ctx := r.Context()
	tx, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	defer tx.Rollback()

	var exists int
	// lidar:ignore nilaway:nil-panic -- bei ok=true aus gate sind g und claims gesetzt
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM game_scoreboards WHERE game_id = ?`, g.ID).Scan(&exists); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if exists == 0 {
		if req.Periods == nil {
			httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeValidation, nil)
			return
		}
		home, away := h.defaultNames(ctx, g)
		if req.HomeName != nil {
			home = strings.TrimSpace(*req.HomeName)
		}
		if req.AwayName != nil {
			away = strings.TrimSpace(*req.AwayName)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO game_scoreboards (game_id, home_name, away_name, created_by) VALUES (?,?,?,?)`,
			// lidar:ignore nilaway:nil-panic -- bei ok=true aus gate sind g und claims gesetzt
			g.ID, home, away, claims.UserID); err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
			return
		}
	} else {
		if req.HomeName != nil {
			tx.ExecContext(ctx, `UPDATE game_scoreboards SET home_name = ? WHERE game_id = ?`, strings.TrimSpace(*req.HomeName), g.ID)
		}
		if req.AwayName != nil {
			tx.ExecContext(ctx, `UPDATE game_scoreboards SET away_name = ? WHERE game_id = ?`, strings.TrimSpace(*req.AwayName), g.ID)
		}
	}

	busy, err := h.acquire(ctx, tx, g.ID, claims.UserID)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if busy {
		httpx.WriteError(w, r, http.StatusConflict, codeOperatorBusy, nil)
		return
	}

	if req.Periods != nil {
		if status, code, err := h.applyPeriods(ctx, tx, g.ID, *req.Periods); err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
			return
		} else if status != 0 {
			httpx.WriteError(w, r, status, code, nil)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	h.broadcastChanged(ctx, g.ID, claims.UserID)
	h.respond(w, r, g, claims.UserID, true, http.StatusOK)
}

// applyPeriods ersetzt die Abschnittsliste: Einträge mit id werden aktualisiert,
// ohne id neu angelegt, fehlende gelöscht (nur ohne Ereignisse, sonst 409).
func (h *Handler) applyPeriods(ctx context.Context, tx *sql.Tx, gameID int, in []periodIn) (status int, code string, err error) {
	existing := map[int]bool{}
	rows, err := tx.QueryContext(ctx, `SELECT id FROM scoreboard_periods WHERE game_id = ?`, gameID)
	if err != nil {
		return 0, "", err
	}
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, "", err
		}
		existing[id] = true
	}
	rows.Close()
	keep := map[int]bool{}
	for _, p := range in {
		if p.ID != nil {
			if !existing[*p.ID] {
				return http.StatusBadRequest, codeInvalidPeriod, nil // fremde Abschnitts-id
			}
			keep[*p.ID] = true
		}
	}
	for id := range existing {
		if keep[id] {
			continue
		}
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM scoreboard_events WHERE period_id = ?`, id).Scan(&n); err != nil {
			return 0, "", err
		}
		if n > 0 {
			return http.StatusConflict, codePeriodHasEvts, nil
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM scoreboard_periods WHERE id = ?`, id); err != nil {
			return 0, "", err
		}
	}
	// Positionen UNIQUE: erst wegschieben, dann neu vergeben.
	if _, err := tx.ExecContext(ctx, `UPDATE scoreboard_periods SET position = position + 1000 WHERE game_id = ?`, gameID); err != nil {
		return 0, "", err
	}
	var firstID int64
	for i, p := range in {
		var mins any
		if p.Minutes != nil {
			mins = *p.Minutes
		}
		name := strings.TrimSpace(p.Name)
		if p.ID != nil {
			if _, err := tx.ExecContext(ctx,
				`UPDATE scoreboard_periods SET position = ?, name = ?, minutes = ? WHERE id = ?`, i, name, mins, *p.ID); err != nil {
				return 0, "", err
			}
			if i == 0 {
				firstID = int64(*p.ID)
			}
			continue
		}
		res, err := tx.ExecContext(ctx,
			`INSERT INTO scoreboard_periods (game_id, position, name, minutes) VALUES (?,?,?,?)`, gameID, i, name, mins)
		if err != nil {
			return 0, "", err
		}
		if i == 0 {
			firstID, _ = res.LastInsertId()
		}
	}
	// current_period_id gültig halten: fehlt oder gelöscht → erster Abschnitt.
	_, err = tx.ExecContext(ctx, `
		UPDATE game_scoreboards SET current_period_id = ?
		WHERE game_id = ? AND (current_period_id IS NULL
		      OR current_period_id NOT IN (SELECT id FROM scoreboard_periods WHERE game_id = ?))`,
		firstID, gameID, gameID)
	return 0, "", err
}

type eventIn struct {
	Side     string `json:"side"`
	Kind     string `json:"kind"`
	PeriodID *int   `json:"period_id"`
	ClockSec *int   `json:"clock_sec"`
}

// currentClock: Uhrstand jetzt (Stand beim letzten Stopp plus die laufende Zeit).
func (h *Handler) currentClock(clockSec int, started sql.NullString) int {
	if t, ok := parseDBTime(started); ok {
		if d := int(h.now().UTC().Sub(t).Seconds()); d > 0 {
			return clockSec + d
		}
	}
	return clockSec
}

// POST /api/games/{id}/scoreboard/events
func (h *Handler) AddEvent(w http.ResponseWriter, r *http.Request) {
	g, claims, ok := h.writeGate(w, r)
	if !ok {
		return
	}
	var req eventIn
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidBody, nil)
		return
	}
	if (req.Side != sideHome && req.Side != sideAway) || !validKinds[req.Kind] ||
		req.ClockSec != nil && (*req.ClockSec < 0 || *req.ClockSec > 24*3600) {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeValidation, nil)
		return
	}
	ctx := r.Context()
	tx, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	defer tx.Rollback()

	var current sql.NullInt64
	var clockSec int
	var started sql.NullString
	err = tx.QueryRowContext(ctx,
		`SELECT current_period_id, clock_sec, clock_started_at FROM game_scoreboards WHERE game_id = ?`, g.ID).
		Scan(&current, &clockSec, &started)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.WriteError(w, r, http.StatusConflict, codeNoScoreboard, nil)
		return
	}
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	busy, err := h.acquire(ctx, tx, g.ID, claims.UserID)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if busy {
		httpx.WriteError(w, r, http.StatusConflict, codeOperatorBusy, nil)
		return
	}

	periodID := int(current.Int64)
	if req.PeriodID != nil {
		periodID = *req.PeriodID
	}
	var n int
	tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM scoreboard_periods WHERE id = ? AND game_id = ?`, periodID, g.ID).Scan(&n)
	if n == 0 {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeValidation, nil)
		return
	}
	clock := h.currentClock(clockSec, started)
	if req.ClockSec != nil {
		clock = *req.ClockSec
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO scoreboard_events (game_id, seq, period_id, clock_sec, side, kind, created_by)
		VALUES (?, (SELECT COALESCE(MAX(seq), 0) + 1 FROM scoreboard_events WHERE game_id = ?), ?, ?, ?, ?, ?)`,
		g.ID, g.ID, periodID, clock, req.Side, req.Kind, claims.UserID); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if err := tx.Commit(); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	h.broadcastChanged(ctx, g.ID, claims.UserID)
	h.respond(w, r, g, claims.UserID, true, http.StatusCreated)
}

// DELETE /api/games/{id}/scoreboard/events/{eventId} — nimmt das jüngste
// Ereignis zurück (es bleibt im Verlauf, zählt aber nicht mehr).
func (h *Handler) UndoEvent(w http.ResponseWriter, r *http.Request) {
	g, claims, ok := h.writeGate(w, r)
	if !ok {
		return
	}
	eventID, valid := httpx.PathID(r, "eventId")
	if !valid {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, nil)
		return
	}
	ctx := r.Context()
	tx, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	defer tx.Rollback()

	var latest int
	err = tx.QueryRowContext(ctx,
		`SELECT id FROM scoreboard_events WHERE game_id = ? AND undone = 0 ORDER BY seq DESC LIMIT 1`, g.ID).Scan(&latest)
	var owned int
	tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM scoreboard_events WHERE id = ? AND game_id = ?`, eventID, g.ID).Scan(&owned)
	if owned == 0 {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return
	}
	if err != nil || latest != eventID {
		httpx.WriteError(w, r, http.StatusConflict, codeNotLatest, nil)
		return
	}
	busy, err := h.acquire(ctx, tx, g.ID, claims.UserID)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if busy {
		httpx.WriteError(w, r, http.StatusConflict, codeOperatorBusy, nil)
		return
	}
	res, err := tx.ExecContext(ctx, `UPDATE scoreboard_events SET undone = 1 WHERE id = ? AND game_id = ?`, eventID, g.ID)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return
	}
	if err := tx.Commit(); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	h.broadcastChanged(ctx, g.ID, claims.UserID)
	h.respond(w, r, g, claims.UserID, true, http.StatusOK)
}

type clockIn struct {
	Action   string `json:"action"` // start | stop | next
	ClockSec *int   `json:"clock_sec"`
}

// POST /api/games/{id}/scoreboard/clock — Uhr starten/stoppen, Abschnitt weiter.
func (h *Handler) Clock(w http.ResponseWriter, r *http.Request) {
	g, claims, ok := h.writeGate(w, r)
	if !ok {
		return
	}
	var req clockIn
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil ||
		(req.Action != "start" && req.Action != "stop" && req.Action != "next") ||
		req.ClockSec != nil && (*req.ClockSec < 0 || *req.ClockSec > 24*3600) {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidBody, nil)
		return
	}
	ctx := r.Context()
	tx, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	defer tx.Rollback()

	var current sql.NullInt64
	var clockSec int
	var started sql.NullString
	err = tx.QueryRowContext(ctx,
		`SELECT current_period_id, clock_sec, clock_started_at FROM game_scoreboards WHERE game_id = ?`, g.ID).
		Scan(&current, &clockSec, &started)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.WriteError(w, r, http.StatusConflict, codeNoScoreboard, nil)
		return
	}
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	busy, err := h.acquire(ctx, tx, g.ID, claims.UserID)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if busy {
		httpx.WriteError(w, r, http.StatusConflict, codeOperatorBusy, nil)
		return
	}

	now := h.now().UTC().Format(dbTime)
	switch req.Action {
	case "start":
		if _, ok := parseDBTime(started); !ok {
			if req.ClockSec != nil {
				clockSec = *req.ClockSec
			}
			_, err = tx.ExecContext(ctx,
				`UPDATE game_scoreboards SET clock_sec = ?, clock_started_at = ? WHERE game_id = ?`, clockSec, now, g.ID)
		}
	case "stop":
		stopAt := h.currentClock(clockSec, started)
		if req.ClockSec != nil {
			stopAt = *req.ClockSec
		}
		_, err = tx.ExecContext(ctx,
			`UPDATE game_scoreboards SET clock_sec = ?, clock_started_at = NULL WHERE game_id = ?`, stopAt, g.ID)
	case "next":
		var nextID sql.NullInt64
		tx.QueryRowContext(ctx, `
			SELECT id FROM scoreboard_periods
			WHERE game_id = ? AND position > (SELECT position FROM scoreboard_periods WHERE id = ?)
			ORDER BY position LIMIT 1`, g.ID, current.Int64).Scan(&nextID)
		if !nextID.Valid {
			httpx.WriteError(w, r, http.StatusConflict, codeLastPeriod, nil)
			return
		}
		_, err = tx.ExecContext(ctx,
			`UPDATE game_scoreboards SET current_period_id = ?, clock_sec = 0, clock_started_at = NULL WHERE game_id = ?`,
			nextID.Int64, g.ID)
	}
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if err := tx.Commit(); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	h.broadcastChanged(ctx, g.ID, claims.UserID)
	h.respond(w, r, g, claims.UserID, true, http.StatusOK)
}

// POST /api/games/{id}/scoreboard/claim — Bedienung übernehmen (z. B. wenn das
// Gerät des bisherigen Bedieners ausfällt).
func (h *Handler) Claim(w http.ResponseWriter, r *http.Request) {
	g, claims, ok := h.writeGate(w, r)
	if !ok {
		return
	}
	res, err := h.db.ExecContext(r.Context(),
		`UPDATE game_scoreboards SET operator_user_id = ?, operator_seen_at = ? WHERE game_id = ?`,
		claims.UserID, h.now().UTC().Format(dbTime), g.ID)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		httpx.WriteError(w, r, http.StatusConflict, codeNoScoreboard, nil)
		return
	}
	h.broadcastChanged(r.Context(), g.ID, claims.UserID)
	h.respond(w, r, g, claims.UserID, true, http.StatusOK)
}
