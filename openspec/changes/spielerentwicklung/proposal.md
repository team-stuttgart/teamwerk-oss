# Proposal: Spielerentwicklung

## Why

Trainerteams dokumentieren die Entwicklung ihrer Spieler heute außerhalb von TeamWERK. Vorbild ist ein separates „Coachboard“ (Einzel-HTML mit Firebase): Bewertungsrunden, in denen jeder Trainer jeden Spieler auf einer Skala 1–10 je Kompetenz einschätzt, dazu ein Entwicklungsverlauf und ein trainerinternes Spielerprofil. Dort sind die Kompetenzen und die Trainernamen fest einprogrammiert. Kader, Trainerstab, Rechte und Spielstatistik kennt TeamWERK bereits. Es fehlt eine Stelle für die Einschätzungen selbst, mit einem Kompetenzprofil, das der Verein selbst festlegt.

## What Changes

- **Vereinsweites Kompetenzprofil, konfigurierbar:** Eine Liste von Kompetenzen (Bezeichnung, optionale Beschreibung, Reihenfolge) pflegt, wer `spielerentwicklung: write` vereinsweit trägt. Kompetenzen lassen sich anlegen, umbenennen, umsortieren und archivieren. Löschen geht nur, solange noch keine Bewertung auf sie verweist. Die Migration legt sieben Startkompetenzen an (Passqualität, Wurftechnik, 1-gegen-1, Entscheidungsverhalten, Abwehrverhalten, Schnelligkeit, Teamverhalten), die der Verein frei ändern kann.
- **Bewertungsrunden je Kader:** Der Stab eines Kaders (mit `spielerentwicklung: write` im Kader) legt Runden an (Titel, Datum), schließt sie ab und öffnet sie wieder. Eine Runde friert beim Anlegen die aktiven Kompetenzen ein, damit spätere Änderungen am Profil alte Runden nicht verschieben. Bewertet werden die Spieler aus Stamm- und erweitertem Kader.
- **Bewertung je Trainer:** Jeder Bewertende füllt in einer offenen Runde je Spieler seine eigene Spalte aus: Werte 1–10 je Kompetenz (einzelne dürfen leer bleiben), dazu eine Beobachtung und das nächste Trainingsziel. Alle Leseberechtigten sehen die Spalten aller Bewertenden und den Durchschnitt je Kompetenz. Die Bewertenden kommen aus den Konten, nicht aus fest eingetragenen Namen. Eine abgeschlossene Runde ist schreibgeschützt.
- **Entwicklung eines Spielers:** Verlauf des Durchschnitts über alle Runden (saisonübergreifend), filterbar nach Bewertendem, Vergleich der Bewertenden (Anzahl, Durchschnitt), Kompetenzprofil der letzten abgeschlossenen Runde und die dokumentierten Beobachtungen.
- **Trainerinternes Entwicklungsprofil je Spieler:** bis zu drei Positionen (feste Handball-Positionen), Wurfhand, Stärken, Entwicklungsfelder, aktuelles Entwicklungsziel.
- **Neuer Rechte-Block `spielerentwicklung`** (`read`/`write`, mannschaftsfähig, sensibel ab `read`: nur die System-Rolle `admin` gibt oder entzieht ihn). Wer was sieht, stellt der Verein wie immer über die Vereinsfunktionen ein. Die Migration gibt `spielerentwicklung: write` jeder Funktion, die `training: write` trägt, im selben Geltungsbereich (Seed: `trainer` im Kader, `sportliche_leitung` vereinsweit).
- **Neue Seite `/spielerentwicklung`** mit Kaderwahl, Runden, Bewertungsmatrix, Spielerentwicklung und (für Pfleger) der Kompetenzliste.

Bewusst **nicht** übernommen, weil TeamWERK es schon hat oder es zum Prototyp gehörte: Spielstatistik und Handball4all-Abgleich (vorhanden über `bwhv-spielberichte`/`spieler-saisonstatistik`), Spielerverwaltung, CSV- und JSON-Import, Demodaten, eigene Anmeldung.

Nicht Teil dieses Changes: Freigabe von Ergebnissen an Spieler oder Eltern (ergibt sich bei Bedarf über den Block an einer Funktion), Übungsgruppen (`kind='practice'`), mehrere Kompetenzprofile (etwa eigene für Torhüter), einstellbare Skala, Benachrichtigungen, Export, automatische Löschfristen.

