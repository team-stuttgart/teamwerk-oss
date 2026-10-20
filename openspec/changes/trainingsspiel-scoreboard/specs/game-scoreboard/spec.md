# Spec Delta

## Purpose

Eine optionale Anzeigetafel für Trainingsspiele, die der Zeitnehmer-Dienst bedient und alle anderen live mitlesen, weil es für Trainingsspiele keinen BWHV-Spielbericht gibt.

## ADDED Requirements

### Requirement: Anzeigetafel nur an Trainingsspielen

Das System SHALL eine Anzeigetafel ausschließlich für Spiele mit `is_training = 1` anbieten. Für jedes andere Spiel MUST jede Scoreboard-Route mit 404 antworten. Die Tafel ist optional: ein Trainingsspiel ohne Tafel bleibt gültig.

#### Scenario: Tafel an normalem Spiel
- **WHEN** ein Nutzer `GET /api/games/{id}/scoreboard` für ein Spiel mit `is_training = 0` aufruft
- **THEN** antwortet das System mit 404

#### Scenario: Tafel an Trainingsspiel anlegen
- **WHEN** ein berechtigter Bediener die Tafel eines Trainingsspiels zum ersten Mal einrichtet
- **THEN** legt das System sie mit den Mannschaften aus dem Termin (eigene Mannschaft, Gegnername) und der gewählten Abschnittsliste an

### Requirement: Spielabschnitte frei konfigurierbar

Das System SHALL je Tafel eine geordnete, beliebig lange Liste von Spielabschnitten mit Name und Dauer in Minuten speichern. Die Dauer darf leer sein (Abschnitt ohne Uhr). Die Oberfläche SHALL Vorlagen (2 Halbzeiten, 3 Drittel, 4 Viertel, Frei) anbieten, die danach beliebig änderbar sind. Die Liste ist nach Spielbeginn änderbar, solange die Tafel nicht abgeschlossen ist.

#### Scenario: Abschnitte aus Vorlage
- **WHEN** der Bediener die Vorlage „3 Drittel“ wählt
- **THEN** enthält die Tafel drei Abschnitte „Drittel 1“ bis „Drittel 3“ mit je 20 Minuten

#### Scenario: Abschnitt hinzufügen
- **WHEN** der Bediener einen vierten Abschnitt mit Name und Dauer hinzufügt
- **THEN** zeigt die Tafel vier Abschnitte in dieser Reihenfolge

#### Scenario: Ungültige Dauer
- **WHEN** der Bediener eine negative oder nicht ganzzahlige Dauer sendet
- **THEN** antwortet das System mit 400 und ändert nichts

### Requirement: Mannschaften vorbelegt und änderbar

Das System SHALL Heim- und Gastname aus dem Termin vorbelegen und während des Spiels änderbar halten.

#### Scenario: Vorbelegung
- **WHEN** die Tafel eines Heimspiels gegen „Auswahl A-Jugend“ angelegt wird
- **THEN** sind Heim- und Gastname aus Mannschaft und Gegner des Termins gesetzt

#### Scenario: Umbenennen
- **WHEN** der Bediener den Gastnamen ändert
- **THEN** zeigen alle Sichten den neuen Namen

### Requirement: Ereignisse erfassen und zurücknehmen

Das System SHALL je Seite und Abschnitt mit Spielzeit diese Ereignisarten speichern: Tor, 7m getroffen, 7m nicht getroffen, Gelbe Karte, 2-Minuten-Strafe, Rote Karte, Blaue Karte und Timeout. Der Stand einer Seite ergibt sich aus der Summe der nicht zurückgenommenen Ereignisse „Tor“ und „7m getroffen“; „7m nicht getroffen“, Karten, Strafen und Timeouts verändern den Stand nicht. Die Tafel SHALL je Seite die 7m-Bilanz (getroffen/Versuche) und die Zahl der Gelben Karten, 2-Minuten-Strafen, Roten und Blauen Karten zeigen. Der Bediener SHALL das jüngste Ereignis zurücknehmen können; ein zurückgenommenes Ereignis zählt nirgends mehr. Das System MUST keine Disqualifikationsregeln automatisch anwenden (zum Beispiel dritte 2-Minuten-Strafe); es erfasst nur.

#### Scenario: Tor erfassen
- **WHEN** der Bediener ein Tor für die Heimseite erfasst
- **THEN** erhöht sich der Stand der Heimseite um 1 und das Ereignis erscheint im Verlauf

#### Scenario: 7m getroffen
- **WHEN** der Bediener „7m getroffen“ für die Heimseite erfasst
- **THEN** erhöht sich der Stand der Heimseite um 1
- **AND** die 7m-Bilanz der Heimseite steigt bei getroffen und Versuchen um 1

#### Scenario: 7m nicht getroffen
- **WHEN** der Bediener „7m nicht getroffen“ für die Gastseite erfasst
- **THEN** bleibt der Stand unverändert
- **AND** die 7m-Bilanz der Gastseite steigt nur bei den Versuchen um 1

#### Scenario: Karten und Strafen
- **WHEN** der Bediener Gelb, 2 Minuten, Rot und Blau für die Heimseite erfasst
- **THEN** zeigt die Tafel je Art den Zähler 1 für die Heimseite und lässt den Stand unverändert

#### Scenario: Rückgängig
- **WHEN** der Bediener das jüngste Ereignis, egal welcher Art, zurücknimmt
- **THEN** sind Stand und Zähler wieder auf dem Wert vor diesem Ereignis

#### Scenario: Ungültige Seite oder Art
- **WHEN** ein Ereignis mit unbekannter Seite oder unbekannter Art gesendet wird
- **THEN** antwortet das System mit 400 und ändert nichts

