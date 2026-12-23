package dutynudge

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	appconfig "github.com/team-stuttgart/teamwerk-oss/internal/config"
	appdb "github.com/team-stuttgart/teamwerk-oss/internal/db"
	"github.com/team-stuttgart/teamwerk-oss/internal/dutyfairness"
	"github.com/team-stuttgart/teamwerk-oss/internal/notify"
	"github.com/team-stuttgart/teamwerk-oss/internal/timez"
)

// Zeitfenster des Laufs (Vereinszeit): abends, wenn Familien planen.
const (
	runFromHour  = 17
	runUntilHour = 20
	// runMarkerKey hält in system_settings den Tag des letzten Laufs.
	runMarkerKey = "dienst_motivation_lauf"
)

// SchedulerJob liefert den Tick-Job für Scheduler.AddJob. Er läuft bei jedem
// Cron-Tick, arbeitet aber höchstens einmal am Tag im Zeitfenster.
func SchedulerJob(db *sql.DB, cfg *appconfig.Config) func() {
	return func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		n, err := RunIfDue(ctx, db, cfg, time.Now())
		if err != nil {
			slog.Error("dienst-motivation: Lauf fehlgeschlagen", "err", err)
			return
		}
		if n > 0 {
			slog.Info("dienst-motivation: Einladungen versandt", "anzahl", n)
		}
	}
}

// RunIfDue führt Run aus, wenn die Funktion an ist, die Ortszeit im Fenster
// liegt und heute noch kein Lauf stattfand. -1 = nicht fällig.
func RunIfDue(ctx context.Context, db *sql.DB, cfg *appconfig.Config, now time.Time) (int, error) {
	local := now.In(timez.Berlin())
	if local.Hour() < runFromHour || local.Hour() >= runUntilHour {
		return -1, nil
	}
	st, err := LoadSettings(ctx, db)
	if err != nil || !st.Enabled {
		return -1, err
	}
	claimed, err := claimDay(ctx, db, local.Format("2006-01-02"))
	if err != nil || !claimed {
		return -1, err
	}
	return Run(ctx, db, cfg, now)
}

// claimDay setzt den Tagesmarker atomar; false = heute schon gelaufen.
func claimDay(ctx context.Context, db *sql.DB, today string) (bool, error) {
	if _, err := db.ExecContext(ctx, `INSERT OR IGNORE INTO system_settings (key, value) VALUES (?, '')`, runMarkerKey); err != nil {
		return false, err
	}
	res, err := db.ExecContext(ctx, `UPDATE system_settings SET value = ?, updated_at = CURRENT_TIMESTAMP
		WHERE key = ? AND value <> ?`, today, runMarkerKey, today)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n == 1, nil
}

// Run legt je eingeladenem Konto höchstens eine Einladung an und sendet sie.
// Liefert die Zahl neuer Einladungen. Ohne Prüfung von Schalter und Fenster
// (das tut RunIfDue).
func Run(ctx context.Context, db *sql.DB, cfg *appconfig.Config, now time.Time) (int, error) {
	st, err := LoadSettings(ctx, db)
	if err != nil {
		return 0, err
	}
	if len(st.Variants) == 0 {
		return 0, nil
	}
	seasonID, err := activeSeason(ctx, db)
	if err != nil || seasonID == 0 {
		return 0, err
	}
	snap, err := dutyfairness.Compute(ctx, db, seasonID)
	if err != nil {
		return 0, err
	}
	since := now.AddDate(0, 0, -st.IntervalDays)
	targets, err := findTargets(ctx, db, snap, st, &since)
	if err != nil || len(targets) == 0 {
		return 0, err
	}
	data, err := loadRunData(ctx, db, seasonID, now)
	if err != nil {
		return 0, err
	}
	teamNames, err := teamLongNames(ctx, db)
	if err != nil {
		return 0, err
	}

	sent := 0
	for _, t := range targets {
		p := pick(data.candidates(t, st.Variants), st.Mode)
		if p == nil {
			continue
		}
		created, err := insertNudge(ctx, db, t.UserID, *p)
		if err != nil {
			return sent, err
		}
		if !created {
			continue
		}
		title, body := texts(*p, teamNames[p.TeamID])
		// Cron-Prozess: synchron, SendAsync stürbe mit dem Prozess.
		notify.Send(db, cfg, []int{t.UserID}, Category, title, body, "/", notify.NoEmail())
		sent++
	}
	return sent, nil
}

