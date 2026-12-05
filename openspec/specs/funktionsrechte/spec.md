# funktionsrechte Specification

## Purpose
Legt fest, welche Rechte eine Vereinsfunktion verleiht: ein statischer Katalog von Rechte-Blöcken mit den Stufen kein Zugriff, lesen und lesen + schreiben, ein Geltungsbereich pro Funktion und die Auswertung dieser Rechte in Server, Token und Frontend.

## Requirements

### Requirement: Statischer Katalog der Rechte-Blöcke
Das System SHALL genau diese Rechte-Blöcke kennen: `mitglieder`, `nutzer`, `finanzen`, `vereinsdaten`, `spielbetrieb`, `spielplan_import`, `kader`, `training`, `dienste`, `dienste_verwaltung`, `dienste_massenlauf`, `spielberichte`, `videos`, `dokumente`, `mitteilungen`, `chat_gruppen`, `termine_still`, `konten_schliessen`, `kinderschutz`, `spielerentwicklung`. Der Katalog ist im Code definiert und SHALL NOT zur Laufzeit erweitert werden; Zuordnungen zu unbekannten Blöcken SHALL ignoriert werden.

#### Scenario: Unbekannter Block in der Datenbank
- **WHEN** eine Zuordnung einen Block nennt, der nicht im Katalog steht
- **THEN** wird sie bei der Auswertung ignoriert und verleiht kein Recht

#### Scenario: Block ohne Prüfstelle
- **WHEN** ein Katalog-Block an keiner Server-Prüfstelle verwendet wird
- **THEN** schlägt der Architektur-Test fehl

### Requirement: Stufen je Block
Eine Funktion SHALL je Block eine der Stufen kein Zugriff, `read` oder `write` tragen. `write` SHALL `read` einschließen. Blöcke ohne Lesesicht (`nutzer`, `spielplan_import`, `dienste_verwaltung`, `dienste_massenlauf`, `spielberichte`, `dokumente`, `mitteilungen`, `chat_gruppen`, `termine_still`, `konten_schliessen`) SHALL nur kein Zugriff oder `write` annehmen.

#### Scenario: Schreibstufe schließt Lesen ein
- **WHEN** eine Funktion `mitglieder: write` trägt
- **THEN** darf ihr Träger die Mitgliederliste lesen und Mitglieder bearbeiten

#### Scenario: Lesestufe auf schaltbarem Block
- **WHEN** jemand für `spielplan_import` die Stufe `read` speichern will
- **THEN** antwortet der Server mit 400

#### Scenario: Lesestufe auf Chat-Gruppen
- **WHEN** jemand für `chat_gruppen` die Stufe `read` speichern will
- **THEN** antwortet der Server mit 400

#### Scenario: Lesestufe auf Nutzer und Spielberichte
- **WHEN** jemand für `nutzer` oder `spielberichte` die Stufe `read` speichern will
- **THEN** antwortet der Server mit 400

#### Scenario: Lesestufe auf Konten schließen
- **WHEN** jemand für `konten_schliessen` die Stufe `read` speichern will
- **THEN** antwortet der Server mit 400

### Requirement: Effektives Recht ist das Maximum
Das effektive Recht eines Nutzers je Block SHALL das Maximum über alle seine nicht archivierten Funktionen sein. Die System-Rolle `admin` SHALL in jedem Block `write` mit vereinsweitem Geltungsbereich haben.

#### Scenario: Zwei Funktionen
- **WHEN** ein Mitglied eine Funktion mit `kader: read` und eine mit `kader: write` trägt
- **THEN** hat es effektiv `kader: write`

#### Scenario: Archivierte Funktion
- **WHEN** eine Funktion archiviert wird, die einem Mitglied zugewiesen ist
- **THEN** verleiht sie diesem Mitglied keine Rechte mehr

### Requirement: Geltungsbereich pro Funktion
Jede Funktion SHALL entweder vereinsweit oder mannschaftsgebunden sein. Die Rechte einer mannschaftsgebundenen Funktion SHALL nur für Kader gelten, denen das Mitglied in dieser Funktion zugeordnet ist. Für Blöcke ohne Mannschaftsbezug (`nutzer`, `finanzen`, `vereinsdaten`, `spielplan_import`, `dienste_verwaltung`, `dienste_massenlauf`, `spielberichte`, `dokumente`, `chat_gruppen`, `termine_still`, `konten_schliessen`, `kinderschutz`) SHALL eine mannschaftsgebundene Funktion kein Recht verleihen.

