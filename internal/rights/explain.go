package rights

// Explanation erklärt einen Block in der Verwaltungsoberfläche: was er umfasst
// und was man mit jeder Stufe konkret tun kann (Menüpunkte, Aktionen). Die
// Texte beschreiben die Prüfstellen im Code (policy.NavFor, Capabilities,
// Router-Gates, seed-mapping.md); wer eine Prüfung umhängt, passt den Text an.
type Explanation struct {
	Description string
	// Read bleibt leer bei Schaltern (HasRead=false).
	Read []string
	// Write: was „schreiben“ zusätzlich zu „lesen“ erlaubt.
	Write []string
	// Team beschreibt die Wirkung als Mannschaftsfunktion; leer, wenn der Block
	// nicht mannschaftsfähig ist.
	Team string
}

var explanations = map[Block]Explanation{
	Mitglieder: {
		Description: "Mitgliederdaten des Vereins.",
		Read: []string{
			"Menü „Mitglieder“: vollständige Mitgliederliste mit allen Feldern",
			"Mitglied-Detailseite mit Kontakt- und Verwaltungsdaten",
			"Mitglieder exportieren",
			"Eltern eines Mitglieds sehen",
		},
		Write: []string{
			"Mitglieder anlegen, bearbeiten, Status setzen und löschen",
			"Mitglieder importieren",
			"„Einstellungen“ → Mitglieder: Begrüßungsmail",
			"Mitglied mit einem Nutzerkonto verknüpfen, Kinder-Konto anlegen, Willkommensmail senden",
			"Familien zuordnen und Mitgliedsfotos hochladen",
			"Änderungsanträge zu Mitgliedsdaten annehmen oder ablehnen",
		},
		Team: "Mitgliedersuche beschränkt auf die zugeordneten Kader; keine Detailseite, kein Export.",
	},
	Nutzer: {
		Description: "Nutzerkonten der Plattform.",
		Write: []string{
			"Menü „Nutzerverwaltung“: Nutzerkonten verwalten",
			"Einladungen verschicken",
			"Beitrittsanträge annehmen oder ablehnen",
		},
	},
	Finanzen: {
		Description: "Bankdaten, SEPA und Beiträge.",
		Read: []string{
			"Bankdaten und SEPA-Mandat auf der Mitglied-Detailseite einsehen (mit Tresor-Schlüssel)",
			"Menü „Beitragslauf“ und „Einstellungen“ → Finanzen sehen",
		},
		Write: []string{
			"Bankdaten und SEPA-Mandate von Mitgliedern pflegen",
			"„Einstellungen“ → Finanzen: Vereins- und SEPA-Stammdaten, Beitragssätze",
			"„Einstellungen“ → Finanzen → Tresor einrichten und entsperren",
			"Beitragslauf ausführen und SEPA-Datei erzeugen",
		},
	},
	Vereinsdaten: {
		Description: "Stammdaten des Vereins.",
		Read:        []string{"Saisons lesen (z. B. in Auswahllisten)"},
		Write: []string{
			"Saisons anlegen, ändern und aktivieren",
			"Teams, Stammvereine, Altersklassen-Regeln und Trainingsgruppen-Kategorien pflegen",
			"„Einstellungen“ → Verein: Saisons, Altersklassen, Stammvereine, Veranstaltungsorte und Datenschutzerklärung",
		},
	},
	Spielbetrieb: {
		Description: "Spiele und Hallen.",
		Read: []string{
			"Spiele aller Mannschaften sehen, auch unter „Meine Spiele“",
			"Spielstatistiken aller Staffeln",
			"Hallen lesen",
		},
		Write: []string{
			"Spiele, Turniere und sonstige Termine anlegen, ändern und löschen",
			"Spielnotiz und Treffpunkt setzen",
			"Hallen anlegen und ändern",
		},
		Team: "Gilt nur für die Spiele der zugeordneten Mannschaften.",
	},
	SpielplanImport: {
		Description: "Spielplan aus dem Verband übernehmen.",
		Write: []string{
			"Spielplan aus Handball4All importieren (Vorschau und Übernahme)",
			"BWHV-Staffel-Katalog öffnen und Staffeln abrufen",
		},
	},
	Kader: {
		Description: "Kader und Übungsgruppen.",
		Read: []string{
			"Menüs „Kader“ und „Übungsgruppen“",
			"Kaderlisten, Altersklassen-Regeln und Saisons lesen",
			"Mitglieder für einen Kader suchen",
		},
		Write: []string{
			"Kader und Übungsgruppen anlegen und zusammenstellen",
			"Personen im Kader Mannschaftsfunktionen zuordnen (höchstens mit den eigenen Rechten)",
		},
		Team: "Gilt nur für die zugeordneten Kader.",
	},
	Training: {
		Description: "Trainings, Rückmeldungen und Anwesenheit.",
		Read: []string{
			"Anwesenheits- und Rückmeldestatistik aller Mannschaften",
			"Rückmelde-Tabelle jeder Mannschaft",
			"Trainingstagebücher aller Spieler",
			"Absagegründe in den Anwesenheitslisten",
			"Für andere zu- und absagen, auch nach der Rückmeldefrist",
		},
		Write: []string{
			"Trainings und Trainingsserien anlegen, ändern, absagen und löschen",
			"Anwesenheit bei Trainings und Spielen erfassen",
			"Trainingsnotiz schreiben",
		},
		Team: "Gilt nur für die zugeordneten Kader; dort mit „schreiben“ auch Absagegründe sehen und für Mitglieder zu- und absagen.",
	},
	Dienste: {
		Description: "Dienste an Spieltagen.",
		Read: []string{
			"„Dienste“ ohne Zielgruppenfilter und mit allen Diensten der Saison",
			"„Dienst-Rangliste“ aller Mannschaften",
			"Diensttypen und Dienstplan-Vorlagen lesen",
		},
		Write: []string{
			"Dienste anlegen, ändern, löschen, exportieren und neu erzeugen",
			"Dienste abhaken und Barablöse erfassen",
			"Dienst-Übersicht aller Mannschaften per Mail",
		},
		Team: "Gilt nur für die Dienste der zugeordneten Mannschaften.",
	},
	DiensteVerwaltung: {
		Description: "Regeln und Vorlagen für Dienste.",
		Write: []string{
			"„Einstellungen“ → Dienste: Diensttypen, Dienstplan-Vorlagen und Dienst-Motivation",
			"Dienst-Soll je Saison festlegen",
			"Bewirtung und Heimspieltag-Ausrichter pflegen",
			"Diensteinträge anderer Personen löschen",
		},
	},
	DiensteMassenlauf: {
		Description: "Dienste in großem Umfang neu erzeugen.",
		Write:       []string{"Dienste für viele Spiele auf einmal neu erzeugen (Vorschau und Ausführen)"},
	},
	Spielberichte: {
		Description: "Spielberichte vor der Veröffentlichung.",
		Write: []string{
			"Menü „Berichte prüfen“",
			"Spielberichte freigeben, zurückgeben und auf der Website veröffentlichen",
			"Hinweis bei neu eingereichten Berichten",
		},
	},
	Videos: {
		Description: "Spielvideos.",
		Read:        []string{"Videos aller Mannschaften ansehen"},
		Write:       []string{"Videos hochladen (auch mit dem Encoder-Tool), bearbeiten und löschen"},
		Team:        "Gilt nur für die Videos der zugeordneten Mannschaften.",
	},
	Dokumente: {
		Description: "Dokumentablage.",
		Write:       []string{"Unter „Dokumente“ Ordner auf oberster Ebene anlegen; darunter gelten die Ordnerrechte"},
	},
	Mitteilungen: {
		Description: "Mitteilungen senden und jeden Nutzer anschreiben.",
		Write: []string{
			"„Nachrichten“ → Mitteilung an alle Nutzer, Mitglieder, Spieler, Eltern, Trainer und an jede Mannschaft",
			"Jeden Nutzer im Direktchat finden und anschreiben",
		},
		Team: "Mitteilungen nur an Spieler, Eltern und Trainer der zugeordneten Mannschaften sowie an alle Trainer.",
	},
	ChatGruppen: {
		Description: "Mannschafts-Chats außerhalb der eigenen Teams.",
		Write: []string{
			"„Chat“ → Standardgruppen aller Mannschaften und Übungsgruppen sehen und daraus Gruppen anlegen",
			"Mitglieder dieser Gruppen direkt anschreiben",
		},
	},
	TermineStill: {
		Description: "Termine ohne Benachrichtigung löschen.",
		Write:       []string{"Beim Löschen von Spielen, Trainings und Diensten die Benachrichtigung der Beteiligten abschalten"},
	},
	KontenSchliessen: {
		Description: "Nutzerkonten endgültig schließen und personenbezogene Daten entfernen.",
		Write: []string{
			"„Nutzerverwaltung“ → Konto schließen (nicht umkehrbar): kein Login mehr, Sitzungen, Push und Kalender-Feeds enden",
			"Beim Schließen oder später die Daten des Kontos pseudonymisieren oder anonymisieren",
		},
	},
	Kinderschutz: {
		Description: "Kinderschutz-Nachweise (Ehrenkodex, Selbstverpflichtung, Führungszeugnis, Schulung) der pflichtigen Personen.",
		Read:        []string{"„Kinderschutz“ → Übersicht, welche Nachweise fehlen oder ablaufen, und den Verlauf je Person"},
		Write: []string{
			"Nachweise erfassen und fehlerhafte Einträge löschen",
			"Gültigkeit je Nachweisart einstellen",
		},
	},
	Spielerentwicklung: {
		Description: "Einschätzungen der Spieler in Bewertungsrunden und ihr trainerinternes Entwicklungsprofil.",
		Read: []string{
			"„Mein Team“ → Entwicklung: Bewertungsrunden, die Bewertungen aller Bewertenden und Durchschnitte (vereinsweit auch „Weitere Mannschaften“)",
			"Entwicklungsverlauf, Beobachtungen und Entwicklungsprofil eines Spielers",
		},
		Write: []string{
			"Bewertungsrunden anlegen, abschließen, wieder öffnen und löschen",
			"Spieler selbst bewerten und das Entwicklungsprofil pflegen",
			"Vereinsweit: „Einstellungen“ → Spielerentwicklung, das Kompetenzprofil (bewertete Kompetenzen) pflegen",
		},
		Team: "Gilt nur für die Spieler der zugeordneten Mannschaften; das Kompetenzprofil pflegt nur, wer den Block vereinsweit trägt.",
	},
}

// Explain liefert die Erklärung zu einem Block (leer bei unbekanntem Block).
func Explain(b Block) Explanation {
	return explanations[b]
}
