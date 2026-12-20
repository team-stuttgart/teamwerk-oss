package clubfunctions

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
)

// Live-Update-Events: club-functions an alle (Verwaltung, Auswahllisten),
// permissions-changed an die Träger der geänderten Funktion — ihr Frontend
// holt daraufhin einen neuen Token (Spec funktionsrechte).
const (
	eventClubFunctions      = "club-functions"
	eventPermissionsChanged = "permissions-changed"
)

// Fehlercodes, die das Frontend matcht.
const (
	codeOwnFunction  = "own_function"
	codeSensitive    = "sensitive_block"
	codeProperties   = "properties_admin_only"
	codeSystem       = "system_function"
	codeKeyReserved  = "key_reserved"
	codeInvalidLevel = "invalid_level"
	codeUnknownBlock = "unknown_block"
)

// RequireMaintainer lässt nur die Pflegeberechtigten durch: System-Rolle admin
// oder die Funktion rights.MaintainerKey laut Token. Welche Funktionen jemand selbst
// trägt, prüft checkEdit zusätzlich gegen die DB.
func (h *Handler) RequireMaintainer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := auth.ClaimsFromCtx(r.Context())
		if c == nil || (c.Role != auth.RoleAdmin && !c.Grant().HasKey(rights.MaintainerKey)) {
			httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden, nil)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Function ist eine Vereinsfunktion in der Verwaltung.
type Function struct {
	ID                 int    `json:"id"`
	Key                string `json:"key"`
	Label              string `json:"label"`
	Description        string `json:"description"`
	Scope              string `json:"scope"`
	ExternAllowed      bool   `json:"extern_allowed"`
	LeadershipGroup    bool   `json:"leadership_group"`
	ChatVisibleDefault bool   `json:"chat_visible_default"`
	IsPlayer           bool   `json:"is_player"`
	// ChildProtectionRequired: Träger brauchen Kinderschutz-Nachweise.
	ChildProtectionRequired bool              `json:"child_protection_required"`
	IsSystem                bool              `json:"is_system"`
	SortOrder               int               `json:"sort_order"`
	Archived                bool              `json:"archived"`
	Permissions             map[string]string `json:"permissions"`
	MemberCount             int               `json:"member_count"`
	// Own: der Aufrufer trägt die Funktion laut DB — ohne System-Rolle admin
	// darf er sie nicht ändern (E6b).
	Own bool `json:"own"`
}

// Block beschreibt einen Katalog-Block für die Oberfläche.
type Block struct {
	Block       string `json:"block"`
	Label       string `json:"label"`
	HasRead     bool   `json:"has_read"`
	TeamCapable bool   `json:"team_capable"`
	// SensitiveFrom: ab dieser Stufe nur durch admin ("read"/"write", leer =
	// nicht sensibel).
	SensitiveFrom string `json:"sensitive_from"`
	// Erklärung für die Oberfläche (rights.Explain): was der Block umfasst und
	// was „lesen“, „schreiben“ und eine Mannschaftsfunktion freischalten.
	Description string   `json:"description"`
	ReadItems   []string `json:"read_items"`
	WriteItems  []string `json:"write_items"`
	TeamText    string   `json:"team_text"`
}

type listResponse struct {
	Functions []Function `json:"functions"`
	Blocks    []Block    `json:"blocks"`
	// IsAdmin: der Aufrufer hat die System-Rolle admin (darf sensible Blöcke,
	// Eigenschaften und eigene Funktionen ändern).
	IsAdmin bool `json:"is_admin"`
}

func (s state) toLevels() map[string]string {
	out := map[string]string{}
	for b, l := range s.Levels {
		out[string(b)] = l.String()
	}
	return out
}

