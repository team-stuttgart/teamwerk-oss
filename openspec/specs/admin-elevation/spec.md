# admin-elevation Specification

## Purpose
Admins arbeiten im Alltag mit den Rechten ihrer Vereinsfunktionen. Die Admin-Rolle nehmen sie ausdrücklich mit dem Passwort an; sie gilt höchstens `ADMIN_ELEVATION` (Standard 12 Stunden) und nur in der Anmeldung, in der sie angenommen wurde.

## Requirements

### Requirement: Anmeldung beginnt immer ohne Admin-Rechte
Das System SHALL jede Anmeldung, auch die eines Kontos mit `users.role = 'admin'`, mit der aktiven Rolle `standard` beginnen. Die Rechte dieser Sitzung ergeben sich ausschließlich aus Vereinsfunktionen, Eigentum und Elternschaft. Ein Konto mit `users.role = 'admin'` ist berechtigt, die Admin-Rolle anzunehmen; das Token zeigt diese Berechtigung an.

#### Scenario: Admin meldet sich an
- **WHEN** ein Konto mit `users.role = 'admin'` sich mit korrektem Passwort anmeldet
- **THEN** trägt das ausgestellte Access-Token `role = standard` und die Kennzeichnung, dass das Konto die Admin-Rolle annehmen darf
- **THEN** antwortet eine Admin-Route mit HTTP 403

#### Scenario: Standard-Nutzer meldet sich an
- **WHEN** ein Konto mit `users.role = 'standard'` sich anmeldet
- **THEN** trägt das Token `role = standard` ohne Berechtigung zur Admin-Rolle

### Requirement: Admin-Rolle annehmen mit Passwort
Das System SHALL über `POST /api/auth/admin-role` mit Body `{"password": "…"}` die Admin-Rolle für die aktuelle Anmeldung aktivieren, wenn das Konto `users.role = 'admin'` trägt und das Passwort stimmt. Die Rolle gilt ab diesem Zeitpunkt für die konfigurierte Dauer (`ADMIN_ELEVATION`, Standard 12 Stunden, erlaubt 15 Minuten bis 12 Stunden). Die Antwort enthält ein neues Access-Token mit `role = admin` und die Endzeit.

Fehlversuche zählen wie bei der Anmeldung zur Kontosperre. Ein Token aus „Testen als“ kann die Admin-Rolle nicht annehmen.

#### Scenario: Richtiges Passwort
- **WHEN** ein Admin mit gültiger Sitzung `POST /api/auth/admin-role` mit seinem Passwort aufruft
- **THEN** antwortet das System mit HTTP 200, einem Access-Token mit `role = admin` und `admin_until` = jetzt + konfigurierte Dauer

#### Scenario: Falsches Passwort
- **WHEN** ein Admin `POST /api/auth/admin-role` mit falschem Passwort aufruft
- **THEN** antwortet das System mit HTTP 401 und die Sitzung bleibt ohne Admin-Rolle

#### Scenario: Konto ohne Admin-Berechtigung
- **WHEN** ein Konto mit `users.role = 'standard'` `POST /api/auth/admin-role` aufruft
- **THEN** antwortet das System mit HTTP 403

#### Scenario: Gesperrtes Konto
- **WHEN** das Konto nach zu vielen Fehlversuchen gesperrt ist
- **THEN** antwortet das System mit HTTP 429 ohne Passwortprüfung

#### Scenario: Ohne Refresh-Sitzung
- **WHEN** der Aufruf kein gültiges Refresh-Cookie desselben Kontos mitbringt
- **THEN** antwortet das System mit HTTP 401

#### Scenario: Während „Testen als“
- **WHEN** der Aufruf mit einem Impersonations-Token erfolgt
- **THEN** antwortet das System mit HTTP 403

### Requirement: Admin-Rolle gilt nur für diese Anmeldung und höchstens die konfigurierte Dauer
Das System SHALL die angenommene Admin-Rolle an die Refresh-Sitzung binden, in der sie angenommen wurde. Ein Token-Refresh dieser Sitzung liefert `role = admin`, solange die Endzeit nicht erreicht ist, und verlängert die Endzeit nie. Nach Ablauf liefert der Refresh `role = standard`. Ein Access-Token mit `role = admin` läuft spätestens zur Endzeit ab. Andere Anmeldungen desselben Kontos bleiben unberührt.

#### Scenario: Refresh vor Ablauf
- **WHEN** eine Sitzung mit aktiver Admin-Rolle vor der Endzeit erneuert wird
- **THEN** trägt das neue Token `role = admin` und dieselbe Endzeit

#### Scenario: Refresh nach Ablauf
- **WHEN** eine Sitzung nach der Endzeit erneuert wird
- **THEN** trägt das neue Token `role = standard`

