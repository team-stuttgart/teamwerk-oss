// Package development ist die Spielerentwicklung (Change spielerentwicklung):
// das vereinsweite Kompetenzprofil, Bewertungsrunden je Kader, eine Bewertung
// je Bewertendem (Konto) und Spieler sowie das trainerinterne
// Entwicklungsprofil eines Spielers. Rechte ausschließlich über den Block
// rights.Spielerentwicklung.
package development

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
)

// Event ist das SSE-Event jeder Änderung. Der Payload ist nur der Name; wer
// neu lädt, durchläuft wieder die Rechteprüfung.
const Event = "player-development"

// Domänen-Fehlercodes, die das Frontend übersetzt.
const (
	CodeRoundClosed         = "round_closed"
	CodeCompetencyInUse     = "competency_in_use"
	CodeCompetencyDuplicate = "competency_duplicate"
	CodeNoCompetencies      = "no_competencies"
	CodePracticeGroup       = "practice_group"
)

const (
	maxLabel       = 60
	maxDescription = 500
	maxTitle       = 100
	maxText        = 2000
	minScore       = 1
	maxScore       = 10
)

// Handler bedient die Routen der Spielerentwicklung.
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

// raterNameSQL liefert den Anzeigenamen eines Kontos über sein Mitglied.
// users hat keine Namensspalte; ein Konto ohne Mitglied (etwa ein reiner
// Admin) erscheint als „Ohne Namen“.
func raterNameSQL(userCol string) string {
	return `COALESCE((SELECT rm.first_name || ' ' || rm.last_name FROM members rm
		WHERE rm.user_id = ` + userCol + ` ORDER BY rm.id LIMIT 1), 'Ohne Namen')`
}

// kaderNameSQL ist der Anzeigename eines Mannschaftskaders in seiner eigenen
// Saison: „C-Jugend männlich“, bei mehreren gleichen Kadern mit Nummer. Gleiche
// Form wie appdb.TeamDisplayName, aber an der Saison des Kaders statt an der
// aktiven — Runden früherer Saisons behalten so ihren Namen.
func kaderNameSQL(k string) string {
	return `COALESCE(` + k + `.name, CASE WHEN (SELECT COUNT(*) FROM kader kx WHERE kx.season_id = ` + k + `.season_id
			AND kx.age_class = ` + k + `.age_class AND kx.gender = ` + k + `.gender AND kx.kind = 'team') > 1
		THEN ` + k + `.age_class || ' ' || CASE ` + k + `.gender WHEN 'm' THEN 'männlich' WHEN 'f' THEN 'weiblich' ELSE 'gemischt' END
			|| ' ' || CAST(` + k + `.team_number AS TEXT)
		ELSE ` + k + `.age_class || ' ' || CASE ` + k + `.gender WHEN 'm' THEN 'männlich' WHEN 'f' THEN 'weiblich' ELSE 'gemischt' END
		END)`
}

// decode liest den JSON-Body; bei Fehler ist die Antwort schon geschrieben.
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidBody, nil)
		return false
	}
	return true
}

// cleanText kürzt Leerraum und prüft die Länge in Zeichen.
func cleanText(s string, max int) (string, bool) {
	s = strings.TrimSpace(s)
	return s, utf8.RuneCountInString(s) <= max
}

// validDate prüft "2006-01-02".
func validDate(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

func internal(w http.ResponseWriter, r *http.Request, err error) {
	httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
}

func notFound(w http.ResponseWriter, r *http.Request) {
	httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
}

func forbidden(w http.ResponseWriter, r *http.Request) {
	httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden, nil)
}

func validation(w http.ResponseWriter, r *http.Request) {
	httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeValidation, nil)
}

func conflict(w http.ResponseWriter, r *http.Request, code string) {
	httpx.WriteError(w, r, http.StatusConflict, code, nil)
}
