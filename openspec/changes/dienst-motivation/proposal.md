# Proposal: Dienst-Motivation

## Why

Die Dienste eines Heimspieltags tragen oft wenige Familien, während andere sich kaum
eintragen. Die Dienst-Bilanz (`dutyfairness`) zeigt das zwar in Kachel und Rangliste,
aber nur wer nachsieht, merkt es. Eine Mahnung würde abschrecken. Stattdessen sollen
Familien, die bisher wenig übernommen haben, freundlich und konkret eingeladen werden, im
Stil der Ergebnis-Meldungen: eine Karte beim Öffnen der App, ein Push, ein Danke nach dem
Eintragen.

Abgestimmt auf dem vboard „TeamWERK – Dienst-Motivation (Varianten)“: Varianten **A
Teamziel**, **B Persönliche Einladung** und **E Spieltag-Countdown**, dazu die
**Danke-Karte** aus C. Die Variante wird zufällig oder gezielt gewählt.

## What Changes

- **Dienst-Einladung (neu):** Ein täglicher Lauf (Cron, einmal am Tag ab 17 Uhr) sucht
  Konten, deren Kind (oder eigenes Mitglied) in einem Stammkader unter einer Schwelle des
  Solls liegt (Dienst-Bilanz, geleistet + eingetragen). Für jedes solche Konto entsteht
  höchstens eine Einladung, und nur wenn ein passender freier Dienst existiert:
  - **Teamziel:** Fortschritt der Mannschaft („41 von 48 Diensten vergeben“) mit bis zu
    zwei freien Diensten der nächsten drei Wochen.
  - **Einladung:** ein bestimmter freier Dienst beim Heimspiel der Mannschaft in drei bis
    sechs Tagen; Antwort „Ich bin dabei“ oder „Diesmal nicht“.
  - **Countdown:** Heimspieltag in zwei bis drei Tagen, besetzte und freie Helfer-Plätze
    des Tages, bis zu drei freie Dienste.
  - **Danke-Karte:** nach dem Eintragen aus der Einladung, mit der Zahl der Kinder der
    Mannschaft, deren Familien schon mitgeholfen haben.
- **Ton:** Nie eine persönliche Zahl, kein Vergleich, keine Namen, kein Rot. Die Schwelle
  bleibt intern.
- **Ausnahmen:** Konten, deren eigenes Mitglied eine ausgenommene Vereinsfunktion trägt,
  bekommen keine Einladung. Default: Trainer, Vorstand, sportliche Leitung, Spieler.
  Erwachsene Spieler fallen damit heraus, Eltern von Jugendspielern nicht.
- **Einstellungen (neu, Tab „Dienst-Motivation“):** an/aus (Default aus), Varianten,
  Auswahl zufällig/gezielt, Schwelle in Prozent des Solls, Mindestabstand in Tagen,
  Danke-Karte, ausgenommene Vereinsfunktionen. Vorschau: wie viele Konten heute in Frage
  kämen.
- **Benachrichtigungen:** neue Kategorie `dienst_einladungen` mit Push- und
  Anzeige-Schalter im Profil, nie Mail.

## Capabilities

### New Capabilities
- `dienst-motivation`: Auswahl der Empfänger, Varianten und ihre Auslöser, Einladungs-Feed
  mit Antwort, Danke-Karte, Einstellungen.

### Modified Capabilities
- `notification-preferences`: Kategorie `dienst_einladungen` mit Anzeige-Schalter.
- `event-log`: Kategorie `dienst_einladungen`.

## Impact

- **Backend:** neues Domain-Package `internal/dutynudge` (Lauf, Feed, Antwort,
  Einstellungen); `dutyfairness` bekommt einen Zugriff auf die Konten einer Position;
  `push.ValidCategories`/`DisplayCategories`; Cron-Job in `main.go`.
- **Routen:** `GET /api/duty-nudges/pending`, `POST /api/duty-nudges/{id}/respond`
  (Authenticated); `GET`/`PUT /api/settings/duty-nudges` (`dienste_verwaltung: write`).
- **Datenbank:** Migration `098`: Tabelle `duty_nudges`, Einstellungen in
  `system_settings`, Rebuild `notification_preferences` und `user_events` (CHECK).
- **Frontend:** Einladungs-Sheet in `AppShell` (nach dem Ergebnis-Modal), Karten in beiden
  Oberflächen (klassisch inkl. Eckfahne, matchday), Profil-Schalter, Einstellungs-Tab.
- **Rechte:** keine neuen Blöcke.
- **Betrieb:** Default aus; ein Lauf je Tag, eine Snapshot-Berechnung der Dienst-Bilanz.

## Test-Anforderungen

| Route / Einheit | Test | Erwartet |
|---|---|---|
| `GET /api/duty-nudges/pending` | `TestPending_EigeneEinladung` | 200, eigene ungesehene Einladung mit freiem Dienst |
| | `TestPending_OhneToken` | 401 |
| | `TestPending_AnzeigeAus` | 200, leer |
| `POST /api/duty-nudges/{id}/respond` | `TestRespond_Ablehnen` | 204, `response=declined`, nicht mehr in pending |
| | `TestRespond_FremdeEinladung` | 404 |
| | `TestRespond_UngueltigeAntwort` | 400 |
| `GET /api/settings/duty-nudges` | `TestSettings_Lesen` | 200 mit Defaults und Funktionsliste |
| `PUT /api/settings/duty-nudges` | `TestSettings_Speichern` | 204, Werte persistiert |
| | `TestSettings_UnbekannteFunktion` | 400 |
| | `TestSettings_OhneRecht` | 403 |
| Lauf | `TestRun_*` | Schwelle, Ausnahmen, Abstand, Varianten, Idempotenz, Zeitfenster |

Invariante: Eine Einladung nennt nie die Bilanz einer Familie, und ein Konto bekommt
höchstens eine Einladung je Mindestabstand.
