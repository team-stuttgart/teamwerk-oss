// Package childprotection führt die Kinderschutz-Nachweise (Ehrenkodex,
// Selbstverpflichtung, erweitertes Führungszeugnis, Sensibilisierungsschulung)
// der Mitglieder, die eine Funktion mit child_protection_required tragen
// (Change kinderschutz-nachweise).
//
// Vom Führungszeugnis hält das Package nur die Einsichtnahme fest (§ 72a SGB
// VIII): Datum, Ausstellungsdatum und „kein einschlägiger Eintrag“. Eine Datei
// oder einen Inhalt nimmt es nie an.
package childprotection

import (
	"sort"
	"time"
)

// Kind ist eine Nachweisart.
type Kind string

const (
	Ehrenkodex          Kind = "ehrenkodex"
	Selbstverpflichtung Kind = "selbstverpflichtung"
	Fuehrungszeugnis    Kind = "fuehrungszeugnis"
	Schulung            Kind = "schulung"
)

// Kinds sind alle Nachweisarten in Anzeigereihenfolge.
var Kinds = []Kind{Ehrenkodex, Selbstverpflichtung, Fuehrungszeugnis, Schulung}

// DefaultMonths ist die Gültigkeit je Art in Monaten, wenn system_settings
// keinen Wert hat (0 = unbefristet). Dieselben Werte legt Migration 096 an.
var DefaultMonths = map[Kind]int{Ehrenkodex: 0, Selbstverpflichtung: 0, Fuehrungszeugnis: 60, Schulung: 48}

// MaxMonths begrenzt die einstellbare Gültigkeit.
const MaxMonths = 120

// ExpiringDays: so viele Tage vor Ablauf gilt ein Nachweis als „läuft bald ab“.
const ExpiringDays = 56

// Status eines Nachweises.
const (
	StatusMissing  = "missing"
	StatusValid    = "valid"
	StatusExpiring = "expiring"
	StatusExpired  = "expired"
)

const dateLayout = "2006-01-02"

// Valid meldet, ob k eine bekannte Art ist.
func (k Kind) Valid() bool {
	for _, x := range Kinds {
		if x == k {
			return true
		}
	}
	return false
}

// Record ist ein erfasster Nachweis.
type Record struct {
	ID              int    `json:"id"`
	Kind            Kind   `json:"kind"`
	DoneOn          string `json:"done_on"`
	IssuedOn        string `json:"issued_on,omitempty"`
	NoRelevantEntry bool   `json:"no_relevant_entry,omitempty"`
	RecordedByName  string `json:"recorded_by_name,omitempty"`
	RecordedAt      string `json:"recorded_at"`
}

// baseDate ist das Datum, ab dem die Gültigkeit zählt: beim Führungszeugnis
// die Ausstellung, sonst das Datum des Nachweises. Bei Führungszeugnis und
// Schulung ist es der Monatserste (gespeichert wird nur der Monat).
func (r Record) baseDate() string {
	if r.Kind == Fuehrungszeugnis && r.IssuedOn != "" {
		return r.IssuedOn
	}
	return r.DoneOn
}

// Item ist der Stand einer Art für eine Person.
type Item struct {
	Kind       Kind   `json:"kind"`
	Status     string `json:"status"`
	BaseDate   string `json:"base_date,omitempty"`
	ValidUntil string `json:"valid_until,omitempty"`
}

// Compute berechnet je Art den Status aus dem Eintrag mit dem jüngsten
// Bezugsdatum (bei Gleichstand der zuletzt erfasste). Die Gültigkeit kommt
// aus months, eine fehlende Art aus DefaultMonths.
func Compute(records []Record, months map[Kind]int, today time.Time) []Item {
	latest := map[Kind]Record{}
	sorted := append([]Record(nil), records...)
	sort.SliceStable(sorted, func(i, j int) bool {
		bi, bj := sorted[i].baseDate(), sorted[j].baseDate()
		if bi != bj {
			return bi < bj
		}
		return sorted[i].ID < sorted[j].ID
	})
	for _, r := range sorted {
		latest[r.Kind] = r
	}
	day := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	out := make([]Item, 0, len(Kinds))
	for _, k := range Kinds {
		r, ok := latest[k]
		if !ok {
			out = append(out, Item{Kind: k, Status: StatusMissing})
			continue
		}
		it := Item{Kind: k, Status: StatusValid, BaseDate: r.baseDate()}
		m, ok := months[k]
		if !ok {
			m = DefaultMonths[k]
		}
		base, err := time.Parse(dateLayout, it.BaseDate)
		if m > 0 && err == nil {
			until := base.AddDate(0, m, 0)
			it.ValidUntil = until.Format(dateLayout)
			switch {
			case until.Before(day):
				it.Status = StatusExpired
			case !until.After(day.AddDate(0, 0, ExpiringDays)):
				it.Status = StatusExpiring
			}
		}
		out = append(out, it)
	}
	return out
}

// Open meldet, ob mindestens ein Nachweis nicht gültig ist.
func Open(items []Item) bool {
	for _, it := range items {
		if it.Status != StatusValid {
			return true
		}
	}
	return false
}
