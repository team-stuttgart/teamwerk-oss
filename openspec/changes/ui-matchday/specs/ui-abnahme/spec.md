## ADDED Requirements

### Requirement: Vergleichs-Screenshots je Funktion
Das Repository SHALL ein Werkzeug enthalten (`make ui-vergleich`), das aus einer anonymisierten Kopie der lokalen Datenbank für jede Zeile einer Liste (`docs/ui-matchday/shots.txt`: Persona, Route, Name, optional Klick und Ausschnitt-Selektor) zwei Bilder im Handy-Format erzeugt: eines ohne Variante und eines mit `UI_VARIANT=matchday`, aus derselben Binary und derselben Datenbank. Das Werkzeug MUSS die Quell-Datenbank wie `make schulung` vor dem Start anonymisieren und MUSS verweigern, wenn die Quelle im Prod-Datenverzeichnis liegt. Die Bilder SHALL nicht eingecheckt werden.

#### Scenario: Bildpaar entsteht
- **WHEN** `make ui-vergleich` mit einer lokalen DB läuft
- **THEN** liegt je Zeile von `shots.txt` ein Bild `alt/<name>.jpg` und `neu/<name>.jpg` vor

#### Scenario: Prod-DB wird abgelehnt
- **WHEN** `SRC_DB` auf `/var/lib/teamwerk/teamwerk.db` zeigt
- **THEN** bricht das Werkzeug vor dem Kopieren ab

### Requirement: Abnahme jeder Seite
Eine im Rahmen von `ui-matchday` überarbeitete Seite SHALL erst als fertig gelten, wenn ihr Bildpaar auf dem Abnahme-Board liegt und die Seite einer Zeile in `shots.txt` zugeordnet ist. Jede Route aus `App.tsx`, die ein Nutzer ohne Verwaltungsrechte oder mit Verwaltungsrechten erreicht, SHALL mindestens einer Zeile zugeordnet sein.

#### Scenario: Seite ohne Bildpaar
- **WHEN** eine Seite umgestellt, aber kein Bildpaar abgelegt ist
- **THEN** bleibt ihr Task in `tasks.md` offen
