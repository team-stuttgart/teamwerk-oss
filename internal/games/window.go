package games

import (
	"net/http"
	"time"
)

// maxWindowDays begrenzt die Länge eines Zeitfensters von GET /api/games. Die
// Kalender-Woche braucht 7 Tage; ohne Grenze lieferte ein Fenster über
// Jahrzehnte tausende Spiele mit je drei Zählabfragen (gemessen 1,5 s und
// 1,4 MB je Aufruf).
const maxWindowDays = 62

// maxMyGamesWindowDays begrenzt GET /api/games/my. /termine fragt
// min(Saisonbeginn, heute−365) bis max(Saisonende, heute+365) ab
// (terminWindow.ts) — mindestens 730 Tage, mehr, wenn die aktive Saison
// veraltet ist. Die Grenze schützt vor Fenstern über Jahrzehnte, nicht vor
// einer langen Saison.
const maxMyGamesWindowDays = 1500

// myGamesDefaultDays: ohne Fenster liefert /api/games/my heute ± so viele Tage
// statt der ganzen Historie (gemessen ohne Grenze: 1,7 s und 2,7 MB je Aufruf
// bei 4500 Spielen).
const myGamesDefaultDays = 365

// maxWindowGames deckelt die Zeilen eines Fensters zusätzlich gegen einen
// ungewöhnlich dichten Spielplan.
const maxWindowGames = 1000

// queryDateWindow liest das optionale Zeitfenster ?from=YYYY-MM-DD&to=YYYY-MM-DD.
// windowed meldet, ob beide gesetzt sind; code ist der Fehlercode für eine
// 400-Antwort: "invalid_date", wenn nur eines gesetzt ist, ein Datum nicht
// parst oder to vor from liegt, "date_range_too_large" bei mehr als
// maxWindowDays Tagen.
func queryDateWindow(r *http.Request) (from, to string, windowed bool, code string) {
	q := r.URL.Query()
	from, to = q.Get("from"), q.Get("to")
	if from == "" && to == "" {
		return "", "", false, ""
	}
	if from == "" || to == "" {
		return "", "", false, "invalid_date"
	}
	if code := checkWindow(from, to, maxWindowDays); code != "" {
		return "", "", false, code
	}
	return from, to, true, ""
}

// myGamesWindow liest das Zeitfenster von /api/games/my. Fehlende Grenzen
// werden mit heute ∓ myGamesDefaultDays ergänzt; Prüfung wie queryDateWindow,
// aber mit maxMyGamesWindowDays.
func myGamesWindow(r *http.Request, now time.Time) (from, to, code string) {
	q := r.URL.Query()
	from, to = q.Get("from"), q.Get("to")
	if from == "" {
		from = now.AddDate(0, 0, -myGamesDefaultDays).Format(time.DateOnly)
	}
	if to == "" {
		to = now.AddDate(0, 0, myGamesDefaultDays).Format(time.DateOnly)
	}
	return from, to, checkWindow(from, to, maxMyGamesWindowDays)
}

// checkWindow liefert den Fehlercode eines ungültigen Fensters oder "".
func checkWindow(from, to string, maxDays int) string {
	f, errF := time.Parse(time.DateOnly, from)
	t, errT := time.Parse(time.DateOnly, to)
	if errF != nil || errT != nil || t.Before(f) {
		return "invalid_date"
	}
	if t.Sub(f) > time.Duration(maxDays)*24*time.Hour {
		return "date_range_too_large"
	}
	return ""
}