### Requirement: Bedienrecht über den Zeitnehmer-Dienst

Das System SHALL das Bedienen (Einrichten, Ereignisse, Abschnitte, Namen) erlauben, wenn der Nutzer für genau dieses Spiel eine Dienst-Zuweisung auf einen Diensttyp mit `grants_scoreboard = 1` hat, sofern die Zuweisung `assigned` oder `fulfilled` ist; eine durch Geld abgelöste Zuweisung (`cash_substitute`) zählt nicht. Zusätzlich SHALL das Bedienen jeder Nutzer mit dem Recht erlauben, Spiele zu schreiben (vereinsweit oder als Trainer des beteiligten Kaders), sowie admin. Das System MUST das Recht am Merkmal des Diensttyps prüfen, nie am Namen „Zeitnehmer“. Der Diensttyp-Pflegeschalter `grants_scoreboard` SHALL in der Diensttyp-Verwaltung setzbar sein.

#### Scenario: Zeitnehmer bedient
- **WHEN** ein Nutzer mit Dienst „Zeitnehmer“ (`grants_scoreboard = 1`) an Spiel 5 ein Tor erfasst
- **THEN** antwortet das System mit Erfolg

#### Scenario: Dienst an anderem Spiel
- **WHEN** derselbe Nutzer an Spiel 6 ein Tor erfasst, an dem er keinen solchen Dienst hat
- **THEN** antwortet das System mit 403 oder 404

#### Scenario: Trainer ohne Dienst
- **WHEN** der Trainer des Kaders ein Tor erfasst, ohne einen Dienst zu haben
- **THEN** antwortet das System mit Erfolg

#### Scenario: Normales Mitglied
- **WHEN** ein Mitglied ohne Dienst und ohne Spielerecht ein Tor erfasst
- **THEN** antwortet das System mit 403 oder 404 und ändert nichts

### Requirement: Genau ein Bediener

Das System SHALL je Tafel höchstens einen aktiven Bediener zulassen. Schreibende Routen von anderen Nutzern MUST mit 409 abgelehnt werden. Ein anderer Berechtigter SHALL die Bedienung explizit übernehmen können (Übernahme), wonach der bisherige Bediener beim nächsten Schreiben 409 erhält. Die Sperre SHALL nach Inaktivität von höchstens 10 Minuten ohne Aktion ablaufen.

#### Scenario: Zweiter Bediener
- **WHEN** Nutzer B schreibt, während Nutzer A die Sperre hält
- **THEN** antwortet das System mit 409 und ändert nichts

#### Scenario: Übernahme
- **WHEN** Nutzer B die Bedienung übernimmt
- **THEN** ist B Bediener und A erhält beim nächsten Schreiben 409

#### Scenario: Sperre läuft ab
- **WHEN** der Bediener 10 Minuten lang nichts sendet
- **THEN** kann ein anderer Berechtigter ohne Übernahme-Bestätigung schreiben

### Requirement: Lesesicht für alle mit Zugriff aufs Spiel

Das System SHALL jedem Nutzer, der das Spiel sehen darf, den aktuellen Stand lesend liefern (Namen, Stand, Abschnitt, Spielzeit, Abschnittsstände, Verlauf, Bediener). Die Termin-Detailseite des Trainingsspiels SHALL die Tafel an der Stelle zeigen, an der bei Verbandsspielen der Spielbericht steht, und den Hinweis auf einen fehlenden Verbandsbericht dort nicht zeigen. Jede Änderung der Tafel MUST per SSE-Ereignis an die Oberflächen gehen, die sich ohne Neuladen aktualisieren.

#### Scenario: Lesen ohne Bedienrecht
- **WHEN** ein Mitglied ohne Bedienrecht die Detailseite eines laufenden Trainingsspiels öffnet
- **THEN** sieht es den aktuellen Stand und keine Bedienelemente

#### Scenario: Live-Aktualisierung
- **WHEN** der Bediener ein Tor erfasst
- **THEN** zeigt eine offene Lesesicht den neuen Stand ohne Neuladen

#### Scenario: Fremdes Spiel
- **WHEN** ein Nutzer ohne Zugriff aufs Spiel die Tafel liest
- **THEN** antwortet das System mit 404

### Requirement: Abschluss am Tagesende

Das System SHALL die Tafel ab dem Tag nach `games.date` als abgeschlossen behandeln: Alle schreibenden Routen MUST dann mit 409 antworten, auch für admin. Die Lesesicht zeigt den Endstand. Ein manuelles Beenden ist nicht erforderlich. Maßgeblich ist die Serverzeit in der Zeitzone des Vereins.

#### Scenario: Schreiben am Spieltag
- **WHEN** der Bediener am Spieltag ein Tor erfasst
- **THEN** antwortet das System mit Erfolg

#### Scenario: Schreiben am Folgetag
- **WHEN** der Bediener am Tag nach dem Spiel ein Tor erfasst
- **THEN** antwortet das System mit 409 und ändert nichts

#### Scenario: Endstand sichtbar
- **WHEN** ein Mitglied das Spiel am Folgetag öffnet
- **THEN** sieht es den Endstand mit Abschnittsständen und Verlauf

### Requirement: Kein Push und keine Chat-Meldung

Das System SHALL den Spielstand und den Endstand weder per Push noch im Chat verbreiten.

#### Scenario: Tor ohne Benachrichtigung
- **WHEN** ein Tor erfasst wird
- **THEN** entsteht kein Event-Log-Eintrag und keine Push-Nachricht
