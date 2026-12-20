package dashboard

import (
	"context"
	"log/slog"
	"strings"
	"time"

	appdb "github.com/team-stuttgart/teamwerk-oss/internal/db"
	"github.com/team-stuttgart/teamwerk-oss/internal/liveticker"
)

// LiveGame ist ein laufendes Spiel der eigenen Mannschaften mit dem Link auf den
// Live-Ticker der Vereins-Homepage.
type LiveGame struct {
	ID       int    `json:"id"`
	Title    string `json:"title"` // "Heim – Gast"
	TeamName string `json:"teamName"`
	IsHome   bool   `json:"isHome"`
	Time     string `json:"time"` // Anwurf
	URL      string `json:"url"`
}

// SetLiveTicker nennt die Homepage des Vereins (CLUB_HOMEPAGE_URL); ohne sie
// bleibt die Karte "Live-Ticker" leer.
func (h *Handler) SetLiveTicker(homepageURL string) { h.homepage = homepageURL }

// SetNow ersetzt die Uhr (Tests).
func (h *Handler) SetNow(now func() time.Time) { h.now = now }

// queryLiveGames liefert die Spiele der Teams des Nutzers (dieselbe Teamregel wie
// "Meine Termine"), die laut liveticker.Running jetzt laufen und einen Ticker-Link
// haben. Die Datumsgrenze im SQL ist nur ein grober Vorfilter (UTC gegen Berliner
// Datum, Spiele über Mitternacht), entschieden wird in Go.
func (h *Handler) queryLiveGames(ctx context.Context, userID, seasonID int) []LiveGame {
	out := []LiveGame{}
	if strings.TrimSpace(h.homepage) == "" {
		return out
	}
	rows, err := h.db.QueryContext(ctx, `
		SELECT g.id, g.date, g.time, g.opponent, g.is_home,
		       COALESCE((SELECT GROUP_CONCAT(s, ', ') FROM (
		            SELECT COALESCE(`+appdb.TeamDisplayShort("t_s")+`, t_s.name) AS s
		            FROM game_teams gt_s JOIN teams t_s ON t_s.id = gt_s.team_id
		            WHERE gt_s.game_id = g.id ORDER BY s)), '')
		  FROM games g
		 WHERE g.season_id = ?
		   AND g.is_training = 0
		   AND DATE(g.date) BETWEEN DATE('now', '-1 day') AND DATE('now', '+1 day')
		   AND EXISTS (SELECT 1 FROM game_teams gt WHERE gt.game_id = g.id
		                  AND gt.team_id IN (`+h.teamQueryForUser()+`))
		 ORDER BY g.date, g.time, g.id`, seasonID, userID, seasonID)
	if err != nil {
		slog.Error("dashboard queryLiveGames", "user", userID, "error", err)
		return out
	}
	defer rows.Close()

	now := h.now()
	for rows.Next() {
		var g LiveGame
		var date, opponent string
		var isHome bool
		if err := rows.Scan(&g.ID, &date, &g.Time, &opponent, &isHome, &g.TeamName); err != nil {
			slog.Error("dashboard queryLiveGames scan", "error", err)
			return out
		}
		url := liveticker.URL(ctx, h.db, h.homepage, now, g.ID, date, g.Time)
		if url == "" {
			continue
		}
		g.URL, g.IsHome = url, isHome
		switch {
		case g.TeamName == "":
			g.Title = opponent
		case isHome:
			g.Title = g.TeamName + " – " + opponent
		default:
			g.Title = opponent + " – " + g.TeamName
		}
		out = append(out, g)
	}
	return out
}
