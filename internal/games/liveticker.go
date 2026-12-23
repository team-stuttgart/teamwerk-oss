package games

import (
	"context"

	"github.com/team-stuttgart/teamwerk-oss/internal/liveticker"
)

// liveTickerURL liefert den Link auf die Ticker-Seite der Vereins-Homepage oder
// "" (Regel und Gründe: liveticker.URL).
func (h *Handler) liveTickerURL(ctx context.Context, gameID int, date, clock string) string {
	if h.cfg == nil {
		return ""
	}
	return liveticker.URL(ctx, h.db, h.cfg.ClubHomepageURL, h.now(), gameID, date, clock)
}
