package gamestats

import (
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/team-stuttgart/teamwerk-oss/internal/bwhv"
)

// Diagnose des Live-Tickers. Der Ticker ist eine undokumentierte Schnittstelle;
// diese Zeilen sollen im Betrieb zeigen, WIE seine Daten aussehen und OB sie
// berücksichtigt werden. Zwei Wege:
//
//   - slog-Zeile event="ticker_diag" je Begegnung und Tick (Entscheidung und
//     letzte Meldung). Der Cron-Prozess schreibt nach
//     /var/log/teamwerk-scheduler.log, nicht ins journald; für Better Stack
//     braucht es eine zusätzliche Vector-Quelle (teamwerk-ops, vector.toml).
//   - Roh-Aufzeichnung als JSON-Zeilen unter <BWHV_REPORT_DIR>/ticker-diag/
//     (je Spiel eine Datei, nur bei geänderter Meldungsliste): die letzten
//     Meldungen im Originalwortlaut. Sie enthält nur Spielzeit, Meldungstext
//     (Trikotnummern, keine Namen) und Stände.

// Entscheidungen von TickerStep je Begegnung und Tick.
const (
	decNoToken     = "kein_token"
	decTickerError = "ticker_fehler"
	decNotFinished = "kein_ende"
	decScoreTaken  = "ende_stand_uebernommen" // gemeldet, Stand aus dem Ticker
	decAnnounced   = "ende_gemeldet"
	decAlready     = "ende_schon_gemeldet"
)

// diagKeepDays begrenzt die Aufbewahrung der Roh-Aufzeichnungen.
const diagKeepDays = 30

// diagTail ist die Zahl der letzten Meldungen je Aufzeichnungszeile.
const diagTail = 8

// SetTickerDiagDir schaltet die Roh-Aufzeichnung ein ("" = aus).
func (s *Store) SetTickerDiagDir(dir string) { s.diagDir = dir }

type tickerDiag struct {
	game       TickerGame
	minutes    int
	tokenKnown bool
	msgs       []bwhv.TickerMessage
	fetchErr   error
	endHome    int
	endGuest   int
	ended      bool
	decision   string
}

type diagLine struct {
	T          string               `json:"t"`
	GameNo     string               `json:"game_no"`
	Minutes    int                  `json:"minuten_nach_anwurf"`
	Decision   string               `json:"decision"`
	TokenKnown bool                 `json:"token_known"`
	Stored     *[2]int              `json:"stored_score,omitempty"`
	Ticker     *[2]int              `json:"ticker_end_score,omitempty"`
	Count      int                  `json:"messages"`
	Tail       []bwhv.TickerMessage `json:"tail,omitempty"`
	Error      string               `json:"error,omitempty"`
}

func (d tickerDiag) line(now time.Time) diagLine {
	l := diagLine{T: now.UTC().Format(time.RFC3339), GameNo: d.game.GameNo, Minutes: d.minutes,
		Decision: d.decision, TokenKnown: d.tokenKnown, Count: len(d.msgs)}
	if d.game.HomeGoals != nil && d.game.GuestGoals != nil {
		l.Stored = &[2]int{*d.game.HomeGoals, *d.game.GuestGoals}
	}
	if d.ended {
		l.Ticker = &[2]int{d.endHome, d.endGuest}
	}
	from := len(d.msgs) - diagTail
	if from < 0 {
		from = 0
	}
	l.Tail = d.msgs[from:]
	if d.fetchErr != nil {
		l.Error = d.fetchErr.Error()
	}
	return l
}

// record schreibt Log-Zeile und (bei geänderter Meldungsliste) Roh-Aufzeichnung.
func (s *Store) recordDiag(d tickerDiag, now time.Time) {
	l := d.line(now)
	last := ""
	if n := len(d.msgs); n > 0 {
		last = d.msgs[n-1].Message
	}
	attrs := []any{"event", "ticker_diag", "source", "ticker", "game_no", l.GameNo,
		"minuten_nach_anwurf", l.Minutes, "decision", l.Decision, "token_known", l.TokenKnown,
		"messages", l.Count, "last_message", last}
	if l.Stored != nil {
		attrs = append(attrs, "stored_score", *l.Stored)
	}
	if l.Ticker != nil {
		attrs = append(attrs, "ticker_end_score", *l.Ticker)
	}
	if l.Error != "" {
		attrs = append(attrs, "error", l.Error)
	}
	slog.Info("bwhv: Ticker-Diagnose", attrs...)

	if s.diagDir == "" || (d.fetchErr == nil && len(d.msgs) == 0 && d.decision == decNoToken) {
		return
	}
	// Nur bei Änderung aufzeichnen (Meldungszahl, letzte Meldung, Entscheidung).
	// Der Cron-Prozess lebt nur einen Tick lang, der Vergleich liest deshalb die
	// letzte Zeile der Datei statt Prozessspeicher.
	writeDiagFile(s.diagDir, now, l, last)
}

// lastDiagLine liest die letzte Zeile einer Aufzeichnung (leer, wenn es keine gibt).
func lastDiagLine(path string) (diagLine, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return diagLine{}, false
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	var l diagLine
	if json.Unmarshal([]byte(lines[len(lines)-1]), &l) != nil {
		return diagLine{}, false
	}
	return l, true
}

func writeDiagFile(dir string, now time.Time, l diagLine, last string) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		slog.Warn("bwhv: Ticker-Diagnose nicht ablegbar", "error", err)
		return
	}
	name := now.Format("2006-01-02") + "_" + sanitizeName(l.GameNo) + ".jsonl"
	path := filepath.Join(dir, name)
	if prev, ok := lastDiagLine(path); ok && prev.Decision == l.Decision && prev.Count == l.Count &&
		(len(prev.Tail) == 0 || prev.Tail[len(prev.Tail)-1].Message == last) {
		return
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o640)
	if err != nil {
		slog.Warn("bwhv: Ticker-Diagnose nicht ablegbar", "error", err)
		return
	}
	defer f.Close()
	b, err := json.Marshal(l)
	if err != nil {
		return
	}
	_, _ = f.Write(append(b, '\n'))
	pruneDiag(dir, now)
}

func sanitizeName(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == '-' || r == '_' {
			return r
		}
		return '_'
	}, s)
}

// pruneDiag entfernt Aufzeichnungen, die älter als diagKeepDays sind.
func pruneDiag(dir string, now time.Time) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	cutoff := now.AddDate(0, 0, -diagKeepDays)
	for _, e := range entries {
		if info, err := e.Info(); err == nil && !e.IsDir() && info.ModTime().Before(cutoff) {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}