#### Scenario: Trainer bearbeitet eigene Mannschaft
- **WHEN** ein Mitglied mit der mannschaftsgebundenen Funktion `trainer` (`spielbetrieb: write`) ein Spiel seiner zugeordneten Mannschaft ändert
- **THEN** antwortet der Server mit Erfolg

#### Scenario: Trainer bearbeitet fremde Mannschaft
- **WHEN** dasselbe Mitglied ein Spiel einer Mannschaft ändert, der es nicht zugeordnet ist
- **THEN** antwortet der Server mit 403 oder 404

#### Scenario: Vereinsweite Funktion
- **WHEN** ein Mitglied mit vereinsweiter Funktion und `spielbetrieb: write` ein Spiel einer beliebigen Mannschaft ändert
- **THEN** antwortet der Server mit Erfolg

#### Scenario: Mannschaftsfunktion ohne Mannschaftsbezug
- **WHEN** eine mannschaftsgebundene Funktion `finanzen: write` trägt
- **THEN** verleiht sie ihren Trägern keinen Zugriff auf Finanzdaten

#### Scenario: Chat-Gruppen an einer Mannschaftsfunktion
- **WHEN** eine mannschaftsgebundene Funktion `chat_gruppen: write` trägt
- **THEN** sehen ihre Träger weiterhin nur die Standardgruppen ihrer eigenen Teams

#### Scenario: Still löschen an einer Mannschaftsfunktion
- **WHEN** eine mannschaftsgebundene Funktion `termine_still: write` trägt und ihr Träger ein Training seiner Mannschaft mit `silent=true` löscht
- **THEN** werden die Beteiligten trotzdem benachrichtigt

#### Scenario: Konten schließen an einer Mannschaftsfunktion
- **WHEN** eine mannschaftsgebundene Funktion `konten_schliessen: write` trägt
- **THEN** dürfen ihre Träger kein Konto schließen

#### Scenario: Kinderschutz an einer Mannschaftsfunktion
- **WHEN** eine mannschaftsgebundene Funktion `kinderschutz: read` trägt
- **THEN** sehen ihre Träger keine Kinderschutz-Nachweise anderer

### Requirement: Server-Prüfung über Blöcke
Zugriffsprüfungen auf Vereinsfunktionen SHALL ausschließlich über Rechte-Blöcke erfolgen. Handler, Router und Policy SHALL NOT Funktionsnamen prüfen; ausgenommen sind Seed, Tests und die Eigenschaft „zählt als Spieler“.

#### Scenario: Funktionsname im Handler
- **WHEN** Produktivcode unter `internal/` einen Funktionsnamen wie `"vorstand"` als Zugriffsprüfung verwendet
- **THEN** schlägt der Architektur-Test fehl

### Requirement: Effektive Rechte im Token
Login und Token-Refresh SHALL die effektiven Stufen je Block, die Schlüssel der Funktionen und die Kader der mannschaftsgebundenen Funktionen in den Access-Token schreiben. Ändern sich Funktionen, Zuordnungen oder Rechte, SHALL der Server das Event `permissions-changed` an betroffene Sitzungen senden, und das Frontend SHALL daraufhin einen neuen Token holen.

#### Scenario: Recht wird entzogen
- **WHEN** der Admin einer Funktion `mitglieder` entzieht, während ein Träger angemeldet ist
- **THEN** holt dessen Frontend einen neuen Token, und der nächste Zugriff auf die Mitgliederverwaltung wird abgewiesen

#### Scenario: Keine aktive Sitzung
- **WHEN** ein betroffener Nutzer nicht verbunden ist
- **THEN** gilt die Änderung spätestens mit dem nächsten Token-Refresh

### Requirement: Frontend nutzt nur Capabilities
Das Frontend SHALL Sichtbarkeit und Aktionen ausschließlich über die von `GET /api/me` gelieferten Capabilities und Navigationseinträge steuern, die aus den effektiven Rechten abgeleitet werden. Es SHALL NOT Funktionsnamen prüfen.

#### Scenario: Neue Funktion mit Mitgliederrecht
- **WHEN** ein Mitglied nur die neu angelegte Funktion „Jugendleitung“ mit `mitglieder: read` trägt
- **THEN** sieht es den Navigationseintrag „Mitglieder“, aber keine Bearbeiten-Aktion

