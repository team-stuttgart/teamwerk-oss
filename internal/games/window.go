package games

import (
	"net/http"
	"time"
)

// maxWindowDays begrenzt die Länge eines Zeitfensters. Die Kalender-Woche
// braucht 7 Tage; ohne Grenze lieferte ein Fenster über Jahrzehnte tausende
// Spiele mit je drei Zählabfragen (gemessen 1,5 s und 1,4 MB je Aufruf).
const maxWindowDays = 62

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
	f, errF := time.Parse(time.DateOnly, from)
	t, errT := time.Parse(time.DateOnly, to)
	if errF != nil || errT != nil || t.Before(f) {
		return "", "", false, "invalid_date"
	}
	if t.Sub(f) > maxWindowDays*24*time.Hour {
		return "", "", false, "date_range_too_large"
	}
	return from, to, true, ""
}
