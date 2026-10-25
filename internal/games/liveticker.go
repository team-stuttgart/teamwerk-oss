package games

import (
	"context"
	"net/url"
	"strings"
	"time"

	"github.com/UlrichFrank/teamwerk-oss/internal/timez"
)

// liveTickerShowFor ist die Zeit nach dem Anwurf, bis zu der der Link zum
// Live-Ticker am Termin steht. Danach zeigt die Homepage ohnehin nur noch das
// Endergebnis, und das Token trägt nicht mehr.
const liveTickerShowFor = 6 * time.Hour

// liveTickerURL liefert den Link auf die Ticker-Seite der Vereins-Homepage
// (<homepage>/liveticker?token=…) oder "".
//
// Leer bleibt er ohne konfigurierte Homepage, vor dem Anwurf, nach
// liveTickerShowFor und ohne Ticker-Token. Das Token liest dieses Package selbst
// aus bwhv_games (Domain-Packages importieren sich nicht): gamestats legt es
// beim Spielplan-Abruf ab und leert es nie. Es ist kein Geheimnis, die
// Homepage zeigt es öffentlich im selben Link.
func (h *Handler) liveTickerURL(ctx context.Context, gameID int, date, clock string) string {
	if h.cfg == nil || strings.TrimSpace(h.cfg.ClubHomepageURL) == "" || len(date) < 10 || strings.TrimSpace(clock) == "" {
		return ""
	}
	kickoff := timez.ParseDT(date[:10], clock, timez.Berlin())
	now := h.now()
	if now.Before(kickoff) || now.After(kickoff.Add(liveTickerShowFor)) {
		return ""
	}
	var token string
	if err := h.db.QueryRowContext(ctx,
		`SELECT ticker_token FROM bwhv_games WHERE game_id = ? AND ticker_token <> '' ORDER BY id LIMIT 1`,
		gameID).Scan(&token); err != nil {
		return ""
	}
	return strings.TrimRight(strings.TrimSpace(h.cfg.ClubHomepageURL), "/") + "/liveticker?token=" + url.QueryEscape(token)
}