#### Scenario: Zweites Gerät
- **WHEN** ein Admin auf Gerät A die Rolle annimmt und auf Gerät B angemeldet ist
- **THEN** liefert ein Refresh auf Gerät B weiterhin `role = standard`

#### Scenario: Token-Laufzeit
- **WHEN** die Admin-Rolle in weniger als 15 Minuten endet
- **THEN** läuft das ausgestellte Access-Token zur Endzeit ab

### Requirement: Admin-Rolle verlassen
Das System SHALL über `DELETE /api/auth/admin-role` die Admin-Rolle der aktuellen Sitzung sofort beenden und ein Access-Token mit `role = standard` zurückgeben. Der Aufruf ist auch ohne aktive Rolle erlaubt und ändert dann nichts.

#### Scenario: Vorzeitig verlassen
- **WHEN** ein Admin mit aktiver Rolle `DELETE /api/auth/admin-role` aufruft
- **THEN** antwortet das System mit HTTP 200 und einem Token mit `role = standard`
- **THEN** liefert ein folgender Refresh dieser Sitzung `role = standard`

### Requirement: Stand der Admin-Rolle in /api/me
Das System SHALL in `GET /api/me` das Feld `admin_role` mit `available` (Konto darf die Rolle annehmen), `minutes` (Dauer einer angenommenen Rolle, nur bei `available`) und `until` (Endzeit als RFC-3339-Zeit, nur bei aktiver Rolle) liefern.

#### Scenario: Admin ohne aktive Rolle
- **WHEN** ein Admin ohne aktive Rolle `GET /api/me` aufruft
- **THEN** enthält die Antwort `admin_role.available = true` und `admin_role.minutes` (Standard 720) ohne `until`

#### Scenario: Admin mit aktiver Rolle
- **WHEN** ein Admin mit aktiver Rolle `GET /api/me` aufruft
- **THEN** enthält die Antwort `admin_role.available = true` und `admin_role.until` mit der Endzeit

### Requirement: Annehmen und Verlassen sind nachvollziehbar
Das System SHALL Annehmen und Verlassen der Admin-Rolle im Event-Log des Kontos (Kategorie `admin`) festhalten und nach einer Änderung die Rechte der Sitzungen des Kontos über das Live-Ereignis `permissions-changed` abgleichen lassen.

#### Scenario: Event-Log
- **WHEN** ein Admin die Rolle annimmt oder verlässt
- **THEN** steht ein Eintrag der Kategorie `admin` im Event-Log dieses Kontos

### Requirement: Bedienung im Nutzermenü
Die Oberfläche SHALL für Konten, die die Admin-Rolle annehmen dürfen, im Kontoblock unten in der Seitenleiste (auf dem Handy im aufgeklappten Menü) über „Abmelden“ den Eintrag „Admin-Rolle annehmen“ zeigen. Er öffnet einen Dialog mit Passwortfeld, der Dauer der Rolle und dem Hinweis auf die Protokollierung. Bei aktiver Rolle zeigt die Oberfläche statt des Eintrags „Admin aktiv bis HH:MM“ und „Admin-Rolle verlassen“ sowie über dem Seiteninhalt einen Balken in der Gefahrenfarbe mit Endzeit und „Verlassen“. Admin-Menüpunkte erscheinen nur bei aktiver Rolle. Bei Ablauf fällt die Oberfläche ohne Rückfrage auf die Standard-Rechte zurück.

#### Scenario: Eintrag für Admin
- **WHEN** ein Admin ohne aktive Rolle das Menü öffnet
- **THEN** sieht er „Admin-Rolle annehmen“ über „Abmelden“

#### Scenario: Kein Eintrag für Standard-Nutzer
- **WHEN** ein Konto ohne Admin-Berechtigung das Menü öffnet
- **THEN** gibt es keinen Eintrag zur Admin-Rolle

#### Scenario: Admin-Route ohne aktive Rolle
- **WHEN** eine Anfrage mit 403 `admin_role_required` scheitert
- **THEN** öffnet die Oberfläche den Dialog „Admin-Rolle annehmen“

#### Scenario: Ablauf
- **WHEN** die Endzeit erreicht ist
- **THEN** holt die Oberfläche ein neues Token, Balken und Admin-Menüpunkte verschwinden

### Requirement: Tresor bleibt getrennt
Das System SHALL den Bankdaten-Tresor durch das Annehmen der Admin-Rolle nicht entsperren; Entsperren verlangt weiterhin die Tresor-Passphrase.

#### Scenario: Rolle angenommen, Tresor gesperrt
- **WHEN** ein Admin die Rolle annimmt und der Tresor gesperrt ist
- **THEN** bleibt der Tresor gesperrt, bis die Passphrase eingegeben wird
