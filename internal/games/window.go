package games

import (
	"net/http"
	"time"
)

// maxWindowGames deckelt die Antwort eines Zeitfensters nur gegen Missbrauch
// (ein Fenster über Jahre). Eine Kalenderwoche liegt weit darunter.
const maxWindowGames = 2000

// queryDateWindow liest das optionale Zeitfenster ?from=YYYY-MM-DD&to=YYYY-MM-DD.
// windowed meldet, ob beide gesetzt sind; ok ist false, wenn nur eines gesetzt
// ist, ein Datum nicht parst oder to vor from liegt.
func queryDateWindow(r *http.Request) (from, to string, windowed, ok bool) {
	q := r.URL.Query()
	from, to = q.Get("from"), q.Get("to")
	if from == "" && to == "" {
		return "", "", false, true
	}
	f, errF := time.Parse(time.DateOnly, from)
	t, errT := time.Parse(time.DateOnly, to)
	if errF != nil || errT != nil || t.Before(f) {
		return "", "", false, false
	}
	return from, to, true, true
}
