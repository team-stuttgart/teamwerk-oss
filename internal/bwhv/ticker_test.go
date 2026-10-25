package bwhv

import "testing"

func msg(sec int, text string, h, g int) TickerMessage {
	return TickerMessage{Seconds: sec, Message: text, HomeScore: h, GuestScore: g}
}

func TestFinishedTicker(t *testing.T) {
	half := msg(1500, "Spielstand 14:12 1. Halbzeit", 14, 12)
	end := msg(3000, "Spielstand 28:24 2. Halbzeit", 28, 24)

	cases := []struct {
		name         string
		msgs         []TickerMessage
		wantH, wantG int
		want         bool
	}{
		{"leer", nil, 0, 0, false},
		{"nur Halbzeit-Pause", []TickerMessage{msg(60, "Spielzeit gestartet", 0, 0), half}, 0, 0, false},
		{"Ende nach 2. Halbzeit", []TickerMessage{half, msg(1501, "Spielzeit gestartet", 14, 12), end}, 28, 24, true},
		{"Unterbrechung nach dem Ende hebt es nicht auf", []TickerMessage{half, end, msg(3001, "Spielzeit gestoppt", 28, 24)}, 28, 24, true},
		{"Unterbrechung mitten im Spiel ist kein Ende", []TickerMessage{half, msg(2000, "Spielzeit gestoppt", 20, 18)}, 0, 0, false},
		{"Tor nach der Ende-Meldung: kein Ende", []TickerMessage{half, end, msg(3002, "Tor durch die Nummer 3 der Heimmannschaft", 29, 24)}, 0, 0, false},
		{"zurückgenommenes Tor vor dem Ende", []TickerMessage{
			half, msg(2000, "Tor durch die Nummer 3 der Heimmannschaft", 15, 12),
			msg(2001, "Tor durch die Nummer 3 der Heimmannschaft", 14, 12), end,
		}, 28, 24, true},
	}
	for _, c := range cases {
		h, g, ok := FinishedTicker(c.msgs)
		if ok != c.want || h != c.wantH || g != c.wantG {
			t.Errorf("%s: = %d:%d %v, want %d:%d %v", c.name, h, g, ok, c.wantH, c.wantG, c.want)
		}
	}
}

func TestNormalizeTicker_NimmtToreZurueck(t *testing.T) {
	in := []TickerMessage{msg(1, "Tor", 1, 0), msg(2, "Tor", 2, 0), msg(3, "Tor", 1, 0), msg(4, "Tor", 1, 1)}
	out := NormalizeTicker(in)
	if len(out) != 2 || out[len(out)-1].GuestScore != 1 {
		t.Errorf("normalisiert = %+v", out)
	}
}
