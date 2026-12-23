package development

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
)

// PlayerContext ist der Kontext eines Spielers für die Bewertung: was seit
// der letzten abgeschlossenen Runde des Kaders passiert ist.
type PlayerContext struct {
	Since     string          `json:"since"`
	Until     string          `json:"until"`
	Trainings ContextTraining `json:"trainings"`
	Games     *ContextGames   `json:"games"`
	Diary     ContextDiary    `json:"diary"`
	Notes     []Note          `json:"notes"`
}

// ContextTraining: anwesend von Trainings des Kaders mit erfasster Anwesenheit.
type ContextTraining struct {
	Attended int `json:"attended"`
	Total    int `json:"total"`
}

// ContextGames: Spiele und Tore aus den Spielberichten (nur mit Zuordnung).
type ContextGames struct {
	Played int `json:"played"`
	Goals  int `json:"goals"`
}

// ContextDiary: Einheiten und Minuten Eigentraining.
type ContextDiary struct {
	Sessions int `json:"sessions"`
	Minutes  int `json:"minutes"`
}

// contextWindow bestimmt den Zeitraum: ab held_on der letzten abgeschlossenen
// Runde desselben Kaders vor dieser (sonst Saisonbeginn des Kaders) bis
// held_on dieser Runde, wenn sie abgeschlossen ist, sonst bis heute.
func (h *Handler) contextWindow(ctx context.Context, rd Round) (since, until string, err error) {
	err = h.db.QueryRowContext(ctx, `SELECT held_on FROM development_rounds
		WHERE kader_id = ? AND status = 'closed' AND id <> ? AND (held_on < ? OR (held_on = ? AND id < ?))
		ORDER BY held_on DESC, id DESC LIMIT 1`, rd.KaderID, rd.ID, rd.HeldOn, rd.HeldOn, rd.ID).Scan(&since)
	if errors.Is(err, sql.ErrNoRows) {
		err = h.db.QueryRowContext(ctx, `SELECT s.start_date FROM kader k JOIN seasons s ON s.id = k.season_id
			WHERE k.id = ?`, rd.KaderID).Scan(&since)
	}
	if err != nil {
		return "", "", err
	}
	if len(since) > 10 {
		since = since[:10]
	}
	until = time.Now().Format("2006-01-02")
	if rd.Status == "closed" {
		until = rd.HeldOn
	}
	return since, until, nil
}

// GetPlayerContext — GET /api/development-rounds/{id}/players/{memberId}/context.
// Tier: spielerentwicklung: read (irgendwo), Objekt: Kader der Runde, Spieler
// im Kader.
func (h *Handler) GetPlayerContext(w http.ResponseWriter, r *http.Request) {
	rd, _, memberID, ok := h.playerInRound(w, r, accessRead)
	if !ok {
		return
	}
	ctx := r.Context()
	out, err := h.playerContext(ctx, rd, memberID, auth.ClaimsFromCtx(ctx).UserID)
	if err != nil {
		internal(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handler) playerContext(ctx context.Context, rd Round, memberID, userID int) (PlayerContext, error) {
	since, until, err := h.contextWindow(ctx, rd)
	if err != nil {
		return PlayerContext{}, err
	}
	out := PlayerContext{Since: since, Until: until}
	if err := h.db.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(ta.present = 1), 0)
		FROM training_sessions ts
		LEFT JOIN training_attendances ta ON ta.training_id = ts.id AND ta.member_id = ?
		WHERE ts.kader_id = ? AND ts.status = 'active' AND ts.attendance_tracked = 1
		  AND date(ts.date) BETWEEN date(?) AND date(?)`,
		memberID, rd.KaderID, since, until).Scan(&out.Trainings.Total, &out.Trainings.Attended); err != nil {
		return out, err
	}
	var linked bool
	if err := h.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM bwhv_players WHERE member_id = ?)`, memberID).Scan(&linked); err != nil {
		return out, err
	}
	if linked {
		g := ContextGames{}
		if err := h.db.QueryRowContext(ctx, `SELECT COUNT(DISTINCT pg.report_id), COALESCE(SUM(pg.goals), 0)
			FROM bwhv_players p
			JOIN bwhv_player_games pg ON pg.player_id = p.id
			JOIN bwhv_reports br ON br.id = pg.report_id AND br.state = 'parsed'
			JOIN bwhv_games bg ON bg.id = br.bwhv_game_id
			WHERE p.member_id = ? AND date(bg.date) BETWEEN date(?) AND date(?)`,
			memberID, since, until).Scan(&g.Played, &g.Goals); err != nil {
			return out, err
		}
		out.Games = &g
	}
	if err := h.db.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(duration_min), 0)
		FROM training_diary_entries WHERE member_id = ? AND date(trained_on) BETWEEN date(?) AND date(?)`,
		memberID, since, until).Scan(&out.Diary.Sessions, &out.Diary.Minutes); err != nil {
		return out, err
	}
	notes, err := h.notesOf(ctx, memberID, since, userID)
	if err != nil {
		return out, err
	}
	// Bis-Grenze: bei abgeschlossener Runde keine späteren Notizen.
	out.Notes = []Note{}
	for _, n := range notes {
		if n.NotedOn <= until {
			out.Notes = append(out.Notes, n)
		}
	}
	return out, nil
}