### Requirement: Fachliche Empfänger aus Blöcken
Empfänger fachlicher Meldungen SHALL aus effektiven Rechten statt aus Funktionsnamen bestimmt werden: Spielbericht-Freigeber sind Nutzer mit `spielberichte: write`, Erinnerungen an offene Dienste gehen an Nutzer mit vereinsweitem `dienste: write`.

#### Scenario: Neue Freigabe-Funktion
- **WHEN** der Admin einer neuen Funktion „Presse“ `spielberichte: write` gibt und sie einem Mitglied zuweist
- **THEN** erhält dieses Mitglied Erinnerungen an wartende Spielberichte

### Requirement: Seed bildet das heutige Verhalten ab
Die Migration SHALL die Funktionen `spieler`, `trainer`, `sportliche_leitung`, `vorstand`, `vorstand_beisitzer`, `kassierer` und `medien` nach Seed S1 (`seed-mapping.md`) anlegen, sodass jede Persona der Berechtigungsmatrix dieselben Routen erreicht wie vor der Migration. Ausgenommen sind die beschlossenen Abweichungen Δ3–Δ5 und Δ9, Δ11, Δ12 aus `seed-mapping.md`; jede dadurch geänderte Matrix-Erwartung SHALL im Test die Δ-Nummer nennen.

#### Scenario: Matrix nach Migration
- **WHEN** die Tier- und die Objektrechte-Matrix nach der Migration laufen
- **THEN** sind sie grün, und jede gegenüber vorher geänderte Erwartung ist einer beschlossenen Abweichung zugeordnet

#### Scenario: Trainer bleibt mannschaftsgebunden
- **WHEN** nach der Migration ein Trainer die Anwesenheit einer fremden Mannschaft abruft
- **THEN** antwortet der Server wie vor der Migration mit 403 oder 404

#### Scenario: Trainer legt Halle an
- **WHEN** ein Trainer nach der Umstellung eine Halle anlegt
- **THEN** antwortet der Server wie vor der Migration mit Erfolg (Δ2, `spielbetrieb: write`)

#### Scenario: Sportliche Leitung ohne Mitgliederrecht
- **WHEN** die sportliche Leitung `GET /api/members/{id}` aufruft
- **THEN** antwortet der Server wie vor der Migration mit 403, während `GET /api/members` ungekürzte Einträge liefert

### Requirement: Für andere antworten nur im eigenen Kader

Das System SHALL `POST /api/games/{id}/respond` und `POST /api/training-sessions/{id}/respond` mit fremder `member_id` nur annehmen bei vereinsweitem `training: read` (Seed: Vorstand, sportliche Leitung), als Elternteil des Mitglieds oder mit einer getragenen Mannschaftsfunktion mit `training: write` in einem Kader des Termins, dem das Mitglied angehört (seed-mapping.md Δ18).

#### Scenario: Trainer einer anderen Mannschaft
- **WHEN** ein Trainer von Kader A für ein Mitglied von Kader B auf einen Termin von Kader B antwortet
- **THEN** antwortet das System mit HTTP 403 und schreibt keine Rückmeldung

#### Scenario: Trainer der eigenen Mannschaft
- **WHEN** ein Trainer von Kader A für ein Mitglied von Kader A auf einen Termin von Kader A antwortet
- **THEN** speichert das System die Rückmeldung (HTTP 204)

#### Scenario: Vorstand vereinsweit
- **WHEN** ein Vorstand für ein Mitglied eines beliebigen Kaders auf dessen Termin antwortet
- **THEN** speichert das System die Rückmeldung (HTTP 204)

### Requirement: Spiel-Teilnehmer aller Teams nur für den Stab des Spiels

Das System SHALL in `GET /api/games/{id}/participants` den Team-Filter bei Spielen mit mehreren Teams nur aufheben bei vereinsweitem `training: read` oder `training: read` über eine Mannschaftsfunktion in einem Kader des Spiels (seed-mapping.md Δ18).

#### Scenario: Trainer eines beteiligten Teams
- **WHEN** der Trainer eines der Teams die Teilnehmer eines Spiels mit zwei Teams abruft
- **THEN** enthält die Antwort die Teilnehmer beider Teams und keine `hidden_team_ids`

### Requirement: Rückmelde-Matrix nur der eigenen Mannschaft

Das System SHALL `GET /api/teams/{id}/rsvp-matrix` nur bei vereinsweitem `training: read` (Seed: Vorstand, sportliche Leitung) oder Zugehörigkeit zur Mannschaft (Kader, erweiterter Kader, Stab, Eltern eines Kaderkinds) beantworten, sonst mit HTTP 403 (seed-mapping.md Δ19).