## Capabilities

### New Capabilities
- `spielerentwicklung`: Kompetenzprofil des Vereins, Bewertungsrunden je Kader, Bewertung je Bewertendem, Entwicklungsverlauf und trainerinternes Entwicklungsprofil eines Spielers samt Zugriffsregeln.

### Modified Capabilities
- `funktionsrechte`: Der Katalog bekommt den Block `spielerentwicklung` (mit Lesestufe, mannschaftsfähig, sensibel ab `read`), dazu der Seed aus `training: write`.

## Impact

- **DB:** Migration `099_spielerentwicklung`: Tabellen `competencies`, `development_rounds`, `development_round_competencies`, `development_assessments`, `development_scores`, `player_development_profiles`; Startkompetenzen; Seed des Blocks.
- **Backend:** neues Domänen-Package `internal/development` (Handler, Zugriff, Aggregation), Klassifizierung im Arch-Test, `internal/rights/catalog.go` und `seed.go`, `internal/policy` (Capabilities, Nav-Eintrag), `internal/app/router.go`, `cmd/teamwerk/main.go`, Tier- und Objektrechte-Matrix, Broadcast `player-development`.
- **Frontend:** neue Seiten `SpielerentwicklungPage.tsx` und `SpielerEntwicklungDetailPage.tsx` (lazy), Nav-Eintrag, Personas-Daten.
- **Datenschutz:** Einschätzungen über meist minderjährige Spieler. Lesen nur mit dem Block im passenden Kader oder vereinsweit; der Block ist sensibel, nur ein Admin vergibt ihn.
- **Ressourcen:** keine neuen Bibliotheken oder Dienste; das Diagramm ist ein schlichtes SVG.

## Test-Anforderungen

| Route | Testname | Erwartet |
|---|---|---|
| `GET /api/competencies` | `TestCompetencies_List_Ok`, `_OhneRecht_403` | 200 mit Seed-Liste; 403 ohne Block |
| `POST /api/competencies` | `TestCompetencies_Create_Ok`, `_LeereBezeichnung_400`, `_KaderRecht_403` | 201; 400; 403 für Trainer mit Recht nur im Kader |
| `PUT /api/competencies/{id}` | `TestCompetencies_Update_Archiv`, `_Unbekannt_404` | 204 (archiviert); 404 |
| `PUT /api/competencies/order` | `TestCompetencies_Order_Ok`, `_FremdeID_400` | 204; 400 |
| `DELETE /api/competencies/{id}` | `TestCompetencies_Delete_Unbenutzt`, `_Benutzt_409` | 204; 409 |
| `GET /api/player-development/kader` | `TestDevKader_NurEigeneKader`, `_Vereinsweit_Alle` | 200, gefilterte Liste |
| `GET/POST /api/kader/{id}/development-rounds` | `TestRounds_Create_FriertKompetenzenEin`, `_FremderKader_404`, `_Uebungsgruppe_409` | 201; 404; 409 |
| `GET/PUT/DELETE /api/development-rounds/{id}` | `TestRounds_Close_Reopen`, `_FremdeRunde_404`, `_NurLesen_403` | 204; 404; 403 |
| `GET /api/development-rounds/{id}/players/{memberId}` | `TestAssessment_AlleSpalten`, `_SpielerNichtImKader_404` | 200; 404 |
| `PUT /api/development-rounds/{id}/players/{memberId}/assessment` | `TestAssessment_EigeneSpalte`, `_WertAusserhalb_400`, `_FremdeKompetenz_400`, `_RundeGeschlossen_409` | 204; 400; 400; 409 |
| `GET /api/members/{id}/development` | `TestMemberDev_Verlauf`, `_FilterBewertender`, `_FremdesMitglied_404` | 200; 200; 404 |
| `PUT /api/members/{id}/development-profile` | `TestDevProfile_Save`, `_UnbekanntePosition_400`, `_NurLesen_403` | 204; 400; 403 |

**Garantierte Invarianten:** Ein Bewertender ändert nie die Werte eines anderen. Eine abgeschlossene Runde ändert sich nur durch Wiederöffnen. Archivieren oder Umbenennen einer Kompetenz verschiebt keine vorhandene Runde. Ohne Block im Kader des Spielers (oder vereinsweit) ist keine Einschätzung lesbar, und ein fremdes Objekt antwortet mit 404.
