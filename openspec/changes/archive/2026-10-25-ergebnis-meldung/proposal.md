# Proposal: Ergebnis-Meldung

## Why

Ergebnisse der eigenen Mannschaften kommen über den BWHV-Abruf ins System, erfahren
lässt sich davon aber nur, wer `/staffeln` öffnet. Spieler, Eltern und Trainer wollen
den Endstand ihres Spiels zeitnah sehen, viele auch den der anderen Vereinsmannschaften.
Heute ruft der Abruf frühestens zwei Stunden nach dem frühesten Anwurf eines Spieltags
ab, und `bwhv-spielberichte` schließt Benachrichtigungen ausdrücklich aus.

## What Changes

- **Neues Ergebnis erkennen:** Trägt eine Begegnung mit Vereinsbezug
  (`bwhv_games.game_id` gesetzt) einen Endstand **und** einen freigegebenen Spielbericht
  (`sGID`), legt der Abruf eine Ergebnis-Meldung an, einmal je Begegnung. Der Stand allein
  genügt nicht: die Schnittstelle liefert ihn schon während der Partie. Begegnungen, die länger als einen Tag
  zurückliegen, lösen keine Meldung aus. So meldet weder die erste Einrichtung noch der
  manuelle Komplettabruf die ganze Saison.
- **Kein eigenes Abruf-Fenster:** Es bleibt beim Berichts-Fenster (sGID, 2 h nach
  Anwurf, Kadenz 15 min). Ein zunächst geplantes Ergebnis-Fenster (60 min, 5 min Kadenz)
  entfällt, weil ein früher Abruf nur Zwischenstände fände.
- **Zwei Zielgruppen:**
  - „Meine Mannschaft": die Empfängermenge des Spieltermins (`notify.TeamAudience`).
  - „Alle Mannschaften": alle übrigen Konten des Vereins.
- **Zwei Kanäle je Zielgruppe:** Push (über `notify.Send`, also auch im Event-Log) und
  Anzeige als Modal in der App. Das Modal fasst alle seit der letzten Bestätigung neuen
  Ergebnisse zusammen.
- **Opt-out:** vier Schalter im Profil („Meine Mannschaft" und „Alle Mannschaften",
  je Push und Anzeige), alle standardmäßig an.
- **Aufgehobene Entscheidung:** „Benachrichtigung gibt es bewusst keine"
  (`bwhv-spielberichte`, `docs/agent/domains/bwhv.md`) gilt nur noch für
  Spielberichte (PDF), nicht mehr für Ergebnisse.
- **Spezial-Events:** Ist eine Staffel abgeschlossen (alle Begegnungen mit Endstand) und
  steht eine eigene Mannschaft auf Platz 1, 2 oder 3, gibt es eine eigene Meldung
  (Meister, Vizemeister, Platz 3, ab Platz 4 „Platz N“) mit Pokal-, Medaillen- bzw. Holzmedaillengrafik im Modal. Gleiche
  Zielgruppen und Schalter, einmal je Staffel und Mannschaft.
- Nicht Teil dieses Changes: die Anzeigetafel als zusätzlicher, schnellerer Auslöser.

## Capabilities

### New Capabilities
- `ergebnis-meldung`: Erkennen neuer Endstände eigener Begegnungen und der Platzierung jeder eigenen Mannschaft am Saisonende, Zielgruppen
  „Meine Mannschaft"/„Alle Mannschaften", Push, Ergebnis-Modal mit Bestätigung,
  Opt-out-Schalter.

### Modified Capabilities
- `bwhv-spielberichte`: Die Meldung hängt am Berichts-Fenster; kein zusätzliches Fenster.
  „Live-Aktualisierung ohne Benachrichtigung" gilt nur noch für Spielberichte.
- `event-log`: zwei weitere Kategorien `ergebnisse_eigene` und `ergebnisse_verein`.
- `notification-preferences`: die beiden Kategorien plus ein Anzeige-Schalter
  (`display_enabled`) je Kategorie, sichtbar im Profil.

## Impact

- **Backend:**
  - `internal/gamestats`: Fenster, Erkennung in `SaveSchedule`, Meldung im Job und
    im manuellen Abruf.
  - `internal/notify`: Zielgruppe „Verein".
  - `internal/notifications`: Präferenzen.
  - neue Routen `GET /api/game-results/pending` und `POST /api/game-results/ack`.
- **Datenbank:** Migration `090`.
  - Neue Tabellen `result_announcements` (eine Zeile je gemeldetem Ergebnis bzw. je Platzierung) und
    `game_result_acks` (Wasserstand je Nutzer).
  - Rebuild von `notification_preferences` (neue Kategorien, Spalte `display_enabled`)
    und `user_events` (CHECK um die zwei Kategorien erweitert).
- **Frontend:**
  - Ergebnis-Modal in `AppShell`, abgefragt beim Start, bei Fokus und bei
    eingehendem Push. Die Push-Benachrichtigung meldet der Service Worker an offene
    Fenster.
  - Schalter im Profil-Tab „Sonstiges".
- **Betrieb:** keine zusätzlichen Abrufe, die Meldung nutzt das Berichts-Fenster. Kein
  neuer externer Dienst.
- **Rechte:** Keine neuen Rechte-Blöcke. Lesen eigener Meldungen steht jedem
  Eingeloggten zu, gefiltert nach Zielgruppe und Schaltern.
- **RAM:** vernachlässigbar, eine Handvoll Zeilen je Spieltag.
