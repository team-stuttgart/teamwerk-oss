package matchreports

import (
	"context"
	"database/sql"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
	"log/slog"

	appconfig "github.com/team-stuttgart/teamwerk-oss/internal/config"
	"github.com/team-stuttgart/teamwerk-oss/internal/notify"
)

// reviewerUserIDs sammelt die aktuellen Freigeber — alle Nutzer mit
// spielberichte: write (Seed: medien, vorstand) — als Slice von user_ids. Ein
// User erscheint höchstens einmal, auch wenn er mehrere solche Funktionen hat.
func reviewerUserIDs(db *sql.DB) ([]int, error) {
	return rights.UsersWith(context.Background(), db, rights.Spielberichte, rights.Write, rights.ClubScope)
}

// notifyReviewers sendet Push an alle aktuellen Freigeber. Läuft als Goroutine
// (blocking wäre für einen HTTP-Response verheerend). Bei Query-Fehlern nur
// loggen — Notification-Fehler dürfen keinen Submit killen. Bewusst push-only
// (notify.NoEmail()) — die Fassade übernimmt Log-Fan-out + Push-Präferenz.
func notifyReviewers(db *sql.DB, cfg *appconfig.Config, title, body, url string) {
	ids, err := reviewerUserIDs(db)
	if err != nil {
		slog.Error("matchreports.notifyReviewers query", "err", err)
		return
	}
	notify.Send(db, cfg, ids, "operativ", title, body, url, notify.NoEmail())
}