#### Scenario: Trainer einer anderen Mannschaft
- **WHEN** ein Trainer von Mannschaft A die Matrix von Mannschaft B abruft
- **THEN** antwortet das System mit HTTP 403

#### Scenario: Sportliche Leitung
- **WHEN** die sportliche Leitung die Matrix einer beliebigen Mannschaft abruft
- **THEN** antwortet das System mit HTTP 200

### Requirement: Mitteilungen und Chat-Gruppen sind getrennte Rechte
Der Block `mitteilungen` SHALL das Senden von Mitteilungen und, vereinsweit vergeben, das Finden und Anschreiben jedes Nutzers verleihen, nicht aber die Sicht auf fremde Mannschafts- und Übungsgruppen-Chats. Diese Sicht SHALL allein der Block `chat_gruppen` verleihen.

#### Scenario: Nur Mitteilungen
- **WHEN** ein Mitglied eine vereinsweite Funktion mit `mitteilungen: write` und ohne `chat_gruppen` trägt
- **THEN** darf es an „Alle Nutzer“ senden und jeden Nutzer anschreiben, sieht aber nur die Standardgruppen seiner eigenen Teams

#### Scenario: Nur Chat-Gruppen
- **WHEN** ein Mitglied eine vereinsweite Funktion mit `chat_gruppen: write` und ohne `mitteilungen` trägt
- **THEN** sieht es die Standardgruppen aller Teams der aktiven Saison, bekommt aber keine Ziele für Mitteilungen angeboten

### Requirement: Migration erhält das bisherige Verhalten
Die Migration SHALL jeder Funktion, die vereinsweit `mitteilungen: write` trägt, zusätzlich `chat_gruppen: write` geben. Mannschaftsgebundene Funktionen SHALL dabei unverändert bleiben.

#### Scenario: Vorstand nach der Migration
- **WHEN** nach der Migration ein Mitglied mit der Funktion `vorstand` `GET /api/chat/team-groups` aufruft
- **THEN** enthält die Antwort wie vorher alle Teams und Übungsgruppen der aktiven Saison

#### Scenario: Trainer nach der Migration
- **WHEN** die Migration läuft
- **THEN** erhält die mannschaftsgebundene Funktion `trainer` kein `chat_gruppen`

### Requirement: Bereinigung wirkungsloser Rechte
Die Migration SHALL `read`-Zeilen der Blöcke `nutzer` und `spielberichte` sowie `termine_still`-Zeilen an mannschaftsgebundenen Funktionen löschen. Andere Zeilen SHALL unverändert bleiben.

#### Scenario: Wirkungslose Lesestufe
- **WHEN** vor der Migration eine Funktion `spielberichte: read` trägt
- **THEN** trägt sie danach keinen Eintrag für `spielberichte`, und ihre übrigen Stufen sind unverändert

#### Scenario: Vorstand behält Still löschen
- **WHEN** die Migration läuft
- **THEN** trägt die vereinsweite Funktion `vorstand` weiterhin `termine_still: write`

### Requirement: Block Konten schließen ist sensibel
Der Block `konten_schliessen` SHALL ein Schalter ohne Lesestufe sein, dessen Stufe `write` das Schließen und die Datenreduktion von Nutzerkonten verleiht. Nur die System-Rolle `admin` SHALL ihn einer Funktion geben oder entziehen.

#### Scenario: Pflegefunktion vergibt den Block
- **WHEN** ein Nutzer ohne System-Rolle `admin`, aber mit der Pflegefunktion, einer Funktion `konten_schliessen: write` geben will
- **THEN** antwortet der Server mit 403 und die Funktion bleibt unverändert

#### Scenario: Admin vergibt den Block
- **WHEN** ein Admin einer vereinsweiten Funktion `konten_schliessen: write` gibt
- **THEN** dürfen deren Träger nach dem nächsten Token Konten schließen

### Requirement: Seed des Blocks Konten schließen
Die Migration SHALL jeder vereinsweiten, nicht archivierten Funktion, die `nutzer: write` trägt, zusätzlich `konten_schliessen: write` geben. Andere Funktionen SHALL unverändert bleiben. Ein vorhandener Eintrag für `konten_schliessen` SHALL nicht überschrieben werden.

#### Scenario: Funktion mit Nutzerverwaltung
- **WHEN** eine vereinsweite Funktion vor der Migration `nutzer: write` trägt
- **THEN** trägt sie danach auch `konten_schliessen: write`

