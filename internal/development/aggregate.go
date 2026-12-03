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
