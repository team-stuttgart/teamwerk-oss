// Package instance liefert, was eine TeamWERK-Instanz von außen ausmacht und
// vor der Anmeldung gebraucht wird: die Laufzeit-Konfiguration fürs Frontend
// (GET /api/instance) und die je Instanz gepflegte Datenschutzerklärung.
// Nichts davon steht im Code fest — ohne Konfiguration verhält sich die
// Anwendung neutral und sagt, was fehlt.
package instance

import (
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/config"
	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
	"github.com/team-stuttgart/teamwerk-oss/internal/settings"
)

//go:embed privacy_template.md
var privacyTemplate string

type Handler struct {
	db  *sql.DB
	hub *hub.EventHub
	cfg *config.Config
}

func NewHandler(db *sql.DB, h *hub.EventHub, cfg *config.Config) *Handler {
	return &Handler{db: db, hub: h, cfg: cfg}
}

type analyticsInfo struct {
	URL    string `json:"url"`
	SiteID int    `json:"site_id"`
}

type instanceInfo struct {
	// Name, ShortName und HomepageURL sind die Vereinsidentität aus der
	// Konfiguration (CLUB_NAME, CLUB_SHORT, CLUB_HOMEPAGE_URL).
	Name        string `json:"name"`
	ShortName   string `json:"short_name"`
	HomepageURL string `json:"homepage_url"`
	// LogoURL zeigt auf das Logo der Instanz (neutraler Default oder
	// Instanz-Asset, siehe Assets-Verzeichnis).
	LogoURL string `json:"logo_url"`
	// SourceURL verweist auf den Quellcode dieser Instanz (AGPL-3.0 §13).
	SourceURL string `json:"source_url"`
	// Analytics ist null, wenn keine Analytics-Instanz konfiguriert ist; das
	// Frontend lädt dann kein Tracking-Skript.
	Analytics *analyticsInfo `json:"analytics"`
	// ChatE2EE ist der Modus der Chat-Verschlüsselung ("", "prepare", "on").
	ChatE2EE string `json:"chat_e2ee"`
}

// GetInstance liefert die öffentliche Laufzeit-Konfiguration der Instanz.
// Öffentlich, weil die Login-Seite sie vor der Anmeldung braucht; enthält
// deshalb nur Werte, die ohnehin im ausgelieferten Frontend sichtbar wären.
//
// GET /api/instance
func (h *Handler) GetInstance(w http.ResponseWriter, r *http.Request) {
	info := instanceInfo{
		Name:        h.cfg.ClubName,
		ShortName:   h.cfg.ClubShort,
		HomepageURL: h.cfg.ClubHomepageURL,
		LogoURL:     "/logo.svg",
		SourceURL:   h.cfg.SourceURL,
		ChatE2EE:    h.cfg.ChatE2EE,
	}
	if h.cfg.AnalyticsOrigin() != "" {
		info.Analytics = &analyticsInfo{URL: h.cfg.AnalyticsURL, SiteID: h.cfg.AnalyticsSiteID}
	}
	httpx.WriteJSON(w, http.StatusOK, info)
}

// Abschnitte zu abschaltbaren Funktionen stehen in der Vorlage (und dürfen im
// gepflegten Text stehen) zwischen <!-- abschnitt:NAME --> und
// <!-- /abschnitt:NAME -->. Ist die Funktion aus, entfällt der Abschnitt samt
// Markern; ist sie an, entfallen nur die Marker.
var sectionRe = regexp.MustCompile(`(?s)<!-- abschnitt:([a-z]+) -->\n?(.*?)<!-- /abschnitt:([a-z]+) -->\n?`)

func (h *Handler) applySections(md string) string {
	active := map[string]bool{"analytics": h.cfg.AnalyticsOrigin() != ""}
	return sectionRe.ReplaceAllStringFunc(md, func(m string) string {
		sub := sectionRe.FindStringSubmatch(m)
		if sub[1] != sub[3] || !active[sub[1]] {
			return ""
		}
		return sub[2]
	})
}

// GetPrivacy liefert die Datenschutzerklärung als Markdown. Ohne Pflege die
// Vorlage mit configured=false (die Vorlage trägt selbst den sichtbaren
// Hinweis, dass der Verein sie noch nicht ausgefüllt hat). Öffentlich.
//
// GET /api/privacy
func (h *Handler) GetPrivacy(w http.ResponseWriter, r *http.Request) {
	md, configured, err := settings.GetPrivacyMarkdown(r.Context(), h.db)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if !configured {
		md = privacyTemplate
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"markdown":   h.applySections(md),
		"configured": configured,
	})
}

// GetPrivacySettings liefert dem Vorstand den gepflegten Text (leer, wenn
// keiner gepflegt ist) und die unveränderte Vorlage als Ausgangspunkt.
//
// GET /api/settings/privacy
func (h *Handler) GetPrivacySettings(w http.ResponseWriter, r *http.Request) {
	md, _, err := settings.GetPrivacyMarkdown(r.Context(), h.db)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"markdown": md, "template": privacyTemplate})
}

// SetPrivacy speichert die Datenschutzerklärung. Body `{"markdown": "..."}`;
// ein leerer Text setzt auf die Vorlage zurück. Broadcast "settings-changed".
//
// PUT /api/settings/privacy
func (h *Handler) SetPrivacy(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	if claims == nil {
		httpx.WriteError(w, r, http.StatusUnauthorized, "unauthorized", nil)
		return
	}
	var body struct {
		Markdown string `json:"markdown"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidBody, nil)
		return
	}
	md := strings.TrimSpace(body.Markdown)
	if md != "" {
		md += "\n"
	}
	err := settings.SetPrivacyMarkdown(r.Context(), h.db, md, claims.UserID)
	if errors.Is(err, settings.ErrPrivacyTooLong) {
		httpx.WriteError(w, r, http.StatusBadRequest, "privacy_too_long", nil)
		return
	}
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if h.hub != nil {
		h.hub.Broadcast("settings-changed")
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"markdown": md, "configured": md != ""})
}
