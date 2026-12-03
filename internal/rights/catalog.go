// Package rights hält den statischen Katalog der Rechte-Blöcke und wertet aus,
// welche Stufe ein Nutzer je Block über seine Vereinsfunktionen hat
// (Change vereinsfunktionen-rechte).
//
// Vereinsfunktionen sind Daten (club_functions, Migration 078); die Blöcke
// selbst stehen hier im Code und werden zur Laufzeit nicht erweitert. Eine
// Zuordnung zu einem Block, der nicht im Katalog steht, verleiht kein Recht.
//
// Foundation-Package: auth (Token) und policy (Prädikate) bauen darauf auf.
// Importiert nur stdlib.
package rights

// MaintainerKey ist der Schlüssel der Funktion, die neben der System-Rolle
// admin Vereinsfunktionen pflegen darf (E6). Das Pflegerecht ist bewusst kein
// Rechte-Block: ein Block „Funktionen pflegen“ ließe sich selbst vergeben
// (design.md §8). Einzige erlaubte Stelle für einen Funktionsnamen außerhalb
// von Seed und Tests (Arch-Gate TestNoClubFunctionNamesInCode).
const MaintainerKey = "vorstand"

// Block ist ein im Code benannter Funktionsbereich.
type Block string

// Der Katalog. Reihenfolge = Spaltenreihenfolge der Verwaltungsoberfläche.
const (
	Mitglieder         Block = "mitglieder"
	Nutzer             Block = "nutzer"
	Finanzen           Block = "finanzen"
	Vereinsdaten       Block = "vereinsdaten"
	Spielbetrieb       Block = "spielbetrieb"
	SpielplanImport    Block = "spielplan_import"
	Kader              Block = "kader"
	Training           Block = "training"
	Dienste            Block = "dienste"
	DiensteVerwaltung  Block = "dienste_verwaltung"
	DiensteMassenlauf  Block = "dienste_massenlauf"
	Spielberichte      Block = "spielberichte"
	Videos             Block = "videos"
	Dokumente          Block = "dokumente"
	Mitteilungen       Block = "mitteilungen"
	ChatGruppen        Block = "chat_gruppen"
	TermineStill       Block = "termine_still"
	KontenSchliessen   Block = "konten_schliessen"
	Kinderschutz       Block = "kinderschutz"
	Spielerentwicklung Block = "spielerentwicklung"
)

// Level ist die Stufe je Block. Write schließt Read ein.
type Level int

const (
	None Level = iota
	Read
	Write
)

// ParseLevel liest den DB-Wert ('read'/'write'); alles andere ist None.
func ParseLevel(s string) Level {
	switch s {
	case "read":
		return Read
	case "write":
		return Write
	}
	return None
}

// String liefert den DB-Wert ('read'/'write', leer für None).
func (l Level) String() string {
	switch l {
	case Read:
		return "read"
	case Write:
		return "write"
	}
	return ""
}

// Info beschreibt einen Block.
type Info struct {
	Block Block
	Label string
	// HasRead: false = Schalter, der Block kennt nur None oder Write.
	HasRead bool
	// TeamCapable: eine mannschaftsgebundene Funktion kann hier ein Recht
	// verleihen. Bei false bleibt ein Grant aus einer Mannschaftsfunktion
	// wirkungslos.
	TeamCapable bool
	// SensitiveFrom: ab dieser Stufe darf nur die System-Rolle admin den Block
	// einer Funktion geben oder entziehen (E6). None = nicht sensibel.
	SensitiveFrom Level
}

var catalog = []Info{
	{Mitglieder, "Mitglieder", true, true, Write},
	{Nutzer, "Nutzer", false, false, Read},
	{Finanzen, "Finanzen", true, false, Read},
	{Vereinsdaten, "Vereinsdaten", true, false, None},
	{Spielbetrieb, "Spielbetrieb", true, true, None},
	{SpielplanImport, "Spielplan-Import", false, false, None},
	{Kader, "Kader", true, true, None},
	{Training, "Training", true, true, None},
	{Dienste, "Dienste", true, true, None},
	{DiensteVerwaltung, "Dienst-Verwaltung", false, false, None},
	{DiensteMassenlauf, "Dienst-Massenlauf", false, false, None},
	{Spielberichte, "Spielberichte", false, false, None},
	{Videos, "Videos", true, true, None},
	{Dokumente, "Dokumente", false, false, None},
	{Mitteilungen, "Mitteilungen", false, true, None},
	{ChatGruppen, "Chat-Gruppen", false, false, None},
	{TermineStill, "Termine still löschen", false, false, None},
	{KontenSchliessen, "Konten schließen", false, false, Write},
	{Kinderschutz, "Kinderschutz", true, false, Read},
	{Spielerentwicklung, "Spielerentwicklung", true, true, Read},
}

var byBlock = func() map[Block]Info {
	m := make(map[Block]Info, len(catalog))
	for _, i := range catalog {
		m[i.Block] = i
	}
	return m
}()

// Catalog liefert alle Blöcke in Anzeigereihenfolge (Kopie).
func Catalog() []Info {
	return append([]Info(nil), catalog...)
}

// Lookup liefert die Beschreibung eines Blocks; ok=false für unbekannte Blöcke.
func Lookup(b Block) (Info, bool) {
	i, ok := byBlock[b]
	return i, ok
}

// Known meldet, ob der Block im Katalog steht.
func Known(b Block) bool {
	_, ok := byBlock[b]
	return ok
}

// Valid meldet, ob die Stufe für den Block zulässig ist: Schalter-Blöcke
// kennen kein Read.
func Valid(b Block, l Level) bool {
	i, ok := byBlock[b]
	if !ok {
		return false
	}
	switch l {
	case None, Write:
		return true
	case Read:
		return i.HasRead
	}
	return false
}

// Sensitive meldet, ob das Setzen oder Entziehen der Stufe l am Block b der
// System-Rolle admin vorbehalten ist (finanzen, nutzer in jeder Stufe — als
// Schalter nur Write —, mitglieder ab Write).
func Sensitive(b Block, l Level) bool {
	i, ok := byBlock[b]
	return ok && i.SensitiveFrom != None && l >= i.SensitiveFrom
}
