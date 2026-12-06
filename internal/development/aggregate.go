package development

import "sort"

// score ist ein einzelner Wert: Bewertender, Runde, Kompetenz.
type score struct {
	RoundID      int
	RaterUserID  int
	CompetencyID int
	Value        int
}

// summary ist der Durchschnitt je Kompetenz und gesamt.
type summary struct {
	PerCompetency map[int]float64
	// Overall ist das Mittel der Kompetenz-Durchschnitte (nil ohne Werte). So
	// zählt ein Bewertender mit vielen ausgefüllten Feldern nicht stärker als
	// einer mit wenigen.
	Overall *float64
}

// summarize mittelt die Werte je Kompetenz über alle Bewertenden.
func summarize(scores []score) summary {
	sum := map[int]int{}
	cnt := map[int]int{}
	for _, s := range scores {
		sum[s.CompetencyID] += s.Value
		cnt[s.CompetencyID]++
	}
	out := summary{PerCompetency: map[int]float64{}}
	if len(cnt) == 0 {
		return out
	}
	total := 0.0
	for c, n := range cnt {
		avg := float64(sum[c]) / float64(n)
		out.PerCompetency[c] = avg
		total += avg
	}
	overall := total / float64(len(cnt))
	out.Overall = &overall
	return out
}

// byRound gruppiert Werte nach Runde.
func byRound(scores []score) map[int][]score {
	out := map[int][]score{}
	for _, s := range scores {
		out[s.RoundID] = append(out[s.RoundID], s)
	}
	return out
}

// onlyRater filtert auf einen Bewertenden (0 = alle).
func onlyRater(scores []score, rater int) []score {
	if rater == 0 {
		return scores
	}
	out := []score{}
	for _, s := range scores {
		if s.RaterUserID == rater {
			out = append(out, s)
		}
	}
	return out
}

// raterStat ist der Vergleich eines Bewertenden: Zahl seiner Bewertungen mit
// Werten und das Mittel ihrer Gesamtdurchschnitte.
type raterStat struct {
	UserID  int      `json:"user_id"`
	Name    string   `json:"name"`
	Count   int      `json:"count"`
	Average *float64 `json:"average"`
}

// compareRaters bildet je Bewertendem (Bewertung = Runde × Bewertender)
// Anzahl und Mittel, sortiert nach Name.
func compareRaters(scores []score, names map[int]string) []raterStat {
	type key struct{ round, rater int }
	groups := map[key][]score{}
	for _, s := range scores {
		k := key{s.RoundID, s.RaterUserID}
		groups[k] = append(groups[k], s)
	}
	sums := map[int]float64{}
	counts := map[int]int{}
	for k, g := range groups {
		if o := summarize(g).Overall; o != nil {
			sums[k.rater] += *o
			counts[k.rater]++
		}
	}
	out := []raterStat{}
	for rater, n := range counts {
		avg := sums[rater] / float64(n)
		out = append(out, raterStat{UserID: rater, Name: names[rater], Count: n, Average: &avg})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].UserID < out[j].UserID
	})
	return out
}

// CompetencyPoint ist eine Runde im Verlauf einer Kompetenz: die Werte je
// Bewertendem (Schlüssel user_id) und ihr Mittel. Ein Bewertender ohne Wert
// fehlt in Scores, er zählt nie als 0.
type CompetencyPoint struct {
	RoundID int         `json:"round_id"`
	Scores  map[int]int `json:"scores"`
	Average float64     `json:"average"`
}

// CompetencySeries ist der Verlauf einer Kompetenz über die Runden.
type CompetencySeries struct {
	CompetencyID int               `json:"competency_id"`
	Label        string            `json:"label"`
	Archived     bool              `json:"archived"`
	Points       []CompetencyPoint `json:"points"`
}

// RaterPoint ist der Gesamtdurchschnitt eines Bewertenden in einer Runde.
type RaterPoint struct {
	RoundID int     `json:"round_id"`
	Average float64 `json:"average"`
}

// RaterSeries ist der Verlauf eines Bewertenden.
type RaterSeries struct {
	UserID int          `json:"user_id"`
	Points []RaterPoint `json:"points"`
}

// competencyMeta beschreibt eine Kompetenz für den Verlauf in der Reihenfolge
// des Kompetenzprofils (archivierte zuletzt).
type competencyMeta struct {
	ID       int
	Label    string
	Archived bool
}

// competencySeries bildet je Kompetenz (Reihenfolge aus comps) und Runde
// (Reihenfolge aus roundOrder) die Werte je Bewertendem und deren Mittel.
// Der Mittelwert ist derselbe wie summarize(...).PerCompetency der Runde,
// also derselbe wie in Matrix und Kompetenzprofil. Kompetenzen ohne Wert
// entfallen.
func competencySeries(scores []score, comps []competencyMeta, roundOrder []int) []CompetencySeries {
	type key struct{ comp, round int }
	cells := map[key]map[int]int{}
	for _, s := range scores {
		k := key{s.CompetencyID, s.RoundID}
		if cells[k] == nil {
			cells[k] = map[int]int{}
		}
		cells[k][s.RaterUserID] = s.Value
	}
	out := []CompetencySeries{}
	for _, c := range comps {
		cs := CompetencySeries{CompetencyID: c.ID, Label: c.Label, Archived: c.Archived, Points: []CompetencyPoint{}}
		for _, rid := range roundOrder {
			vals := cells[key{c.ID, rid}]
			if len(vals) == 0 {
				continue
			}
			sum := 0
			for _, v := range vals {
				sum += v
			}
			cs.Points = append(cs.Points, CompetencyPoint{RoundID: rid, Scores: vals, Average: float64(sum) / float64(len(vals))})
		}
		if len(cs.Points) > 0 {
			out = append(out, cs)
		}
	}
	return out
}

// raterSeries bildet je Bewertendem (Reihenfolge aus raters) und Runde dessen
// Gesamtdurchschnitt, gleich dem Verlauf mit ?rater= desselben Bewertenden.
func raterSeries(scores []score, raters []raterStat, roundOrder []int) []RaterSeries {
	out := []RaterSeries{}
	for _, rs := range raters {
		perRound := byRound(onlyRater(scores, rs.UserID))
		s := RaterSeries{UserID: rs.UserID, Points: []RaterPoint{}}
		for _, rid := range roundOrder {
			if o := summarize(perRound[rid]).Overall; o != nil {
				s.Points = append(s.Points, RaterPoint{RoundID: rid, Average: *o})
			}
		}
		out = append(out, s)
	}
	return out
}
