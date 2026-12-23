// Package liveticker ist die gemeinsame Regel für den Link auf den Live-Ticker
// der Vereins-Homepage: Spieltermin und Dashboard zeigen ihn nach derselben
// Regel (Foundation, weil Domain-Packages sich nicht gegenseitig importieren).
package liveticker

import (
	"context"
	"database/sql"
	"net/url"
	"strings"
	"time"

	"github.com/team-stuttgart/teamwerk-oss/internal/timez"
)

// ShowFor ist die Zeit nach dem Anwurf, bis zu der das Spiel als laufend gilt.
// Danach zeigt die Homepage ohnehin nur noch das Endergebnis, und das Token
// trägt nicht mehr.
const ShowFor = 6 * time.Hour

// Running meldet, ob ein Spiel mit diesem Datum und dieser Anwurfzeit jetzt läuft.
func Running(date, clock string, now time.Time) bool {
	if len(date) < 10 || strings.TrimSpace(clock) == "" {
		return false
	}
	kickoff := timez.ParseDT(date[:10], clock, timez.Berlin())
	return !now.Before(kickoff) && !now.After(kickoff.Add(ShowFor))
}

// URL liefert den Link auf die Ticker-Seite der Vereins-Homepage
// (<homepage>/liveticker?token=…) oder "".
//
// Leer bleibt er ohne konfigurierte Homepage, vor dem Anwurf, nach ShowFor,
// ohne Ticker-Token und sobald das Spiel zu Ende ist. Das Token steht in
// bwhv_games: gamestats legt es beim Spielplan-Abruf ab und leert es nie. Es ist
// kein Geheimnis, die Homepage zeigt es öffentlich im selben Link.
//
// Zu Ende ist ein Spiel mit Ergebnis-Meldung (result_announcements): gamestats
// legt sie an, sobald der Ticker den Abpfiff zeigt oder der Spielbericht
// freigegeben ist. ShowFor bleibt die Obergrenze, falls beides ausbleibt.
func URL(ctx context.Context, db *sql.DB, homepage string, now time.Time, gameID int, date, clock string) string {
	homepage = strings.TrimSpace(homepage)
	if homepage == "" || !Running(date, clock, now) {
		return ""
	}
	var token string
	if err := db.QueryRowContext(ctx, `
		SELECT bg.ticker_token FROM bwhv_games bg
		 WHERE bg.game_id = ? AND bg.ticker_token <> ''
		   AND NOT EXISTS (SELECT 1 FROM result_announcements ra WHERE ra.bwhv_game_id = bg.id)
		 ORDER BY bg.id LIMIT 1`,
		gameID).Scan(&token); err != nil {
		return ""
	}
	return strings.TrimRight(homepage, "/") + "/liveticker?token=" + url.QueryEscape(token)
}
