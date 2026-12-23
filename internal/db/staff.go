package db

import (
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
)

// StaffOf liefert eine abgeleitete Tabelle (kader_id, member_id) mit den
// Mannschaftszuordnungen (kader_staff), deren Funktion am Block mindestens die
// Stufe trägt — nur nicht archivierte, mannschaftsgebundene Funktionen (View
// kader_staff_rights, Migration 079). Wie bisher bei kader_trainers zählt die
// Eintragung; ob die Person die Funktion noch trägt, prüft das Router-Gate
// über den Token. Spaltengleich mit
// kader_trainers, sodass eine Lesestelle nur den Tabellenausdruck tauscht:
//
//	JOIN `+appdb.StaffOf(rights.Training, rights.Read)+` kt ON kt.kader_id = k.id
//
// Block und Stufe stammen aus dem Katalog in internal/rights (keine Eingabe),
// deshalb als Literal im SQL.
func StaffOf(b rights.Block, l rights.Level) string {
	if !rights.Known(b) || l == rights.None {
		panic("appdb.StaffOf: unbekannter Block oder Stufe None: " + string(b))
	}
	levels := `'write'`
	if l == rights.Read {
		levels = `'read','write'`
	}
	return `(SELECT DISTINCT kader_id, member_id FROM kader_staff_rights WHERE block = '` +
		string(b) + `' AND level IN (` + levels + `))`
}

// StaffMembershipsOf ist StaffOf auf Mannschaftsebene — spaltengleich mit
// trainer_memberships (id, member_id, team_id, season_id), nur Kader mit
// teams-Zwilling.
func StaffMembershipsOf(b rights.Block, l rights.Level) string {
	return `(SELECT DISTINCT ks.kader_id * 100000 + ks.member_id AS id, ks.member_id, k.team_id, k.season_id
		FROM ` + StaffOf(b, l) + ` ks JOIN kader k ON k.id = ks.kader_id
		WHERE k.team_id IS NOT NULL)`
}

// AllStaff liefert alle Mannschaftszuordnungen (kader_id, member_id) gleich
// welcher Funktion — für Zugehörigkeit statt Rechte: wer zum Stab eines Kaders
// gehört, zählt nicht als Teilnehmer, ist bei Trainings zugesagt und sieht die
// Termine. Hängt wie bisher kader_trainers an der Eintragung, nicht an einer
// getragenen Funktion.
const AllStaff = `(SELECT DISTINCT kader_id, member_id FROM kader_staff)`

// AllStaffMemberships ist AllStaff auf Mannschaftsebene — spaltengleich mit
// trainer_memberships (id, member_id, team_id, season_id), alle
// Mannschaftsfunktionen, nur Kader mit teams-Zwilling.
const AllStaffMemberships = `(SELECT DISTINCT ks.kader_id * 100000 + ks.member_id AS id, ks.member_id, k.team_id, k.season_id
		FROM ` + AllStaff + ` ks JOIN kader k ON k.id = ks.kader_id
		WHERE k.team_id IS NOT NULL)`
