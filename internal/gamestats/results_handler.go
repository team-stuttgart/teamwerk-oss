package gamestats

import (
	"encoding/json"
	"net/http"
	"sort"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
	"github.com/team-stuttgart/teamwerk-oss/internal/notify"
	"github.com/team-stuttgart/teamwerk-oss/internal/push"
)

// EventResultsAcked geht an die übrigen Geräte desselben Nutzers, wenn er
// Ergebnisse bestätigt hat — dort schließt sich das Modal.
const EventResultsAcked = "game-results-acked"

// pendingWindowSQL ist das Alter, bis zu dem eine unbestätigte Meldung im
// Modal erscheint. Danach ist sie keine Neuigkeit mehr.
const pendingWindowSQL = "-48 hours"

// pendingLimit deckelt die Antwort; ein Spielwochenende bringt weit weniger.
const pendingLimit = 50

// pendingItem ist eine offene Meldung aus Sicht des Nutzers.
type pendingItem struct {
	Announcement
	Scope   string `json:"scope"` // "own" | "club"
	Outcome string `json:"outcome,omitempty"`
}

type pendingResponse struct {
	Items []pendingItem `json:"items"`
	// LatestID ist die höchste betrachtete Meldung — auch eine, die der
	// Anzeige-Schalter ausblendet. Bestätigt der Client bis hierhin, tauchen
	// ausgeblendete Meldungen nach einem Umschalten nicht nachträglich auf.
	LatestID int64 `json:"latestId"`
}

// PendingResults liefert die unbestätigten Ergebnis- und Platzierungs-
// Meldungen der letzten 48 Stunden, gefiltert nach den Anzeige-Schaltern.
//
// GET /api/game-results/pending (alle Eingeloggten). Die Zielgruppe wird beim
// Lesen bestimmt (aktuelle Kader-Zugehörigkeit), anders als der Event-Log, der
// sie beim Versand einfriert: das Modal ist eine aktuelle Ansicht.
func (h *Handler) PendingResults(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid := auth.ClaimsFromCtx(ctx).UserID
	db := h.store.db

	var lastID int64
	_ = db.QueryRowContext(ctx, `SELECT last_id FROM game_result_acks WHERE user_id = ?`, uid).Scan(&lastID)

	rows, err := db.QueryContext(ctx, `
		SELECT id FROM result_announcements
		 WHERE id > ? AND created_at >= datetime('now', ?)
		 ORDER BY id LIMIT ?`, lastID, pendingWindowSQL, pendingLimit)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
			return
		}
		ids = append(ids, id)
	}
	rows.Close()

	resp := pendingResponse{Items: []pendingItem{}}
	if len(ids) > 0 {
		resp.LatestID = ids[len(ids)-1]
	}
	anns, err := LoadAnnouncements(ctx, db, ids)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	showOwn := push.DisplayEnabled(db, uid, CategoryOwn)
	showClub := push.DisplayEnabled(db, uid, CategoryClub)
	// Eigen ist, wer zur Empfängermenge der Mannschaft gehört — je Mannschaft
	// einmal gefragt: an einem Spieltag teilen sich viele Meldungen wenige Teams,
	// und die Route läuft bei jedem Öffnen der App.
	own := map[int]bool{}
	ownTeam := func(teamID int) bool {
		v, ok := own[teamID]
		if !ok {
			v = containsID(notify.TeamAudience(db, teamID), uid)
			own[teamID] = v
		}
		return v
	}
	for _, a := range anns {
		scope := "club"
		for _, t := range a.TeamIDs {
			if ownTeam(t) {
				scope = "own"
				break
			}
		}
		if (scope == "own" && !showOwn) || (scope == "club" && !showClub) {
			continue
		}
		// Den Termin sieht nicht jeder aus der Empfängermenge (etwa Stab ohne
		// Spielbetriebs-Recht, auth.UserCanSeeGame); wer ihn nicht sieht, springt
		// zur Staffel statt auf eine 404.
		if scope == "club" {
			a.URL = a.ClubURL
		} else if a.Kind == "result" {
			if ok, err := auth.UserCanSeeGame(ctx, db, uid, a.GameID); err != nil || !ok {
				a.URL = a.ClubURL
			}
		}
		resp.Items = append(resp.Items, pendingItem{Announcement: a, Scope: scope, Outcome: a.Outcome()})
	}
	// Platzierungen vor Ergebnissen, eigene vor fremden, sonst in Meldereihenfolge.
	rank := func(p pendingItem) int {
		n := 0
		if p.Kind != "placement" {
			n += 2
		}
		if p.Scope != "own" {
			n++
		}
		return n
	}
	sort.SliceStable(resp.Items, func(i, j int) bool { return rank(resp.Items[i]) < rank(resp.Items[j]) })
	httpx.WriteJSON(w, http.StatusOK, resp)
}

// AckResults bestätigt alle Meldungen bis einschließlich up_to_id.
//
// POST /api/game-results/ack {up_to_id}. Der Stand rückt nur vor; eine ID
// jenseits der höchsten vorhandenen Meldung wird auf diese gekappt, sonst
// könnte ein Client künftige Meldungen vorab als gesehen markieren.
func (h *Handler) AckResults(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid := auth.ClaimsFromCtx(ctx).UserID
	var body struct {
		UpToID int64 `json:"up_to_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.UpToID <= 0 {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidBody, err)
		return
	}
	if _, err := h.store.db.ExecContext(ctx, `
		INSERT INTO game_result_acks (user_id, last_id)
		SELECT ?, MIN(?, COALESCE((SELECT MAX(id) FROM result_announcements), 0)) WHERE true
		ON CONFLICT (user_id) DO UPDATE SET last_id = MAX(last_id, excluded.last_id)`,
		uid, body.UpToID); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	h.hub.BroadcastToUsers([]int{uid}, EventResultsAcked)
	w.WriteHeader(http.StatusNoContent)
}

func containsID(ids []int, id int) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}
