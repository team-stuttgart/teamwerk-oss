# kalender-warnsignal Specification

## Purpose

Konsolidiert die Warn-Signale für Spiel-Tiles im Kalender-Grid sowie die Anzeige offener Dienst-Slots im EventInfoModal. Verhindert mehrere konkurrierende Aufmerksamkeits-Icons (manueller Hinweis vs. offene Slots vs. Duty-Dot-Füllstand) zugunsten **eines** AlertTriangle pro Tile mit kombiniertem Tooltip.

## Requirements

### Requirement: EventInfoModal zeigt generierte Slot-Info

Im EventInfoModal SHALL unterhalb der manuellen Hinweis-Sektion eine generierte Zeile „X offene Dienst-Slots" erscheinen, wenn das angezeigte Spiel offene Slots hat (`filled_count < total_count` bei `slot_count > 0`). Die Zeile hat keinen eigenen Icon und ist visuell durch Abstand von der Note abgesetzt.

#### Scenario: Modal mit offenen Slots und vorhandener Note

- **WHEN** das Modal ein Spiel mit `note.trim() !== ''` und offenen Slots anzeigt
- **THEN** erscheint zuerst der `EventNoteIndicator` (inline) mit dem Hinweistext
- **AND** darunter abgesetzt die Zeile „X offene Dienst-Slots" in gedimmter Farbe ohne Icon

#### Scenario: Modal mit offenen Slots, ohne Note

- **WHEN** das Modal ein Spiel ohne Note aber mit offenen Slots anzeigt
- **THEN** erscheint die Zeile „X offene Dienst-Slots" in gedimmter Farbe ohne Icon
- **AND** kein `EventNoteIndicator` (Note ist leer)

#### Scenario: Modal ohne offene Slots

- **WHEN** das Modal ein Spiel mit `filled_count >= total_count` (oder `slot_count === 0`) anzeigt
- **THEN** erscheint keine generierte Slot-Zeile

#### Scenario: Graceful Degradation bei fehlenden Slot-Feldern

- **WHEN** das Modal ohne `slot_count`/`filled_count`/`total_count` aufgerufen wird
- **THEN** erscheint keine generierte Slot-Zeile (kein Fehler)
