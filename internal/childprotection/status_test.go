package childprotection_test

import (
	"testing"
	"time"

	cp "github.com/team-stuttgart/teamwerk-oss/internal/childprotection"
)

func day(s string) time.Time {
	d, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return d
}

func statusOf(items []cp.Item, k cp.Kind) cp.Item {
	for _, it := range items {
		if it.Kind == k {
			return it
		}
	}
	return cp.Item{}
}

func TestCompute(t *testing.T) {
	months := map[cp.Kind]int{cp.Ehrenkodex: 0, cp.Selbstverpflichtung: 0, cp.Fuehrungszeugnis: 60, cp.Schulung: 48}
	today := day("2026-11-14")
	cases := []struct {
		name    string
		records []cp.Record
		kind    cp.Kind
		status  string
		until   string
	}{
		{"fehlt", nil, cp.Schulung, cp.StatusMissing, ""},
		{"gültig", []cp.Record{{ID: 1, Kind: cp.Schulung, DoneOn: "2025-01-10"}}, cp.Schulung, cp.StatusValid, "2029-01-10"},
		{"abgelaufen", []cp.Record{{ID: 1, Kind: cp.Schulung, DoneOn: "2022-11-13"}}, cp.Schulung, cp.StatusExpired, "2026-11-13"},
		{"Ablauf heute ist noch nicht abgelaufen", []cp.Record{{ID: 1, Kind: cp.Schulung, DoneOn: "2022-11-14"}}, cp.Schulung, cp.StatusExpiring, "2026-11-14"},
		// Grenze 56 Tage: 2027-01-09 ist genau 56 Tage nach heute.
		{"bald fällig an der Grenze", []cp.Record{{ID: 1, Kind: cp.Schulung, DoneOn: "2023-01-09"}}, cp.Schulung, cp.StatusExpiring, "2027-01-09"},
		{"einen Tag hinter der Grenze gültig", []cp.Record{{ID: 1, Kind: cp.Schulung, DoneOn: "2023-01-10"}}, cp.Schulung, cp.StatusValid, "2027-01-10"},
		{"unbefristet", []cp.Record{{ID: 1, Kind: cp.Ehrenkodex, DoneOn: "2016-03-01"}}, cp.Ehrenkodex, cp.StatusValid, ""},
		{"jüngster Eintrag gewinnt", []cp.Record{
			{ID: 2, Kind: cp.Schulung, DoneOn: "2020-01-01"},
			{ID: 1, Kind: cp.Schulung, DoneOn: "2025-06-01"},
		}, cp.Schulung, cp.StatusValid, "2029-06-01"},
		{"Führungszeugnis zählt ab Ausstellung", []cp.Record{
			{ID: 1, Kind: cp.Fuehrungszeugnis, DoneOn: "2026-10-01", IssuedOn: "2021-12-01", NoRelevantEntry: true},
		}, cp.Fuehrungszeugnis, cp.StatusExpiring, "2026-12-01"},
	}
	for _, c := range cases {
		got := statusOf(cp.Compute(c.records, months, today), c.kind)
		if got.Status != c.status || got.ValidUntil != c.until {
			t.Errorf("%s: %s bis %q, erwartet %s bis %q", c.name, got.Status, got.ValidUntil, c.status, c.until)
		}
	}
}

func TestCompute_AlleArtenUndOpen(t *testing.T) {
	items := cp.Compute(nil, nil, day("2026-11-14"))
	if len(items) != 4 {
		t.Fatalf("%d Arten, erwartet 4", len(items))
	}
	if !cp.Open(items) {
		t.Error("ohne Einträge muss die Person offen sein")
	}
	all := []cp.Record{
		{ID: 1, Kind: cp.Ehrenkodex, DoneOn: "2026-01-01"},
		{ID: 2, Kind: cp.Selbstverpflichtung, DoneOn: "2026-01-01"},
		{ID: 3, Kind: cp.Fuehrungszeugnis, DoneOn: "2026-01-01", IssuedOn: "2025-12-01", NoRelevantEntry: true},
		{ID: 4, Kind: cp.Schulung, DoneOn: "2026-01-01"},
	}
	if cp.Open(cp.Compute(all, nil, day("2026-11-14"))) {
		t.Error("mit vier gültigen Nachweisen darf die Person nicht offen sein")
	}
}

// Eine kürzere Frist wirkt sofort auf bestehende Einträge.
func TestCompute_FristGesenkt(t *testing.T) {
	recs := []cp.Record{{ID: 1, Kind: cp.Schulung, DoneOn: "2024-01-01"}}
	if s := statusOf(cp.Compute(recs, map[cp.Kind]int{cp.Schulung: 48}, day("2026-11-14")), cp.Schulung).Status; s != cp.StatusValid {
		t.Errorf("48 Monate: %s", s)
	}
	if s := statusOf(cp.Compute(recs, map[cp.Kind]int{cp.Schulung: 24}, day("2026-11-14")), cp.Schulung).Status; s != cp.StatusExpired {
		t.Errorf("24 Monate: %s", s)
	}
}