// load liest eine Funktion samt Stufen; sql.ErrNoRows, wenn es sie nicht gibt.
func (h *Handler) load(ctx context.Context, id int) (Function, state, error) {
	var f Function
	err := h.db.QueryRowContext(ctx, `
		SELECT id, key, label, description, scope, extern_allowed, leadership_group,
		       chat_visible_default, is_player, child_protection_required, is_system, sort_order,
		       archived_at IS NOT NULL,
		       (SELECT COUNT(*) FROM member_club_functions WHERE function = club_functions.key)
		FROM club_functions WHERE id = ?`, id).Scan(
		&f.ID, &f.Key, &f.Label, &f.Description, &f.Scope, &f.ExternAllowed, &f.LeadershipGroup,
		&f.ChatVisibleDefault, &f.IsPlayer, &f.ChildProtectionRequired, &f.IsSystem, &f.SortOrder, &f.Archived, &f.MemberCount)
	if err != nil {
		return Function{}, state{}, err
	}
	st := state{Key: f.Key, Scope: f.Scope, ExternAllowed: f.ExternAllowed, Leadership: f.LeadershipGroup,
		ChatVisibleDefault: f.ChatVisibleDefault, IsPlayer: f.IsPlayer, IsSystem: f.IsSystem,
		ChildProtection: f.ChildProtectionRequired,
		Levels:          map[rights.Block]rights.Level{}}
	rows, err := h.db.QueryContext(ctx, `SELECT block, level FROM club_function_permissions WHERE function_id = ?`, id)
	if err != nil {
		return Function{}, state{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var b, l string
		if err := rows.Scan(&b, &l); err != nil {
			return Function{}, state{}, err
		}
		st.Levels[rights.Block(b)] = rights.ParseLevel(l)
	}
	f.Permissions = st.toLevels()
	return f, st, rows.Err()
}

// actorHolds liest die Funktionsschlüssel, die der Aufrufer laut DB trägt —
// maßgeblich für E6b, nicht der Token.
func (h *Handler) actorHolds(ctx context.Context, userID int) ([]string, error) {
	rows, err := h.db.QueryContext(ctx, `
		SELECT DISTINCT mcf.function FROM member_club_functions mcf
		JOIN members m ON m.id = mcf.member_id WHERE m.user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var keys []string
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, err
		}
		keys = append(keys, k)
	}
	return keys, rows.Err()
}

// holders liefert die Nutzer, die die Funktion tragen.
func (h *Handler) holders(ctx context.Context, key string) ([]int, error) {
	rows, err := h.db.QueryContext(ctx, `
		SELECT DISTINCT m.user_id FROM member_club_functions mcf
		JOIN members m ON m.id = mcf.member_id
		WHERE mcf.function = ? AND m.user_id IS NOT NULL ORDER BY m.user_id`, key)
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

// List liefert alle Funktionen mit Stufen und den Katalog.
// GET /api/club-functions (Pflege-Gate).
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	holds, err := h.actorHolds(r.Context(), claims.UserID)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	rows, err := h.db.QueryContext(r.Context(), `SELECT id FROM club_functions ORDER BY sort_order, label`)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
			return
		}
		ids = append(ids, id)
	}
	rows.Close()
	resp := listResponse{Functions: []Function{}, IsAdmin: claims.Role == auth.RoleAdmin}
	for _, id := range ids {
		f, _, err := h.load(r.Context(), id)
		if err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
			return
		}
		f.Own = slices.Contains(holds, f.Key)
		resp.Functions = append(resp.Functions, f)
	}
	for _, i := range rights.Catalog() {
		e := rights.Explain(i.Block)
		resp.Blocks = append(resp.Blocks, Block{Block: string(i.Block), Label: i.Label, HasRead: i.HasRead,
			TeamCapable: i.TeamCapable, SensitiveFrom: i.SensitiveFrom.String(),
			Description: e.Description, ReadItems: e.Read, WriteItems: e.Write, TeamText: e.Team})
	}
	writeJSON(w, http.StatusOK, resp)
}

// input sind die änderbaren Felder. Fehlende Felder bleiben unverändert;
// permissions ersetzt, wenn gesetzt, alle Stufen der Funktion.
type input struct {
	Label              *string            `json:"label"`
	Description        *string            `json:"description"`
	Scope              *string            `json:"scope"`
	ExternAllowed      *bool              `json:"extern_allowed"`
	LeadershipGroup    *bool              `json:"leadership_group"`
	ChatVisibleDefault *bool              `json:"chat_visible_default"`
	IsPlayer           *bool              `json:"is_player"`
	ChildProtection    *bool              `json:"child_protection_required"`
	SortOrder          *int               `json:"sort_order"`
	Permissions        *map[string]string `json:"permissions"`
}

// apply bildet den beabsichtigten Zustand.
func (in input) apply(f Function, st state) (Function, state) {
	next := st
	next.Levels = map[rights.Block]rights.Level{}
	for b, l := range st.Levels {
		next.Levels[b] = l
	}
	if in.Label != nil {
		f.Label = strings.TrimSpace(*in.Label)
	}
	if in.Description != nil {
		f.Description = strings.TrimSpace(*in.Description)
	}
	if in.Scope != nil {
		next.Scope = *in.Scope
	}
	if in.ExternAllowed != nil {
		next.ExternAllowed = *in.ExternAllowed
	}
	if in.LeadershipGroup != nil {
		next.Leadership = *in.LeadershipGroup
	}
	if in.ChatVisibleDefault != nil {
		next.ChatVisibleDefault = *in.ChatVisibleDefault
	}
	if in.IsPlayer != nil {
		next.IsPlayer = *in.IsPlayer
	}
	if in.ChildProtection != nil {
		next.ChildProtection = *in.ChildProtection
	}
	if in.SortOrder != nil {
		f.SortOrder = *in.SortOrder
	}
	if in.Permissions != nil {
		next.Levels = map[rights.Block]rights.Level{}
		for b, l := range *in.Permissions {
			// Ungültige Stufen bleiben als None stehen und fallen in validate auf.
			next.Levels[rights.Block(b)] = rights.ParseLevel(l)
			if l != "" && l != "read" && l != "write" {
				next.Levels[rights.Block(b)] = -1
			}
		}
	}
	return f, next
}

// validate prüft Label, Geltungsbereich und Stufen.
func validate(f Function, st state) (code string, ok bool) {
	if f.Label == "" {
		return httpx.CodeValidation, false
	}
	if st.Scope != "verein" && st.Scope != "mannschaft" {
		return httpx.CodeValidation, false
	}
	for b, l := range st.Levels {
		if !rights.Known(b) {
			return codeUnknownBlock, false
		}
		if l < rights.None || !rights.Valid(b, l) {
			return codeInvalidLevel, false
		}
	}
	return "", true
}

func editError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, errSystem):
		httpx.WriteError(w, r, http.StatusConflict, codeSystem, nil)
	case errors.Is(err, errOwnFunction):
		httpx.WriteError(w, r, http.StatusForbidden, codeOwnFunction, nil)
	case errors.Is(err, errSensitive):
		httpx.WriteError(w, r, http.StatusForbidden, codeSensitive, nil)
	case errors.Is(err, errProperties):
		httpx.WriteError(w, r, http.StatusForbidden, codeProperties, nil)
	default:
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
	}
}

// savePermissions ersetzt die Stufen einer Funktion (kein Zugriff = keine Zeile).
func savePermissions(ctx context.Context, tx *sql.Tx, id int, levels map[rights.Block]rights.Level) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM club_function_permissions WHERE function_id = ?`, id); err != nil {
		return err
	}
	for b, l := range levels {
		if l == rights.None {
			continue
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO club_function_permissions (function_id, block, level) VALUES (?, ?, ?)`,
			id, string(b), l.String()); err != nil {
			return err
		}
	}
	return nil
}

// Create legt eine Funktion an; der Schlüssel entsteht aus dem Label.
// POST /api/club-functions (Pflege-Gate).
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	var in input
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidBody, nil)
		return
	}
	before := state{Scope: "verein", Levels: map[rights.Block]rights.Level{}}
	f, after := in.apply(Function{}, before)
	if err := checkEdit(claims.Role == auth.RoleAdmin, before, after, nil); err != nil {
		editError(w, r, err)
		return
	}
	if code, ok := validate(f, after); !ok {
		httpx.WriteError(w, r, http.StatusBadRequest, code, nil)
		return
	}
	base := slugify(f.Label)
	if base == "" {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeValidation, nil)
		return
	}
	if slices.Contains(reservedKeys, base) {
		httpx.WriteError(w, r, http.StatusBadRequest, codeKeyReserved, nil)
		return
	}

	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	defer tx.Rollback() //nolint:errcheck // nach Commit wirkungslos

	key := base
	for n := 2; ; n++ {
		var exists int
		if err := tx.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM club_functions WHERE key = ?`, key).Scan(&exists); err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
			return
		}
		if exists == 0 {
			break
		}
		key = base + "-" + strconv.Itoa(n)
	}
	if in.SortOrder == nil {
		tx.QueryRowContext(r.Context(), `SELECT COALESCE(MAX(sort_order), 0) + 10 FROM club_functions`).Scan(&f.SortOrder)
	}
	res, err := tx.ExecContext(r.Context(), `
		INSERT INTO club_functions (key, label, description, scope, extern_allowed, leadership_group,
		                            chat_visible_default, is_player, child_protection_required, sort_order)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		key, f.Label, f.Description, after.Scope, after.ExternAllowed, after.Leadership,
		after.ChatVisibleDefault, after.IsPlayer, after.ChildProtection, f.SortOrder)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	id64, _ := res.LastInsertId()
	if err := savePermissions(r.Context(), tx, int(id64), after.Levels); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if err := tx.Commit(); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	h.hub.Broadcast(eventClubFunctions)
	created, _, err := h.load(r.Context(), int(id64))
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// prepare lädt die Funktion und prüft die beabsichtigte Änderung (Update und
// Vorschau). ok=false heißt: Antwort ist geschrieben.
func (h *Handler) prepare(w http.ResponseWriter, r *http.Request) (Function, state, Function, state, bool) {
	claims := auth.ClaimsFromCtx(r.Context())
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, nil)
		return Function{}, state{}, Function{}, state{}, false
	}
	var in input
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidBody, nil)
		return Function{}, state{}, Function{}, state{}, false
	}
	f, before, err := h.load(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return Function{}, state{}, Function{}, state{}, false
	}
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return Function{}, state{}, Function{}, state{}, false
	}
	holds, err := h.actorHolds(r.Context(), claims.UserID)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return Function{}, state{}, Function{}, state{}, false
	}
	next, after := in.apply(f, before)
	if err := checkEdit(claims.Role == auth.RoleAdmin, before, after, holds); err != nil {
		editError(w, r, err)
		return Function{}, state{}, Function{}, state{}, false
	}
	if code, ok := validate(next, after); !ok {
		httpx.WriteError(w, r, http.StatusBadRequest, code, nil)
		return Function{}, state{}, Function{}, state{}, false
	}
	return f, before, next, after, true
}

// Update ändert Label, Beschreibung, Eigenschaften und Stufen. Der Schlüssel
// bleibt unveränderlich. PUT /api/club-functions/{id} (Pflege-Gate).
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	f, _, next, after, ok := h.prepare(w, r)
	if !ok {
		return
	}
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	defer tx.Rollback() //nolint:errcheck // nach Commit wirkungslos
	if _, err := tx.ExecContext(r.Context(), `
		UPDATE club_functions SET label = ?, description = ?, scope = ?, extern_allowed = ?,
		       leadership_group = ?, chat_visible_default = ?, is_player = ?,
		       child_protection_required = ?, sort_order = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?`,
		next.Label, next.Description, after.Scope, after.ExternAllowed, after.Leadership,
		after.ChatVisibleDefault, after.IsPlayer, after.ChildProtection, next.SortOrder, f.ID); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if err := savePermissions(r.Context(), tx, f.ID, after.Levels); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if err := tx.Commit(); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	h.broadcastChange(r.Context(), f.Key)
	updated, _, err := h.load(r.Context(), f.ID)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

// Archive archiviert eine Funktion: sie verleiht keine Rechte mehr und fehlt
// in der Auswahl für neue Zuweisungen; bestehende Zuweisungen bleiben.
// Systemfunktionen sind nicht archivierbar. POST /api/club-functions/{id}/archive.
func (h *Handler) Archive(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, nil)
		return
	}
	f, st, err := h.load(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return
	}
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if st.IsSystem {
		httpx.WriteError(w, r, http.StatusConflict, codeSystem, nil)
		return
	}
	if claims.Role != auth.RoleAdmin {
		holds, err := h.actorHolds(r.Context(), claims.UserID)
		if err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
			return
		}
		if slices.Contains(holds, f.Key) {
			httpx.WriteError(w, r, http.StatusForbidden, codeOwnFunction, nil)
			return
		}
	}
	if _, err := h.db.ExecContext(r.Context(),
		`UPDATE club_functions SET archived_at = COALESCE(archived_at, CURRENT_TIMESTAMP), updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		id); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	h.broadcastChange(r.Context(), f.Key)
	w.WriteHeader(http.StatusNoContent)
}

