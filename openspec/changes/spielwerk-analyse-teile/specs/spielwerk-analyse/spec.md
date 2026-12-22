## ADDED Requirements

### Requirement: Analyse eines Spiels aus mehreren Videos
Das System SHALL eine Analyse annehmen, deren Manifest die Videos eines Spiels in Reihenfolge mit ihrer Bildanzahl nennt (`parts`). Die Analyse SHALL am ersten Video liegen und an jedem Teilvideo als dieselbe Analyse gelten. Das Archiv SHALL zusätzlich `segments.json` und die Kamera-Abschnitte `cam<k>/calibration.json`, `cam<k>/keyframes.json`, `cam<k>/annotations.json` und `cam<k>/scoreboard.json` (k von 1 bis 99) enthalten dürfen.

#### Scenario: Trainer lädt die Analyse zweier Halbzeiten hoch
- **WHEN** ein Trainer des Teams am Video der ersten Halbzeit ein gültiges Archiv hochlädt, dessen Teile die Videos beider Halbzeiten mit passender Länge nennen
- **THEN** antwortet der Server mit 201
- **AND** Metadaten und Archiv sind auch am Video der zweiten Halbzeit abrufbar, die Metadaten nennen beide Videos
- **AND** Liste und Detail zeigen an beiden Videos „Analyse vorhanden“

#### Scenario: Erstes Teil ist nicht dieses Video
- **WHEN** das erste Teil im Manifest ein anderes Video als das der Route ist
- **THEN** antwortet der Server mit 400 `parts_mismatch` und speichert nichts

#### Scenario: Teil eines anderen Teams oder unbekannt
- **WHEN** ein Teil ein Video eines anderen Teams oder ein nicht vorhandenes Video nennt
- **THEN** antwortet der Server mit 400 `parts_mismatch`

#### Scenario: Teil passt nicht in der Länge
- **WHEN** die Bildanzahl eines Teils bei der Bildrate der Analyse mehr als 2 s von der Länge seines Videos abweicht
- **THEN** antwortet der Server mit 400 `video_mismatch`

#### Scenario: Bilder der Teile ergeben nicht die Analyse
- **WHEN** die Summe der Bilder aller Teile von `video_frames` abweicht, ein Teil doppelt vorkommt oder es nur ein Teil gibt
- **THEN** antwortet der Server mit 400 `parts_mismatch`

#### Scenario: Ohne Upload-Recht an einem Teil
- **WHEN** der Hochladende für ein weiteres Teilvideo kein Upload-Recht hat (weder Rolle noch Video-Dienst)
- **THEN** antwortet der Server mit 403

#### Scenario: Teil noch nicht fertig
- **WHEN** ein weiteres Teilvideo nicht den Status `ready` hat
- **THEN** antwortet der Server mit 409 `video_not_ready`

#### Scenario: Teil gehört schon zu einer Analyse
- **WHEN** ein weiteres Teilvideo eine eigene Analyse hat oder Teil einer anderen Analyse ist
- **THEN** antwortet der Server mit 409 `part_has_analysis`

#### Scenario: Teilvideo bekommt keine eigene Analyse
- **WHEN** an einem Video, das Teil einer Analyse ist, eine Analyse hochgeladen wird
- **THEN** antwortet der Server mit 409 `part_of_analysis`

### Requirement: Lebensdauer einer Analyse aus mehreren Videos
Löschen an einem beliebigen Teilvideo SHALL die Analyse des ganzen Spiels entfernen, mit denselben Rechten wie bei einem Video. Ein neuer Upload SHALL die Teileliste vollständig ersetzen. Das Löschen des ersten Videos SHALL Analyse und Teileliste entfernen; das Löschen eines weiteren Teilvideos SHALL nur dessen Verweis entfernen.

#### Scenario: Trainer löscht am Video der zweiten Halbzeit
- **WHEN** ein Trainer des Teams die Analyse am Video der zweiten Halbzeit löscht
- **THEN** sind Archiv, Metadaten und alle Verweise der Teile entfernt

#### Scenario: Spieler löscht am Teilvideo
- **WHEN** ein Spieler des Teams die Analyse an einem Teilvideo löschen will
- **THEN** antwortet der Server mit 403

#### Scenario: Erstes Video wird gelöscht
- **WHEN** das Video, an dem die Analyse liegt, gelöscht wird
- **THEN** sind Analyse und Teileliste entfernt
