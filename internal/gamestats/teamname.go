package gamestats

import (
	"context"
	"sort"
	"strconv"
	"strings"
)

// Die Tabelle des Verbands führt Mannschaften unter dem Langnamen ("HRR
// Meißenheim/Nonnenweier/Ottenheim"), der Spielplan unter einem Kürzel ("HRR
// M/N/O"). Eine Auswahl aus der Tabelle fände im Spielplan nichts. ResolveTeams
// ordnet jedem Namen den ähnlichsten Spielplan-Namen zu.

// teamTokens zerlegt einen Namen in kleingeschriebene Wörter ohne Umlaute und
// liefert die Mannschaftsnummer ("Team Stuttgart 2" → 2, ohne Nummer 1).
// Jahreszahlen ("TSV Heiningen 1892") zählen weder als Wort noch als Nummer.
func teamTokens(s string) (tokens []string, number int) {
	number = 1
	repl := strings.NewReplacer("-", " ", "/", " ", ".", " ", "&", " ", ",", " ")
	for _, f := range strings.Fields(normalizeName(repl.Replace(s))) {
		if n, err := strconv.Atoi(f); err == nil {
			if n < 100 {
				number = n
			}
			continue
		}
		tokens = append(tokens, f)
	}
	return tokens, number
}

// isSubsequence: alle Zeichen von short stehen in dieser Reihenfolge in long.
func isSubsequence(short, long string) bool {
	i := 0
	for j := 0; j < len(long) && i < len(short); j++ {
		if short[i] == long[j] {
			i++
		}
	}
	return i == len(short)
}

// tokenSim bewertet zwei Wörter von 0 bis 1: gleich, Wortanfang ("opp" für
// "oppenweiler"), Wortteil ("filder" in "ostfildern").
func tokenSim(x, y string) float64 {
	switch {
	case x == y:
		return 1
	case len(x) == 1 || len(y) == 1:
		if x[0] == y[0] {
			return 0.6
		}
	case strings.HasPrefix(x, y) || strings.HasPrefix(y, x):
		return 0.8
	case len(x) >= 4 && len(y) >= 4 && (strings.Contains(x, y) || strings.Contains(y, x)):
		return 0.6
	}
	return 0
}

// bestSim ist die beste Ähnlichkeit von x zu einem Wort in other. Ein Kürzel wie
// "jano" oder "hcob" passt zu keinem einzelnen Wort, wohl aber als Buchstabenfolge
// zum zusammengesetzten Rest ("jugendhandball…ostfildern").
func bestSim(x string, other []string) float64 {
	best := 0.0
	for _, y := range other {
		if s := tokenSim(x, y); s > best {
			best = s
		}
	}
	if best < 0.6 && len(x) >= 2 && len(x) <= 6 && len(other) > 1 {
		if isSubsequence(x, strings.Join(other, "")) {
			best = 0.5
		}
	}
	return best
}

// teamSimilarity: 0 (kein Zusammenhang, oder andere Mannschaftsnummer) bis 1.
func teamSimilarity(a, b string) float64 {
	ta, na := teamTokens(a)
	tb, nb := teamTokens(b)
	if na != nb || len(ta) == 0 || len(tb) == 0 {
		return 0
	}
	sum := 0.0
	for _, x := range ta {
		sum += bestSim(x, tb)
	}
	for _, y := range tb {
		sum += bestSim(y, ta)
	}
	return sum / float64(len(ta)+len(tb))
}

// ResolveTeams ordnet jedem Namen aus names den Namen aus canonical zu, der ihm
// am ähnlichsten ist. Namen, die schon in canonical stehen, bleiben, und jeder
// Spielplan-Name wird höchstens einmal vergeben: erst die ähnlichsten Paare, der
// Rest ergibt sich durch Ausschluss (so landet "Saase3 Leutershausen Handball"
// bei "S3L Handball", obwohl beide kaum ein Wort teilen). Ein Name ohne
// ähnlichen Kandidaten fehlt im Ergebnis.
func ResolveTeams(names, canonical []string) map[string]string {
	out := make(map[string]string, len(names))
	taken := make(map[string]bool, len(canonical))
	isCanon := make(map[string]bool, len(canonical))
	for _, c := range canonical {
		isCanon[c] = true
	}
	var open []string
	for _, n := range names {
		if isCanon[n] {
			out[n] = n
			taken[n] = true
		} else if _, done := out[n]; !done {
			out[n] = ""
			open = append(open, n)
		}
	}
	type pair struct {
		name, canon string
		score       float64
	}
	var pairs []pair
	for _, n := range open {
		for _, c := range canonical {
			if taken[c] {
				continue
			}
			if s := teamSimilarity(n, c); s > 0 {
				pairs = append(pairs, pair{n, c, s})
			}
		}
	}
	sort.SliceStable(pairs, func(i, j int) bool { return pairs[i].score > pairs[j].score })
	for _, p := range pairs {
		if out[p.name] != "" || taken[p.canon] {
			continue
		}
		out[p.name] = p.canon
		taken[p.canon] = true
	}
	for n, c := range out {
		if c == "" {
			delete(out, n)
		}
	}
	return out
}

// StaffelTeam ist eine Mannschaft der Staffel in der Auswahl: Anzeigename
// (Langname der Tabelle, sonst der Spielplan-Name) und die weiteren
// Schreibweisen, unter denen sie in Spielplan und Verlauf steht.
type StaffelTeam struct {
	Name    string   `json:"name"`
	Aliases []string `json:"aliases"`
}

// StaffelTeams liefert jede Mannschaft mit Spielen genau einmal. Tabelle und
// Spielplan nennen sie verschieden; ohne diese Zusammenführung stünde sie in der
// Auswahl doppelt, und "Alle Mannschaften" riefe sie zweimal ab. Eine Mannschaft
// nur in der Tabelle (ohne Spiel) fehlt: für sie gäbe es keine Matrix.
func (s *Store) StaffelTeams(ctx context.Context, staffelID int) ([]StaffelTeam, error) {
	games, err := s.loadGames(ctx, staffelID)
	if err != nil {
		return nil, err
	}
	canonical := teamsOf(games)
	var table []string
	if rows, err := s.StaffelTable(ctx, staffelID); err == nil {
		for _, r := range rows {
			table = append(table, r.TeamName)
		}
	}
	resolved := ResolveTeams(table, canonical)
	byCanon := make(map[string]string, len(resolved))
	for _, name := range table {
		if c, ok := resolved[name]; ok {
			byCanon[c] = name
		}
	}
	out := make([]StaffelTeam, 0, len(canonical))
	for _, c := range canonical {
		t := StaffelTeam{Name: c, Aliases: []string{}}
		if long, ok := byCanon[c]; ok && long != c {
			t.Name, t.Aliases = long, []string{c}
		}
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}