func loadRunData(ctx context.Context, db *sql.DB, seasonID int, now time.Time) (*runData, error) {
	today := now.In(timez.Berlin())
	today = time.Date(today.Year(), today.Month(), today.Day(), 12, 0, 0, 0, timez.Berlin())
	slots, err := loadOpenSlots(ctx, db, seasonID, day(today, 0), day(today, teamGoalDays))
	if err != nil {
		return nil, err
	}
	prog, err := teamProgress(ctx, db, seasonID)
	if err != nil {
		return nil, err
	}
	days := map[string]progress{}
	for off := countdownFrom; off <= countdownTo; off++ {
		d := day(today, off)
		if days[d], err = dayProgress(ctx, db, seasonID, d); err != nil {
			return nil, err
		}
	}
	return &runData{today: today, slots: slots, progress: prog, days: days}, nil
}

func insertNudge(ctx context.Context, db *sql.DB, userID int, p plan) (bool, error) {
	res, err := db.ExecContext(ctx, `
		INSERT OR IGNORE INTO duty_nudges (user_id, kind, team_id, game_id, slot_id, day, dedup_key)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		userID, p.Kind, nullInt(p.TeamID), nullInt(p.GameID), nullInt(p.SlotID), nullStr(p.Day), p.DedupKey)
	if err != nil {
		return false, fmt.Errorf("dutynudge insert: %w", err)
	}
	n, _ := res.RowsAffected()
	return n == 1, nil
}

// teamLongNames: Anzeigename je Team (Langform, nie teams.name).
func teamLongNames(ctx context.Context, db *sql.DB) (map[int]string, error) {
	rows, err := db.QueryContext(ctx, `SELECT t.id, `+appdb.TeamLongName("t")+` FROM teams t`)
	if err != nil {
		return nil, fmt.Errorf("dutynudge team names: %w", err)
	}
	defer rows.Close()
	out := map[int]string{}
	for rows.Next() {
		var id int
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		out[id] = name
	}
	return out, rows.Err()
}

var weekdays = [...]string{"Sonntag", "Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag"}

func weekday(date string) string {
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		return date
	}
	return weekdays[t.Weekday()]
}

// texts baut Titel und Text des Push. Nie eine persönliche Bilanz, kein
// Vergleich, keine Namen: genannt werden nur Team, Termin und freie Plätze.
func texts(p plan, team string) (title, body string) {
	switch p.Kind {
	case KindEinladung:
		when := p.Slot.Time
		if when != "" {
			when = " um " + when + " Uhr"
		}
		return fmt.Sprintf("Hilfst du am %s?", weekday(p.Slot.Date)),
			fmt.Sprintf("Beim Heimspiel der %s ist %s%s noch frei. Passt das bei dir?", team, p.Slot.Type, when)
	case KindCountdown:
		free := p.Progress.Total - p.Progress.Filled
		if free <= 0 {
			free = p.Slot.Free
		}
		if p.Progress.ratio() >= teamGoalMin {
			return fmt.Sprintf("Heimspieltag am %s", weekday(p.Day)),
				fmt.Sprintf("Fast alle Helfer-Plätze sind besetzt, nur noch %s frei. Machst du den Tag mit uns komplett?", plural(free, "einer", "%d"))
		}
		return fmt.Sprintf("Heimspieltag am %s", weekday(p.Day)),
			fmt.Sprintf("Für den Heimspieltag sind noch %s frei. Mit dir wird es ein toller Tag!", plural(free, "ein Helfer-Platz", "%d Helfer-Plätze"))
	default:
		open := p.Progress.Total - p.Progress.Filled
		headline := "Gemeinsam schaffen wir's"
		if p.Progress.ratio() >= 0.75 {
			headline = "Fast geschafft"
		}
		return fmt.Sprintf("%s: %s", team, headline),
			fmt.Sprintf("Schon %d von %d Diensten sind vergeben. Die letzten %d schaffen wir gemeinsam!", p.Progress.Filled, p.Progress.Total, open)
	}
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return fmt.Sprintf(many, n)
}

func nullInt(v int) any {
	if v <= 0 {
		return nil
	}
	return v
}

func nullStr(v string) any {
	if v == "" {
		return nil
	}
	return v
}
