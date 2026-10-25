package bwhv

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// maxTickerBytes begrenzt eine Ticker-Antwort. Ein Spiel hat einige hundert
// Meldungen zu wenigen Hundert Byte.
const maxTickerBytes = 2 << 20

// TickerMessage ist eine Meldung des Live-Tickers (getAllTickerMessages).
// Das Format ist nicht dokumentiert; gelesen werden nur die vier Felder, die
// auch die Vereins-Homepage nutzt.
type TickerMessage struct {
	Seconds    int // game_time: Spielzeit in Sekunden
	Message    string
	HomeScore  int
	GuestScore int
}

type rawTickerMessage struct {
	GameTime   flexInt `json:"game_time"`
	Message    string  `json:"message"`
	HomeScore  flexInt `json:"home_score"`
	GuestScore flexInt `json:"guest_score"`
}

// FetchTicker liefert die Meldungen des Live-Tickers eines Spiels in der
// Reihenfolge des Dienstes. Ein unbekanntes oder abgelaufenes Token liefert
// eine leere Liste oder einen Fehler — beides gilt für den Aufrufer als „kein
// Spielende erkannt".
func (c *Client) FetchTicker(ctx context.Context, token string) ([]TickerMessage, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, fmt.Errorf("kein Ticker-Token")
	}
	q := url.Values{"token": {token}, "cmd": {"getAllTickerMessages"}}
	b, _, err := c.do(ctx, "POST", c.base+"/service/if_ticker_data.php?"+q.Encode(), maxTickerBytes)
	if err != nil {
		return nil, err
	}
	var raw []rawTickerMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, fmt.Errorf("Ticker-Antwort nicht lesbar: %w", err)
	}
	out := make([]TickerMessage, len(raw))
	for i, r := range raw {
		out[i] = TickerMessage{Seconds: int(r.GameTime), Message: strings.TrimSpace(r.Message),
			HomeScore: int(r.HomeScore), GuestScore: int(r.GuestScore)}
	}
	return out, nil
}

// NormalizeTicker nimmt zurückgenommene Tore heraus. Der Zeitnehmer korrigiert
// per neuer Meldung: sinkt der Gesamtstand, war das davor eingetragene Tor
// falsch; beide Meldungen entfallen, der Stand bleibt der letzte gültige
// (gleiche Regel wie auf der Vereins-Homepage).
func NormalizeTicker(msgs []TickerMessage) []TickerMessage {
	out := make([]TickerMessage, 0, len(msgs))
	total := -1
	for _, m := range msgs {
		t := m.HomeScore + m.GuestScore
		if len(out) > 0 && t < total {
			out = out[:len(out)-1]
			total = t
			continue
		}
		out = append(out, m)
		total = t
	}
	return out
}

// tickerEnd erkennt die Meldung, mit der der Ticker das Spiel beendet: „Spielstand …
// 2. Halbzeit“. Quelle: die Vereins-Homepage, die dieselbe Schnittstelle liest und
// diese Meldung als Spielende anzeigt; Handball4All nimmt das Token erst einige
// Minuten danach zurück. („Spielstand … Halbzeit“ ohne die 2. ist die Pause.)
var tickerEnd = regexp.MustCompile(`(?i)^Spielstand .*2\. Halbzeit`)

// tickerPause erkennt die Unterbrechungen („Spielzeit gestartet/gestoppt“), die auch
// nach dem Ende noch kommen können und das Ende nicht aufheben.
var tickerPause = regexp.MustCompile(`(?i)^Spielzeit gest`)

// FinishedTicker meldet, ob der Ticker das Spielende zeigt, und liefert dann den
// Endstand. Das Ende gilt, wenn die letzte Meldung — von Zeitnehmer-Unterbrechungen
// abgesehen — „Spielstand … 2. Halbzeit“ ist: folgt danach noch ein Tor oder eine
// Strafe, war es keines, und eine Halbzeit-Pause ist ohnehin kein Ende.
func FinishedTicker(msgs []TickerMessage) (home, guest int, ok bool) {
	msgs = NormalizeTicker(msgs)
	for i := len(msgs) - 1; i >= 0; i-- {
		if tickerPause.MatchString(msgs[i].Message) {
			continue
		}
		if tickerEnd.MatchString(msgs[i].Message) {
			return msgs[i].HomeScore, msgs[i].GuestScore, true
		}
		return 0, 0, false
	}
	return 0, 0, false
}
