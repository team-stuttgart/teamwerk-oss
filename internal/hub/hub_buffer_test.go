package hub

import "testing"

// TestSubscribeUser_BurstOhneVerlust: ein Burst mehrerer Themen (ein Handler
// meldet games, duties, event-note …) darf nicht verloren gehen, solange der
// Stream noch nicht gelesen hat.
func TestSubscribeUser_BurstOhneVerlust(t *testing.T) {
	h := NewHub()
	ch := h.SubscribeUser(1)
	events := []string{"games", "duties", "event-note", "trainings", "absences", "mitfahrgelegenheiten", "attendance-changed", "dashboard"}
	for _, e := range events {
		h.BroadcastToUser(1, e)
	}
	for _, want := range events {
		select {
		case got := <-ch:
			if got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		default:
			t.Fatalf("Event %q verloren", want)
		}
	}
}
