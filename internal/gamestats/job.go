package gamestats

import (
	"context"
	"log/slog"
	"path/filepath"
	"time"

	appconfig "github.com/team-stuttgart/teamwerk-oss/internal/config"

	"database/sql"

	"github.com/team-stuttgart/teamwerk-oss/internal/bwhv"
	"github.com/team-stuttgart/teamwerk-oss/internal/notify"
	"github.com/team-stuttgart/teamwerk-oss/internal/timez"
)

// catalogHour ist die Stunde des täglichen Katalog- und Spielplan-Laufs.
//
// Er läuft unabhängig von Spieltagen, weil der erste Lauf einer Saison sonst
// nie ein Fenster bekäme: das Fenster wird aus dem gespeicherten Spielplan
// abgeleitet, und den gibt es vorher nicht (design.md §4). Er ist außerdem der
// Weg, auf dem Verlegungen in den Spielplan kommen.
const catalogHour = 6

// pollRunTimeout deckt einen vollständigen Lauf über alle Staffeln ab.
const pollRunTimeout = 30 * time.Minute

// pollLockName ist die Sperrdatei im Ablageverzeichnis. Sie verhindert, dass
// sich zwei Minuten-Ticks überlappen: ein Lauf dauert wegen der
// Höflichkeitspause je Abruf bis zu einer Minute und länger, der Cron startet
// aber jede Minute einen neuen Prozess.
const pollLockName = ".poll.lock"

// SchedulerJob liefert den Minutentakt-Einstieg des BWHV-Polls.
//
// Er wird von der Komposition (main.go) in den Scheduler eingehängt, statt dass
// der Scheduler dieses Paket importiert: scheduler ist Foundation und darf
// keine Domäne importieren. Die Alternative wäre, den ganzen Lauf im Scheduler
// zu duplizieren (design.md §8).
//
// Der Lauf ist SYNCHRON. Der Scheduler läuft nicht im Server-Prozess, sondern
// als Cron-Prozess (`teamwerk scheduler:run`), der nach dem letzten Job endet.
// Ein über background.Go gestarteter Lauf starb deshalb mit dem Prozess, bevor
// er die erste Anfrage beendet hatte — auf Prod lief so wochenlang kein
// einziger automatischer Abruf, nur die manuellen. Die Sperrdatei ersetzt die
// Nebenläufigkeit: ein Tick, der einen noch laufenden Vorgänger findet,
// überspringt.
func SchedulerJob(db *sql.DB, cfg *appconfig.Config) func() {
	return func() { runPollTick(db, cfg, bwhv.NewClient(), time.Now()) }
}

func runPollTick(db *sql.DB, cfg *appconfig.Config, client *bwhv.Client, now time.Time) {
	// BwhvOrgID ist der Abschalter, NICHT BwhvReportDir: dessen getEnv-Default
	// (./storage/bwhv-reports) greift immer, der Wert ist also nie leer. Ein
	// Guard darauf wäre wirkungslos gewesen.
	//
	// Ohne zugeordnete Staffel geht ohnehin kein einziger Request raus —
	// StaffelCodes liefert leer und der Lauf endet vor dem Netzzugriff. Der
	// Schalter ist für Instanzen gedacht, die das hart ausschließen wollen.
	if cfg == nil || cfg.BwhvOrgID <= 0 {
		return
	}
	store := NewStore(db)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	seasonID, err := store.ActiveSeason(ctx)
	if err != nil {
		return // ohne aktive Saison gibt es nichts abzurufen
	}

	now = now.In(timez.Berlin())
	catalogRun := now.Hour() == catalogHour && now.Minute() == 0

	var due []DueStaffel
	if !catalogRun {
		due, err = store.DueStaffeln(ctx, seasonID, now)
		if err != nil {
			slog.Error("bwhv: Fälligkeit nicht ermittelbar", "error", err)
			return
		}
		if len(due) == 0 {
			// Ein laufendes Spiel braucht den Ticker auch in einem Tick, in dem
			// keine Staffel fällig ist (Spielplan eben erst geholt).
			running, err := store.tickerGames(ctx, now, 0)
			if err != nil || len(running) == 0 {
				return
			}
		}
	}

	release, ok, err := tryLock(filepath.Join(cfg.BwhvReportDir, pollLockName))
	if err != nil {
		slog.Error("bwhv: Sperrdatei nicht anlegbar", "error", err)
		return
	}
	if !ok {
		slog.Info("bwhv: vorheriger Lauf noch aktiv, Tick übersprungen")
		return
	}
	defer release()

	poller := NewPoller(store, client, NewReportStore(cfg.BwhvReportDir), cfg.BwhvOrgID)
	runCtx, runCancel := context.WithTimeout(context.Background(), pollRunTimeout)
	defer runCancel()

	if catalogRun {
		res, err := poller.SyncStaffeln(runCtx, seasonID)
		if err != nil {
			slog.Error("bwhv: Katalog-Lauf fehlgeschlagen", "error", err)
			return
		}
		slog.Info("bwhv: Katalog-Lauf", "staffeln", res.Staffeln, "spiele_geaendert", res.GamesChanged)
		announce(runCtx, db, cfg)
		return
	}

	res, err := poller.RunDue(runCtx, seasonID, due)
	if err != nil {
		slog.Error("bwhv: Poll fehlgeschlagen", "error", err)
	} else if res.Changed() {
		slog.Info("bwhv: Poll",
			"staffeln", res.Staffeln, "spiele_geaendert", res.GamesChanged,
			"berichte_geparst", res.ReportsParsed, "berichte_fehlgeschlagen", res.ReportsFailed,
			"spieler_zugeordnet", res.PlayersLinked)
	}
	// Ticker: das früheste Spielende laufender eigener Begegnungen. Nach dem
	// Spielplan-Abruf desselben Ticks, damit der Stand schon gespeichert ist —
	// aber auch, wenn der scheitert: der Ticker braucht nur das gemerkte Token
	// und ist eine andere Schnittstelle. Am 25.10.2026 drosselte Handball4All
	// den Spielplan (HTTP 429), der Ticker lief weiter (die Homepage zeigte
	// ihn), und der Abbruch an dieser Stelle verschluckte das Spielende.
	store.SetTickerDiagDir(filepath.Join(cfg.BwhvReportDir, "ticker-diag"))
	store.TickerStep(runCtx, client, now)
	announce(runCtx, db, cfg)
}

// announce versendet die im Lauf erkannten Ergebnis- und Platzierungs-
// Meldungen. SYNCHRON mit notify.Send: der Cron-Prozess endet nach dem
// letzten Job, ein SendAsync stürbe mit ihm (gleiche Falle wie der Lauf selbst).
// Die Meldungen sind schon in der Transaktion des Spielplans angelegt; fällt
// der Versand hier aus, holt ihn der nächste Lauf nach.
func announce(ctx context.Context, db *sql.DB, cfg *appconfig.Config) {
	Announcer(db, cfg)(ctx)
}

// Announcer liefert den Versand der Ergebnis-Meldungen über notify.Send. Im
// Server (manueller Abruf) läuft er bereits in einem background.Go-Lauf.
func Announcer(db *sql.DB, cfg *appconfig.Config) func(ctx context.Context) int {
	return func(ctx context.Context) int {
		n, err := SendAnnouncements(ctx, db, cfg, notify.Send)
		if err != nil {
			slog.Error("bwhv: Ergebnis-Meldungen nicht versandt", "error", err)
			return 0
		}
		if n > 0 {
			slog.Info("bwhv: Ergebnis-Meldungen versandt", "anzahl", n)
		}
		return n
	}
}