// broadcastChange meldet die Änderung an alle (Auswahllisten) und an die
// Träger der Funktion (neuer Token).
func (h *Handler) broadcastChange(ctx context.Context, key string) {
	h.hub.Broadcast(eventClubFunctions)
	if ids, err := h.holders(ctx, key); err == nil && len(ids) > 0 {
		h.hub.BroadcastToUsers(ids, eventPermissionsChanged)
	}
}

// Change ist ein gewonnenes oder verlorenes Recht in der Vorschau.
type Change struct {
	Block string `json:"block"`
	Level string `json:"level"`
	// Scope: "verein" oder "mannschaft".
	Scope string `json:"scope"`
}

// Affected ist ein Träger, dessen effektive Rechte sich ändern würden.
type Affected struct {
	UserID int      `json:"user_id"`
	Name   string   `json:"name"`
	Gained []Change `json:"gained"`
	Lost   []Change `json:"lost"`
}

// Preview zeigt für eine beabsichtigte Änderung, welche Träger welche
// effektiven Rechte gewinnen oder verlieren — ohne zu speichern. Gleicher Body
// und gleiche Regeln wie PUT. POST /api/club-functions/{id}/preview.
func (h *Handler) Preview(w http.ResponseWriter, r *http.Request) {
	f, _, _, after, ok := h.prepare(w, r)
	if !ok {
		return
	}
	ids, err := h.holders(r.Context(), f.Key)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	out := []Affected{}
	for _, uid := range ids {
		a, err := h.previewUser(r.Context(), uid, f.Key, after)
		if err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
			return
		}
		if len(a.Gained)+len(a.Lost) > 0 {
			out = append(out, a)
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handler) previewUser(ctx context.Context, uid int, key string, after state) (Affected, error) {
	a := Affected{UserID: uid, Gained: []Change{}, Lost: []Change{}}
	var role string
	if err := h.db.QueryRowContext(ctx,
		`SELECT role, TRIM(first_name || ' ' || last_name) FROM users WHERE id = ?`, uid).Scan(&role, &a.Name); err != nil {
		return a, err
	}
	fns, err := rights.UserFunctions(ctx, h.db, uid)
	if err != nil {
		return a, err
	}
	kader, err := rights.UserTeamKader(ctx, h.db, uid)
	if err != nil {
		return a, err
	}
	admin := role == auth.RoleAdmin
	before := rights.Combine(admin, fns, kader)
	changed := make([]rights.FunctionRow, 0, len(fns))
	for _, fn := range fns {
		if fn.Key == key {
			fn.Scope, fn.Player, fn.Leadership, fn.Levels = after.Scope, after.IsPlayer, after.Leadership, after.Levels
		}
		changed = append(changed, fn)
	}
	next := rights.Combine(admin, changed, kader)
	for _, info := range rights.Catalog() {
		b := info.Block
		for _, sc := range []struct {
			name      string
			old, next rights.Level
		}{
			{"verein", before.Club[b], next.Club[b]},
			{"mannschaft", before.Team[b], next.Team[b]},
		} {
			switch {
			case sc.next > sc.old:
				a.Gained = append(a.Gained, Change{Block: string(b), Level: sc.next.String(), Scope: sc.name})
			case sc.next < sc.old:
				a.Lost = append(a.Lost, Change{Block: string(b), Level: sc.old.String(), Scope: sc.name})
			}
		}
	}
	return a, nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
