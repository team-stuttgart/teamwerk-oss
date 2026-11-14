# Proposal: Kinderschutz-Nachweise

## Why

Wer im Verein mit Kindern und Jugendlichen arbeitet (Trainer, teils Funktionäre), muss vier Nachweise erbringen: den Ehrenkodex, die Selbstverpflichtungserklärung, das erweiterte Führungszeugnis (§ 72a SGB VIII) und die Sensibilisierungsschulung. Heute führt der Verein diese Nachweise außerhalb von TeamWERK. Wer pflichtig ist, ergibt sich aber aus den Vereinsfunktionen, die TeamWERK bereits kennt. Es fehlt eine Stelle, die zeigt, wem welcher Nachweis fehlt oder bald abläuft.

## What Changes

- **Pflicht aus der Vereinsfunktion:** Eine Vereinsfunktion bekommt die Eigenschaft „Kinderschutz-Nachweise nötig“. Wer eine nicht archivierte Funktion mit dieser Eigenschaft trägt und nicht ausgetreten ist, ist nachweispflichtig. Die Eigenschaft setzt wie alle Eigenschaften nur die System-Rolle `admin`. Die Migration setzt sie für die Systemfunktion `trainer`.
- **Vier feste Nachweisarten:** Ehrenkodex, Selbstverpflichtungserklärung, erweitertes Führungszeugnis, Sensibilisierungsschulung. Je Nachweis werden Datum, erfasst von und erfasst am gespeichert, beim Führungszeugnis zusätzlich das Ausstellungsdatum und die Bestätigung „kein einschlägiger Eintrag“. **Vom Führungszeugnis wird keine Kopie gespeichert**, es gibt keinen Upload.
- **Gültigkeit einstellbar je Nachweisart** (in Monaten, 0 = unbefristet). Standard: Führungszeugnis 60 Monate ab Ausstellung, Schulung 48 Monate, Ehrenkodex und Selbstverpflichtung unbefristet. Status je Person und Art: fehlt, gültig, läuft bald ab (≤ 8 Wochen), abgelaufen. Eine geänderte Frist wirkt sofort auf alle Einträge.
- **Übersicht `/kinderschutz`:** alle Pflichtigen mit ihren Funktionen und dem Status der vier Nachweise, Filter „nur offene“. Von dort aus lassen sich Nachweise erfassen und korrigieren. Einträge bleiben als Verlauf erhalten, maßgeblich ist der jüngste.
- **Eigener Stand im Profil:** Wer pflichtig ist oder Nachweise hat, sieht im eigenen Profil nur lesend den Status seiner vier Nachweise.
- **Löschfrist (§ 72a Abs. 5 SGB VIII):** Die Angaben zum Führungszeugnis einer Person werden spätestens sechs Monate gelöscht, nachdem sie keine pflichtige Funktion mehr trägt. Das erledigt ein täglicher Scheduler-Job.
- **Neuer Rechte-Block `kinderschutz`** (`read`/`write`, nicht mannschaftsfähig, sensibel ab `read`, nur ein Admin vergibt ihn). Die Migration gibt `kinderschutz: write` jeder vereinsweiten Funktion mit `mitglieder: write`.

Nicht Teil dieses Changes: Erinnerungen per Push oder Mail, digitale Bestätigung des Ehrenkodex in der App, Export.

## Capabilities

### New Capabilities
- `kinderschutz-nachweise`: Nachweispflicht aus der Vereinsfunktion, die vier Nachweisarten, Gültigkeit und Status, Übersicht und Erfassung, eigener Stand im Profil, Löschfrist für Führungszeugnis-Angaben.

### Modified Capabilities
- `funktionsrechte`: Der Katalog bekommt den Block `kinderschutz` (mit Lesestufe, ohne Mannschaftsbezug, sensibel ab `read`), dazu die Seed-Migration.

## Impact

- **DB:** Migration `096`: `club_functions.child_protection_required`, Tabellen `child_protection_records` und `child_protection_presence` (Zeitpunkt der letzten Pflicht je Mitglied, für die Löschfrist), Gültigkeiten in `system_settings`, Seed für `trainer` und den Block.
- **Backend:** neues Domänen-Package `internal/childprotection` (Handler, Status-Berechnung, Scheduler-Job), Klassifizierung im Arch-Test, `internal/rights/catalog.go`, `internal/clubfunctions` (Eigenschaft samt Regel E6), `internal/policy` (Capabilities `child_protection_read`/`_write`, Nav-Eintrag), `internal/app/router.go`, `cmd/teamwerk/main.go` (Job), Tier- und Objektrechte-Matrix, Broadcast `child-protection`.
- **Frontend:** neue Seite `KinderschutzPage.tsx` (lazy), Nav-Eintrag, Karte im `ProfilePage.tsx`, Schalter in `ClubFunctionsPage.tsx`, Fehlertexte.
- **Datenschutz:** Die Angaben gelten als besonders schutzwürdig. Lesen nur mit `kinderschutz: read` oder als die Person selbst; das Führungszeugnis ist nie als Datei gespeichert.
- **Ressourcen:** keine neuen Bibliotheken oder Dienste.
