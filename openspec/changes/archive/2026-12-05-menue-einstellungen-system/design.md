# Design: Menü neu gliedern

## Entscheidungen

### D1 — Einstellungen als Übersicht mit Unterseiten
Eine Übersicht statt sechs Menüeinträgen: das Menü bleibt kurz, die Konfiguration
ist an einem Ort. Die Kachel ist zugleich Rechte-Grenze. Im Menü steht unter
„Einstellungen“ die Übersicht und darunter die Bereiche, die der Nutzer sieht
(eingeklappt, wie die übrigen Gruppen).

### D2 — Rechte je Bereich aus den Schreib-Routen abgeleitet
| Bereich | Pfad | Gate (wie die Schreib-Routen im Router) |
|---|---|---|
| Verein | `/einstellungen/verein` | `Can(vereinsdaten, write)` |
| Mitglieder | `/einstellungen/mitglieder` | `Can(mitglieder, write)` |
| Funktionen und Rechte | `/einstellungen/funktionen` | `CanManageClubFunctions` |
| Dienste | `/einstellungen/dienste` | `Can(dienste_verwaltung, write)` |
| Finanzen | `/einstellungen/finanzen` | `Can(finanzen, read)` |
| Spielerentwicklung | `/einstellungen/spielerentwicklung` | `Can(spielerentwicklung, write)` |
| System | `/system/wartung`, `/system/protokoll` | `Role == admin` |

Veranstaltungsorte bleiben zusätzlich für Trainer und sportliche Leitung über den
Spielbetrieb erreichbar (heutige Regel, seed-mapping Δ2).

### D3 — Aufteilung `AdminSettingsPage`
Die Abschnitte werden zu Komponenten unter `components/settings/` und je Bereich auf
einer Unterseite eingesetzt. Die bisherige Seite entfällt. Lesen von `/api/club`
(SEPA) bleibt am Finanz-Recht.

### D4 — Umleitungen
Alte Pfade bleiben als `<Navigate replace>` bestehen (Lesezeichen, Handbuch, Mails).

## Risiken
- Handbuch und Schulungsfolien nennen alte Pfade: werden im selben Change angepasst.
- Ein Bereich ohne Kachel für eine Funktion mit Teilrecht (z. B. `finanzen: read`
  ohne write) zeigt Abschnitte nur lesend; Schreib-Buttons folgen dem Recht.
