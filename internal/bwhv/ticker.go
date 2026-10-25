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

var (
	tickerHalftime = regexp.MustCompile(`(?i)^Spielstand .*Halbzeit`)
	// tickerEnd erkennt die Meldung, mit der der Ticker das Spiel beendet.
	// ANNAHME: Der Wortlaut ist nicht dokumentiert und noch nicht an einem
	// echten Spiel bestätigt (openspec liveticker-ergebnis, Aufgabe 1.1).
	tickerEnd = regexp.MustCompile(`(?i)^(Spielstand .*(Spielende|Endstand|Ende)|Spielende|Abpfiff|Spiel beendet|Endstand)`)
)

// FinishedTicker meldet, ob der Ticker das Spielende NACH der Halbzeit zeigt,
// und liefert dann den Endstand. Eine Halbzeit-Meldung ist kein Spielende:
// das Ende zählt nur, wenn zuvor die Halbzeit gemeldet wurde.
func FinishedTicker(msgs []TickerMessage) (home, guest int, ok bool) {
	msgs = NormalizeTicker(msgs)
	seenHalf := false
	for _, m := range msgs {
		switch {
		case tickerHalftime.MatchString(m.Message):
			seenHalf = true
		case seenHalf && tickerEnd.MatchString(m.Message):
			return m.HomeScore, m.GuestScore, true
		}
	}
	return 0, 0, false
}