#### Scenario: Funktion ohne Nutzerverwaltung
- **WHEN** eine Funktion vor der Migration kein `nutzer: write` trägt
- **THEN** bekommt sie keinen Eintrag für `konten_schliessen`

### Requirement: Block Kinderschutz ist sensibel
Der Block `kinderschutz` SHALL die Stufen `read` (Übersicht und Nachweise anderer lesen) und `write` (Nachweise erfassen, korrigieren, Gültigkeiten einstellen) kennen. Er SHALL ab `read` sensibel sein: Nur die System-Rolle `admin` SHALL ihn einer Funktion geben oder entziehen.

#### Scenario: Pflegefunktion vergibt Lesestufe
- **WHEN** ein Nutzer ohne System-Rolle `admin`, aber mit der Pflegefunktion, einer Funktion `kinderschutz: read` geben will
- **THEN** antwortet der Server mit 403 und die Funktion bleibt unverändert

#### Scenario: Admin vergibt den Block
- **WHEN** ein Admin einer vereinsweiten Funktion `kinderschutz: read` gibt
- **THEN** sehen deren Träger nach dem nächsten Token die Kinderschutz-Übersicht

### Requirement: Seed des Blocks Kinderschutz
Die Migration SHALL jeder vereinsweiten Funktion, die `mitglieder: write` trägt, zusätzlich `kinderschutz: write` geben. Andere Funktionen SHALL unverändert bleiben. Ein vorhandener Eintrag für `kinderschutz` SHALL nicht überschrieben werden.

#### Scenario: Funktion mit Mitgliederpflege
- **WHEN** eine vereinsweite Funktion vor der Migration `mitglieder: write` trägt
- **THEN** trägt sie danach auch `kinderschutz: write`

#### Scenario: Funktion mit Mitglieder-Lesestufe
- **WHEN** eine Funktion vor der Migration nur `mitglieder: read` trägt
- **THEN** bekommt sie keinen Eintrag für `kinderschutz`

### Requirement: Block Spielerentwicklung ist mannschaftsfähig und sensibel
Der Block `spielerentwicklung` SHALL die Stufen `read` (Runden, Bewertungen, Entwicklungsverlauf und Entwicklungsprofil lesen) und `write` (Runden anlegen, abschließen, wieder öffnen und löschen, selbst bewerten, Entwicklungsprofil pflegen) kennen. Eine mannschaftsgebundene Funktion SHALL das Recht nur für die Kader verleihen, denen ihr Träger in dieser Funktion zugeordnet ist; vereinsweit gilt es für alle Kader. Das Kompetenzprofil des Vereins SHALL nur pflegen, wer `spielerentwicklung: write` vereinsweit trägt. Der Block SHALL ab `read` sensibel sein: Nur die System-Rolle `admin` SHALL ihn einer Funktion geben oder entziehen.

#### Scenario: Trainer liest fremden Kader
- **WHEN** ein Mitglied mit der mannschaftsgebundenen Funktion `trainer` und `spielerentwicklung: write` die Runden eines Kaders abruft, dem es nicht zugeordnet ist
- **THEN** antwortet der Server mit 404

#### Scenario: Trainer pflegt Kompetenzen
- **WHEN** ein Mitglied mit `spielerentwicklung: write` nur im Kader eine Kompetenz anlegen will
- **THEN** antwortet der Server mit 403

#### Scenario: Pflegefunktion vergibt Lesestufe
- **WHEN** ein Nutzer ohne System-Rolle `admin`, aber mit der Pflegefunktion, einer Funktion `spielerentwicklung: read` geben will
- **THEN** antwortet der Server mit 403 und die Funktion bleibt unverändert

### Requirement: Seed des Blocks Spielerentwicklung
Die Migration SHALL jeder Funktion, die `training: write` trägt, zusätzlich `spielerentwicklung: write` geben; der Geltungsbereich folgt der Funktion. Andere Funktionen SHALL unverändert bleiben. Ein vorhandener Eintrag für `spielerentwicklung` SHALL nicht überschrieben werden.

#### Scenario: Funktion mit Trainingsrecht
- **WHEN** eine Funktion vor der Migration `training: write` trägt
- **THEN** trägt sie danach auch `spielerentwicklung: write`

#### Scenario: Funktion mit Trainings-Lesestufe
- **WHEN** eine Funktion vor der Migration nur `training: read` trägt
- **THEN** bekommt sie keinen Eintrag für `spielerentwicklung`
