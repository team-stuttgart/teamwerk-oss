package settings

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
)

// Handler bündelt die HTTP-Routen rund um system_settings (maintenance_mode,
// bewirtung_verhaeltnis).
type Handler struct {
	db    *sql.DB
	store *Store
	hub   *hub.EventHub
}

func NewHandler(db *sql.DB, store *Store, h *hub.EventHub) *Handler {
	return &Handler{db: db, store: store, hub: h}
}

// GetPublicStatus liefert `{"enabled": bool}` — ohne Auth erreichbar, damit
// der Banner auch auf der Login-Seite anzeigbar ist. Bewusst KEINE Metadaten
// (updated_by/updated_at) — kleiner Info-Leak vermeiden.
func (h *Handler) GetPublicStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"enabled": h.store.MaintenanceMode()})
}

// GetAdminStatus liefert den vollen Zustand inkl. `updated_at`/`updated_by_name`.
// Für die Admin-UI. Auth wird durch die vorgelagerte RequireRole("admin")-
// Middleware erzwungen.
func (h *Handler) GetAdminStatus(w http.ResponseWriter, r *http.Request) {
	snap, err := h.store.Snapshot(r.Context())
	if err != nil {
		slog.Error("settings: snapshot failed", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	resp := map[string]any{"enabled": snap.Enabled}
	if snap.UpdatedAt.Valid {
		resp["updated_at"] = snap.UpdatedAt.String
	}
	if snap.UpdatedByName.Valid {
		resp["updated_by_name"] = snap.UpdatedByName.String
	}
	writeJSON(w, http.StatusOK, resp)
}

// SetMaintenanceMode schaltet den Modus um. Erwartet Body `{"enabled": bool}`.
// Broadcast des SSE-Events "settings-changed" beendet den Roundtrip; Clients
// laden den Status daraufhin neu.
func (h *Handler) SetMaintenanceMode(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	if claims == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var body struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if err := h.store.SetMaintenanceMode(r.Context(), body.Enabled, claims.UserID); err != nil {
		slog.Error("settings: set failed", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if h.hub != nil {
		h.hub.Broadcast("settings-changed")
	}
	writeJSON(w, http.StatusOK, map[string]any{"enabled": body.Enabled})
}

// GetBewirtung liefert die beiden vereinsweiten Bewirtungswerte: das
// Spiele-zu-Kuchen-Verhältnis und die Obergrenze pro Mannschaft.
// Authenticated-Tier — jeder eingeloggte Nutzer darf lesen (siehe spec
// bewirtungsrotation).
func (h *Handler) GetBewirtung(w http.ResponseWriter, r *http.Request) {
	v, err := GetBewirtungVerhaeltnis(r.Context(), h.db)
	if err != nil {
		slog.Error("settings: get bewirtung_verhaeltnis failed", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	maxPerTeam, err := GetBewirtungMaxPerTeam(r.Context(), h.db)
	if err != nil {
		slog.Error("settings: get bewirtung_max_per_team failed", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"verhaeltnis": v, "max_per_team": maxPerTeam})
}

// SetBewirtung ändert Verhältnis und/oder Cap. Erwartet Body
// `{"verhaeltnis": number, "max_per_team": number}`; Gating (vorstand/admin)
// sitzt in der Router-Middleware.
//
// Beide Felder sind Pointer: ein im Body fehlendes Feld bleibt unverändert.
// Beide werden VOR dem ersten Schreibvorgang validiert — sonst könnte ein
// gültiges Verhältnis zusammen mit einem ungültigen Cap eine Teil-Persistenz
// hinterlassen, obwohl der Aufrufer ein 400 sieht.
//
// Broadcast "settings-changed" (gleiches SSE-Event wie der Wartungsmodus-
// Toggle) nach erfolgreichem Schreiben.
func (h *Handler) SetBewirtung(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	if claims == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var body struct {
		Verhaeltnis *float64 `json:"verhaeltnis"`
		MaxPerTeam  *int     `json:"max_per_team"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if body.Verhaeltnis != nil && *body.Verhaeltnis <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_verhaeltnis"})
		return
	}
	if body.MaxPerTeam != nil && *body.MaxPerTeam <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_max_per_team"})
		return
	}

	if body.Verhaeltnis != nil {
		if err := SetBewirtungVerhaeltnis(r.Context(), h.db, *body.Verhaeltnis, claims.UserID); err != nil {
			slog.Error("settings: set bewirtung_verhaeltnis failed", "error", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
	}
	if body.MaxPerTeam != nil {
		if err := SetBewirtungMaxPerTeam(r.Context(), h.db, *body.MaxPerTeam, claims.UserID); err != nil {
			slog.Error("settings: set bewirtung_max_per_team failed", "error", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
	}
	if h.hub != nil {
		h.hub.Broadcast("settings-changed")
	}
	// Antwort spiegelt den Zustand nach dem Schreiben — inklusive der Felder,
	// die der Aufrufer nicht mitgeschickt hat.
	h.GetBewirtung(w, r)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// GetClubAliases liefert die Namen der eigenen Mannschaften im
// Verbandsspielbetrieb (`{"aliases": [...]}`). Gating (vorstand/admin) sitzt
// in der Router-Middleware.
func (h *Handler) GetClubAliases(w http.ResponseWriter, r *http.Request) {
	aliases, err := GetClubAliases(r.Context(), h.db)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"aliases": aliases})
}

// SetClubAliases ersetzt die Liste. Body `{"aliases": [...]}`; Einträge werden
// getrimmt und dedupliziert, die Antwort spiegelt die gespeicherte Liste.
// Broadcast "settings-changed".
func (h *Handler) SetClubAliases(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	if claims == nil {
		httpx.WriteError(w, r, http.StatusUnauthorized, "unauthorized", nil)
		return
	}
	var body struct {
		Aliases []string `json:"aliases"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidBody, nil)
		return
	}
	saved, err := SetClubAliases(r.Context(), h.db, body.Aliases, claims.UserID)
	if errors.Is(err, ErrInvalidClubAliases) {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_club_aliases", nil)
		return
	}
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if h.hub != nil {
		h.hub.Broadcast("settings-changed")
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"aliases": saved})
}

// GetWelcomeMail liefert Betreff und Text der Begrüßungsmail (gepflegt oder
// Standard), den Standard als Ausgangspunkt und die Platzhalter.
// Gating (vorstand/admin) sitzt in der Router-Middleware.
func (h *Handler) GetWelcomeMail(w http.ResponseWriter, r *http.Request) {
	wm, err := GetWelcomeMail(r.Context(), h.db)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	placeholders := make([]map[string]string, 0, len(WelcomePlaceholders))
	for _, p := range WelcomePlaceholders {
		placeholders = append(placeholders, map[string]string{"key": p.Key, "label": p.Label})
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"subject": wm.Subject, "body": wm.Body, "configured": wm.Configured,
		"default_subject": DefaultWelcomeSubject, "default_body": DefaultWelcomeBody,
		"placeholders": placeholders,
	})
}

// SetWelcomeMail speichert Betreff und Text der Begrüßungsmail. Body
// `{"subject": "...", "body": "..."}`; beide leer setzt auf den Standard
// zurück. Broadcast "settings-changed".
func (h *Handler) SetWelcomeMail(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	if claims == nil {
		httpx.WriteError(w, r, http.StatusUnauthorized, "unauthorized", nil)
		return
	}
	var body struct {
		Subject string `json:"subject"`
		Body    string `json:"body"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidBody, nil)
		return
	}
	err := SetWelcomeMail(r.Context(), h.db, body.Subject, body.Body, claims.UserID)
	if errors.Is(err, ErrWelcomeInvalid) {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_welcome_mail", nil)
		return
	}
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if h.hub != nil {
		h.hub.Broadcast("settings-changed")
	}
	h.GetWelcomeMail(w, r)
}
