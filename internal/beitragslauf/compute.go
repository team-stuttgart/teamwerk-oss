// Package beitragslauf berechnet und exportiert SEPA-Beitragsläufe.
//
// Bewusste Vereinfachungen: Fälligkeit immer 01.07., alle Spieler als Kinder
// eingestuft (keine Volljährigkeits-/Ausbildungsprüfung), alle Einzüge RCUR.
// Der Jahresbeitrag wird exakt halbiert (keine monatsgenaue Pro-rata-Berechnung),
// wenn das Mitglied unterjährig ein- oder austritt oder die Saison das erste
// Abrechnungsjahr des Vereins ist (siehe halfFee).
package beitragslauf

import (
	"time"
)

// SeasonInfo beschreibt das Abrechnungsjahr für Satz-Stichtag und Halbierung.
type SeasonInfo struct {
	Label     string
	Start     time.Time // start_date der Saison
	End       time.Time // end_date der Saison
	Stichtag  time.Time // 01.07. des Startjahres (Fälligkeit + Satz-Stichtag)
	Inaugural bool      // erstes Abrechnungsjahr des Vereins → alle zahlen halb
}

// halfFee bestimmt, ob der Jahresbeitrag halbiert wird, und den Grund.
// Priorität: erstjahr → eintritt → austritt. Die Ermäßigungen stapeln NICHT —
// es wird höchstens einmal halbiert.
func halfFee(m MemberRow, s SeasonInfo) (bool, string) {
	if s.Inaugural {
		return true, "erstjahr"
	}
	if inWindow(m.JoinDate, s.Start, s.End) {
		return true, "eintritt"
	}
	if m.Status == "ausgetreten" && inWindow(m.ExitDate, s.Start, s.End) {
		return true, "austritt"
	}
	return false, ""
}

// inWindow prüft, ob ein ISO-Datum (YYYY-MM-DD) inklusive beider Grenzen im
// Fenster [start, end] liegt. Leeres/ungültiges Datum → false.
func inWindow(date string, start, end time.Time) bool {
	if len(date) < 10 {
		return false
	}
	d, err := time.Parse("2006-01-02", date[:10])
	if err != nil {
		return false
	}
	return !d.Before(start) && !d.After(end)
}

// BeitragsGruppe bildet den Member-Status auf die Beitragsgruppe ab.
// "" bedeutet: nicht einzuziehen (ausgetreten/extern/anwaerter o. Ä.).
func BeitragsGruppe(status string) string {
	switch status {
	case "aktiv", "verletzt":
		return "aktiv"
	case "pausiert", "passiv":
		return "passiv"
	default:
		return ""
	}
}

// AktivKategorie wählt innerhalb der Aktiv-Gruppe anhand der
// Stammverein-Zugehörigkeit. Volljährigkeit/Ausbildung spielen keine Rolle.
func AktivKategorie(mitStammverein bool) string {
	if mitStammverein {
		return "aktiv_mit"
	}
	return "aktiv_ohne"
}
