## MODIFIED Requirements

### Requirement: Poll des Staffel-Spielplans in abgeleiteten Zeitfenstern

Das System SHALL je Staffel, die einem Kader der aktiven Saison zugeordnet ist, den
Spielplan über die öffentliche Handball4All-JSON-Schnittstelle abrufen
(`cmd=ps`, mit `og`, optional `o`, `p`, `cl`, `ca=1`) und Spielplan, Ergebnisse und
Tabellenstand speichern.

Das System SHALL eine Staffel im Berichts-Fenster abfragen und KEIN eigenes Fenster für
Endstände führen (die Schnittstelle liefert den Stand schon während der Partie):

- **Berichts-Fenster:** Die Staffel hat am laufenden Tag mindestens eine Begegnung, der
  früheste Anwurf dieses Tages liegt mindestens zwei Stunden zurück, und mindestens eine
  Begegnung des Tages trägt noch keinen Spielbericht-Verweis (`sGID`). Die
  Abfragekadenz SHALL 15 Minuten betragen.

Das System SHALL die Poll-Fähigkeit ausschließlich aus den gespeicherten Begegnungen
ableiten und KEIN eigenes Zustandsfeld dafür führen.

Das System SHALL zusätzlich einmal täglich Katalog und Spielplan aller zugeordneten
Staffeln unabhängig von Spieltagen aktualisieren.

#### Scenario: Staffel vor Anwurf plus zwei Stunden wird nicht abgefragt
- **WHEN** eine Staffel heute nur eine fremde Begegnung mit Anwurf 16:00 hat und es 17:30 Uhr ist
- **THEN** erfolgt kein Abruf für diese Staffel

#### Scenario: Eigene Begegnung eine Stunde nach Anwurf wird nicht abgefragt
- **WHEN** eine eigene Begegnung um 16:00 angepfiffen wurde, es 17:05 Uhr ist und sie noch keinen `sGID` trägt
- **THEN** erfolgt kein Abruf für diese Staffel

#### Scenario: Kadenz im Berichts-Fenster
- **WHEN** die Staffel um 18:05 Uhr abgefragt wurde und es 18:11 Uhr ist
- **THEN** erfolgt kein weiterer Abruf vor Ablauf von 15 Minuten

#### Scenario: Staffel mit offenen Berichten wird abgefragt
- **WHEN** der früheste heutige Anwurf mehr als zwei Stunden zurückliegt und mindestens eine heutige Begegnung kein `sGID` trägt
- **THEN** wird der Spielplan dieser Staffel abgerufen und gespeichert

#### Scenario: Vollständig versorgter Spieltag beendet den Poll
- **WHEN** jede heutige Begegnung einer Staffel ein `sGID` und jede eigene einen Endstand trägt
- **THEN** erfolgt für diese Staffel am selben Tag kein weiterer Abruf

#### Scenario: Tag ohne Begegnung erzeugt keinen Abruf
- **WHEN** eine Staffel am laufenden Tag keine Begegnung hat
- **THEN** erfolgt außerhalb des täglichen Katalog-Laufs kein Abruf für diese Staffel

### Requirement: Live-Aktualisierung ohne Benachrichtigung

Das System SHALL nach einem Poll, der Daten verändert hat, ein SSE-Ereignis senden, damit
offene Sitzungen nachladen.

Das System SHALL zu eingetroffenen Spielberichten (PDF) KEINE Push-Nachricht versenden und
KEINEN Eintrag im Ereignis-Protokoll erzeugen. Neue Endstände eigener Begegnungen meldet
die Capability `ergebnis-meldung`.

#### Scenario: Geänderte Daten lösen ein Live-Update aus
- **WHEN** ein Poll neue Ergebnisse oder einen neuen Bericht gespeichert hat
- **THEN** wird ein SSE-Ereignis gesendet

#### Scenario: Kein Bericht löst eine Benachrichtigung aus
- **WHEN** ein Spielbericht abgerufen und gespeichert wurde
- **THEN** entsteht zu diesem Bericht keine Push-Nachricht und kein Eintrag im Ereignis-Protokoll
