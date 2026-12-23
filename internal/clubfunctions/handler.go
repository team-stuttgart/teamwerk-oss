// Package clubfunctions verwaltet die Vereinsfunktionen und ihre Rechte-Blöcke
// (Change vereinsfunktionen-rechte). Funktionen sind Daten (club_functions,
// Migration 078); der Katalog der Blöcke lebt in internal/rights.
package clubfunctions

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
)

type Handler struct {
	db  *sql.DB
	hub *hub.EventHub
}

func NewHandler(db *sql.DB, h *hub.EventHub) *Handler { return &Handler{db: db, hub: h} }

// Option ist eine Funktion, wie jeder Eingeloggte sie sehen darf: Schlüssel,
// Label und die Eigenschaften, die das Frontend für Anzeige und Formulare
// braucht. Keine Rechte-Blöcke — die stehen nur in der Verwaltung.
type Option struct {
	Key           string `json:"key"`
	Label         string `json:"label"`
	Scope         string `json:"scope"`
	IsPlayer      bool   `json:"is_player"`
	ExternAllowed bool   `json:"extern_allowed"`
	IsSystem      bool   `json:"is_system"`
	Archived      bool   `json:"archived"`
}

// Options liefert alle Funktionen samt archivierten (das Frontend zeigt
// archivierte nur an bestehenden Zuweisungen). GET /api/club-functions/options
// (Authenticated-Tier).
func (h *Handler) Options(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.QueryContext(r.Context(), `
		SELECT key, label, scope, is_player, extern_allowed, is_system, archived_at IS NOT NULL
		FROM club_functions
		ORDER BY sort_order, label`)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	defer rows.Close()
	out := []Option{}
	for rows.Next() {
		var o Option
		if err := rows.Scan(&o.Key, &o.Label, &o.Scope, &o.IsPlayer, &o.ExternAllowed, &o.IsSystem, &o.Archived); err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
			return
		}
		out = append(out, o)
	}
	if err := rows.Err(); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}
