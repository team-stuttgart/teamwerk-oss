package rights

// SeedFunction ist eine Bestandsfunktion, wie Migration 078 sie anlegt.
type SeedFunction struct {
	Key, Label         string
	Scope              string
	ExternAllowed      bool
	Leadership         bool
	ChatVisibleDefault bool
	Player             bool
	System             bool
	Levels             map[Block]Level
}

// Seed ist Seed S1 (openspec/changes/archive/2026-10-17-vereinsfunktionen-rechte/seed-mapping.md)
// als Go-Wert. Quelle der Wahrheit im Betrieb ist die DB; dieser Wert dient
// Tokens ohne DB-Bezug (Tests, die Personas nur über Funktionsnamen kennen).
// TestSeed_EntsprichtMigrationen hält ihn deckungsgleich mit den Migrationen.
var Seed = []SeedFunction{
	{Key: "spieler", Label: "Spieler", Scope: "verein", Player: true, System: true},
	{Key: "trainer", Label: "Trainer", Scope: "mannschaft", ExternAllowed: true, ChatVisibleDefault: true, System: true,
		Levels: map[Block]Level{Spielbetrieb: Write, Kader: Write, Training: Write, Dienste: Write, Videos: Write, Mitteilungen: Write, Spielerentwicklung: Write}},
	{Key: "sportliche_leitung", Label: "Sportliche Leitung", Scope: "verein", Leadership: true, ChatVisibleDefault: true,
		Levels: map[Block]Level{Vereinsdaten: Read, Spielbetrieb: Write, Kader: Write, Training: Write, Dienste: Write, Videos: Write, Mitteilungen: Write, ChatGruppen: Write, Spielerentwicklung: Write}},
	{Key: "vorstand", Label: "Vorstand", Scope: "verein", Leadership: true, ChatVisibleDefault: true,
		Levels: map[Block]Level{
			Mitglieder: Write, Nutzer: Write, Finanzen: Write, Vereinsdaten: Write, Spielbetrieb: Write,
			SpielplanImport: Write, Kader: Write, Training: Read, Dienste: Write, DiensteVerwaltung: Write,
			DiensteMassenlauf: Write, Spielberichte: Write, Videos: Write, Dokumente: Write,
			Mitteilungen: Write, ChatGruppen: Write, TermineStill: Write, KontenSchliessen: Write,
			Kinderschutz: Write,
		}},
	{Key: "vorstand_beisitzer", Label: "Vorstands-Beisitzer", Scope: "verein", Leadership: true, ChatVisibleDefault: true},
	{Key: "kassierer", Label: "Kassierer", Scope: "verein", ChatVisibleDefault: true,
		Levels: map[Block]Level{Mitglieder: Read, Finanzen: Write, Vereinsdaten: Read}},
	{Key: "medien", Label: "Medien", Scope: "verein", ExternAllowed: true,
		Levels: map[Block]Level{Spielberichte: Write}},
}

// SeedGrant bildet den Grant aus Funktionsschlüsseln nach dem Seed — für
// Tokens ohne DB-Bezug. Unbekannte Schlüssel landen in Keys, verleihen aber
// nichts. teamKader ordnet jede mannschaftsgebundene Funktion diesen Kadern zu.
func SeedGrant(role string, keys []string, teamKader []int) Grant {
	bySeed := make(map[string]SeedFunction, len(Seed))
	for _, s := range Seed {
		bySeed[s.Key] = s
	}
	fns := make([]FunctionRow, 0, len(keys))
	for _, k := range keys {
		s, ok := bySeed[k]
		if !ok {
			fns = append(fns, FunctionRow{Key: k, Scope: "verein"})
			continue
		}
		fns = append(fns, FunctionRow{Key: k, Scope: s.Scope, Player: s.Player, Leadership: s.Leadership, Levels: s.Levels})
	}
	byFn := map[string][]int{}
	for _, f := range fns {
		if f.Scope == "mannschaft" {
			byFn[f.Key] = teamKader
		}
	}
	return Combine(role == "admin", fns, byFn)
}
