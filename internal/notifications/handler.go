package notifications

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	appconfig "github.com/team-stuttgart/teamwerk-oss/internal/config"
	"github.com/team-stuttgart/teamwerk-oss/internal/httpcache"
	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
	"github.com/team-stuttgart/teamwerk-oss/internal/push"
)

type Handler struct {
	db  *sql.DB
	cfg *appconfig.Config
}

func NewHandler(db *sql.DB, cfg *appconfig.Config) *Handler {
	return &Handler{db: db, cfg: cfg}
}

// GET /api/profile/notification-preferences
func (h *Handler) GetNotificationPreferences(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	prefs := push.GetAllPreferences(h.db, claims.UserID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(prefs)
}

// PUT /api/profile/notification-preferences
func (h *Handler) UpdateNotificationPreferences(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())

	var body map[string]struct {
		Push    bool  `json:"push"`
		Email   bool  `json:"email"`
		Display *bool `json:"display"` // nur Ergebnis-Kategorien; sonst ignoriert
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	// Unbekannte Kategorien vorab ablehnen (400 statt 500 am DB-CHECK) — und
	// bevor irgendetwas geschrieben wird, damit kein Teil-Write entsteht.
	for category := range body {
		if !push.IsValidCategory(category) {
			http.Error(w, "unknown category: "+category, http.StatusBadRequest)
			return
		}
	}

	// Transaktional: alles-oder-nichts. Vermeidet, dass bei einem Fehler ein
	// nichtdeterministischer Teil der Kategorien persistiert.
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	for category, pref := range body {
		pushVal := 0
		if pref.Push {
			pushVal = 1
		}
		emailVal := 0
		if pref.Email {
			emailVal = 1
		}
		// display bleibt beim Fehlen unverändert (bzw. Default an): ältere
		// Clients schicken das Feld nicht und sollen den Schalter nicht kippen.
		var displayVal any
		if pref.Display != nil && push.HasDisplay(category) {
			displayVal = 0
			if *pref.Display {
				displayVal = 1
			}
		}
		_, err := tx.ExecContext(r.Context(), `
			INSERT INTO notification_preferences (user_id, category, push_enabled, email_enabled, display_enabled)
			VALUES (?, ?, ?, ?, COALESCE(?, 1))
			ON CONFLICT(user_id, category) DO UPDATE SET
			  push_enabled    = excluded.push_enabled,
			  email_enabled   = excluded.email_enabled,
			  display_enabled = COALESCE(?, notification_preferences.display_enabled)`,
			claims.UserID, category, pushVal, emailVal, displayVal, displayVal)
		if err != nil {
			slog.Error("update notification preferences failed", "user", claims.UserID, "category", category, "error", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// GET /api/push/vapid-public-key
func (h *Handler) GetVAPIDPublicKey(w http.ResponseWriter, r *http.Request) {
	// Der VAPID-Public-Key ist deploy-stabil (aus der Umgebung) und nicht
	// geheim → immutable-Cache; Rotation ändert den ETag und invalidiert.
	etag := httpcache.ETagFor([]byte(h.cfg.VAPIDPublicKey))
	httpcache.Serve(w, r, etag, "public, max-age=31536000, immutable", func() any {
		return map[string]string{"publicKey": h.cfg.VAPIDPublicKey}
	})
}

// maxSubscriptionsPerUser deckelt die Push-Abos eines Nutzers (Geräte/Browser).
const maxSubscriptionsPerUser = 10

// POST /api/push/subscribe
func (h *Handler) Subscribe(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())

	var body struct {
		Endpoint string `json:"endpoint"`
		P256dh   string `json:"p256dh"`
		Auth     string `json:"auth"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if body.Endpoint == "" || body.P256dh == "" || body.Auth == "" {
		http.Error(w, "endpoint, p256dh and auth are required", http.StatusBadRequest)
		return
	}
	if !push.ValidEndpoint(body.Endpoint) {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_push_endpoint", nil)
		return
	}

	_, err := h.db.ExecContext(r.Context(), `
		INSERT INTO push_subscriptions (user_id, endpoint, p256dh, auth)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(endpoint) DO UPDATE SET
		  user_id = excluded.user_id,
		  p256dh  = excluded.p256dh,
		  auth    = excluded.auth`,
		claims.UserID, body.Endpoint, body.P256dh, body.Auth)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	// Höchstens maxSubscriptionsPerUser Abos je Nutzer (die jüngsten bleiben):
	// sonst vervielfacht ein Nutzer jeden Versand an sich beliebig.
	if _, err := h.db.ExecContext(r.Context(), `
		DELETE FROM push_subscriptions WHERE user_id = ? AND id NOT IN (
			SELECT id FROM push_subscriptions WHERE user_id = ? ORDER BY id DESC LIMIT ?)`,
		claims.UserID, claims.UserID, maxSubscriptionsPerUser); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// DELETE /api/push/subscribe
func (h *Handler) Unsubscribe(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())

	var body struct {
		Endpoint string `json:"endpoint"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	h.db.ExecContext(r.Context(),
		`DELETE FROM push_subscriptions WHERE endpoint = ? AND user_id = ?`,
		body.Endpoint, claims.UserID)
	w.WriteHeader(http.StatusNoContent)
}
