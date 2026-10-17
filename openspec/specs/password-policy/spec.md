# password-policy Specification

## Purpose
TBD - created by archiving change server-password-policy. Update Purpose after archive.

## Requirements

### Requirement: Serverseitige Passwort-Mindeststärke

Das System SHALL bei jedem passwortsetzenden Endpunkt — `POST /api/auth/register`, `POST /api/auth/reset-password`, `POST /api/profile/password` (ChangePassword) und `POST /api/users` (Admin-Anlage) — das Passwort serverseitig validieren, BEVOR es gehasht wird: Es SHALL mindestens 12 Zeichen lang sein (`PASSWORD_MIN_LENGTH`) und SHALL nicht mehr als 72 Byte umfassen (bcrypt-Grenze; längere Eingaben würden stillschweigend trunkiert). Es SHALL außerdem

- keinem der letzten `PASSWORD_HISTORY` Passwörter des Kontos entsprechen, das aktuelle eingeschlossen (Default 3),
- nicht in der eingebetteten Liste verbreiteter Passwörter stehen, auch nicht nach Rückübersetzung gängiger Leetspeak-Ersetzungen oder ohne vorangestellte bzw. angehängte Ziffern und Sonderzeichen,
- keinen Bestandteil (ab 4 Zeichen) von Vor- oder Nachname, E-Mail-Lokalteil, Login-Name, Namen verknüpfter Mitglieder oder des Vereinsnamens enthalten.

Verstößt die Eingabe gegen eine Regel, SHALL der Server mit HTTP 400 und einem Code aus `password_too_short`, `password_too_long`, `password_reused`, `password_common`, `password_personal` antworten und das Passwort NICHT setzen; das Frontend SHALL die Meldung anzeigen. Die Validierung SHALL für alle Endpunkte identisch sein (gemeinsame Funktion).

#### Scenario: Zu kurzes Passwort bei Registrierung
- **WHEN** `POST /api/auth/register` mit einem Passwort von weniger als 12 Zeichen aufgerufen wird
- **THEN** antwortet der Server mit HTTP 400 und legt keinen Account an

#### Scenario: Gültiges Passwort wird akzeptiert
- **WHEN** ein passwortsetzender Endpunkt mit einem Passwort von 12 bis 72 Byte aufgerufen wird
- **THEN** wird das Passwort gehasht und gesetzt (kein 400 wegen der Längenregel)

#### Scenario: Übergroßes Passwort wird abgelehnt
- **WHEN** ein passwortsetzender Endpunkt mit einem Passwort von mehr als 72 Byte aufgerufen wird
- **THEN** antwortet der Server mit HTTP 400 (keine stille bcrypt-Trunkierung)

#### Scenario: Zu kurzes Passwort beim Zurücksetzen
- **WHEN** `POST /api/auth/reset-password` mit einem gültigen Token, aber einem Passwort unter 12 Zeichen aufgerufen wird
- **THEN** antwortet der Server mit HTTP 400 und das Passwort wird nicht gesetzt (ein Kind-Account wird dabei NICHT auf `can_login=1` aktiviert)

#### Scenario: Früheres Passwort beim Reset
- **WHEN** `POST /api/auth/reset-password` mit dem aktuellen oder einem der letzten `PASSWORD_HISTORY` Passwörter aufgerufen wird
- **THEN** antwortet der Server mit HTTP 400 `password_reused`

#### Scenario: Verbreitetes Passwort mit Anhang
- **WHEN** ein neues Passwort `Sommer2026!!!!` lautet
- **THEN** antwortet der Server mit HTTP 400 `password_common`

#### Scenario: Eigene Daten
- **WHEN** ein neues Passwort den Nachnamen des Kontos oder einen Bestandteil des Vereinsnamens enthält
- **THEN** antwortet der Server mit HTTP 400 `password_personal`

### Requirement: Sanfter Upgrade-Hinweis für Bestandspasswörter

Bestehende Passwörter SHALL NICHT zwangsweise zurückgesetzt werden; ein Login mit einem korrekten, aber zu kurzen Passwort SHALL weiterhin erfolgreich sein. Beim erfolgreichen Login SHALL der Server signalisieren, ob das verwendete Passwort kürzer als die aktuelle Mindestlänge ist (Feld `password_change_recommended` in der Login-Antwort), damit das Frontend einen nicht-blockierenden Hinweis zur Passwortänderung anzeigen kann.

#### Scenario: Login mit zu kurzem Bestandspasswort gelingt mit Hinweis
- **WHEN** ein Nutzer mit korrektem, aber kürzer-als-Mindestlänge Passwort `POST /api/auth/login` aufruft
- **THEN** antwortet der Server mit 200, liefert ein gültiges Access-Token UND `password_change_recommended: true`

#### Scenario: Login mit ausreichend langem Passwort ohne Hinweis
- **WHEN** ein Nutzer mit einem Passwort ≥ Mindestlänge einloggt
- **THEN** enthält die Login-Antwort kein `password_change_recommended: true`

### Requirement: Passwort-Rotation nach Alter

Das System SHALL je Konto den Zeitpunkt der letzten Passwort-Setzung führen (`users.password_changed_at`, fehlend: `created_at`). Ein Passwort SHALL nach der eingestellten Fälligkeit (`system_settings.password_max_age_days`, Default 365 Tage; 0 schaltet die Regel ab) **fällig** sein. Die eingestellte **Vorwarnzeit** (`password_warn_days`, Default 7 Tage) SHALL vor der Fälligkeit liegen. Admins SHALL beide Werte über `PUT /api/admin/password-rotation/settings` (`{"max_age_days": 0–3650, "warn_days": 0–365}`, Vorwarnzeit kleiner als die Fälligkeit, sonst 400 `invalid_max_age_days`/`invalid_warn_days`) auf `/wartung` ändern können. Die Änderung SHALL ohne Neustart für alle Konten gelten und `password-rotation` broadcasten. Fehlende oder unlesbare Werte SHALL auf die Defaults zurückfallen.

Ab Beginn der Vorwarnung SHALL `GET /api/me` das Feld `password_rotation` (`warn_from`, `due_at`, optional `comment`) liefern und das Frontend einen Hinweis mit dem Fälligkeitsdatum anzeigen. Die App bleibt nutzbar. Hinweis und Login-Seite SHALL eine Begründung in einem ausklappbaren, standardmäßig eingeklappten Block „Warum?“ im Stil der Hilfe zeigen: den Kommentar der auslösenden Rotation, ohne Kommentar die Standardbegründung.

Ab Fälligkeit SHALL der **Passwortwechsel Pflicht** sein, eine Sperre gibt es nicht. Login und Refresh SHALL ein Access-Token mit dem Claim `pw_change_required` ausstellen. Die Auth-Middleware SHALL mit diesem Token nur `GET /api/me` und `POST /api/profile/password` zulassen und alles andere mit 403 `password_change_required` ablehnen. Das Frontend SHALL statt der App nur einen nicht schließbaren Passwort-Dialog (mit „Abmelden“) zeigen; die Begründung steht dort in der Anleitung unter „Warum und wie?“. Jeder erfolgreiche Passwortwechsel (Ändern, Reset) SHALL `password_changed_at` setzen und die Rotation beenden.

Bestandskonten SHALL bei Einführung mit dem Migrationszeitpunkt starten.

#### Scenario: Vorwarnung
- **WHEN** ein Passwort seit 360 Tagen besteht (fällig in 5 Tagen, Vorwarnzeit 7)
- **THEN** gelingt der Login ohne `pw_change_required`, und `GET /api/me` liefert `password_rotation` mit `due_at` in etwa 5 Tagen

#### Scenario: Vor der Vorwarnung
- **WHEN** ein Passwort seit 300 Tagen besteht
- **THEN** liefert `GET /api/me` kein `password_rotation`

#### Scenario: Fällig
- **WHEN** ein Passwort seit 400 Tagen besteht und der Nutzer sich mit korrektem Passwort anmeldet
- **THEN** gelingt der Login mit `pw_change_required`, jede Route außer `GET /api/me` und `POST /api/profile/password` antwortet mit 403 `password_change_required`, und nach dem Passwortwechsel trägt das nächste Token das Flag nicht mehr

#### Scenario: Laufende Sitzung wird fällig
- **WHEN** ein Konto mit gültigem Refresh-Token fällig wird und der Client `POST /api/auth/refresh` aufruft
- **THEN** enthält das neue Access-Token `pw_change_required`

#### Scenario: Verkürzte Fälligkeit wirkt sofort
- **WHEN** ein Admin die Fälligkeit auf 30 Tage setzt
- **THEN** bekommt der nächste Login eines Kontos mit 40 Tage altem Passwort ein Token mit `pw_change_required`

### Requirement: Manuelle Passwort-Rotation über /wartung

Das System SHALL der System-Rolle `admin` erlauben, über `POST /api/admin/password-rotation` (`{"comment": string, "mode": "warn"|"lock"}`, unbekannter Modus 400 `invalid_rotation_mode`) eine Rotation für **alle** Konten auszulösen, das eigene eingeschlossen. Betroffen SHALL jedes Konto sein, dessen Passwort zum Auslösezeitpunkt oder früher gesetzt wurde.

- `warn` („Sofort mit Puffer“): Die Vorwarnung SHALL sofort beginnen, die Fälligkeit mit Pflichtwechsel SHALL nach der eingestellten Vorwarnzeit folgen (wie bei der Altersregel).
- `lock` („Sofort“): Das Konto SHALL ohne Vorwarnung gesperrt sein. `POST /api/auth/login` SHALL bei korrektem Passwort mit HTTP 403 `{"error": "password_expired", "comment": …}` antworten und keine Session anlegen. Ein falsches Passwort SHALL weiterhin 401 liefern. `POST /api/auth/refresh` SHALL mit 401 antworten und die Refresh-Tokens löschen. Die Login-Seite SHALL auf „Passwort vergessen“ verweisen. Der Reset hebt die Sperre auf.

Der Kommentar (höchstens 500 Zeichen, sonst 400 `comment_too_long`) SHALL in Hinweis, Pflicht-Dialog und Sperr-Antwort mitgeliefert werden. Die Route SHALL `h.hub.Broadcast("password-rotation")` senden. Eingeloggte Clients SHALL darauf ihr Token erneuern und den Hinweis neu laden, damit Hinweis, Pflicht-Dialog bzw. Abmeldung sofort greifen.

`GET /api/admin/password-rotation` SHALL die wirksame Konfiguration (`max_age_days`, `warn_days`, `history`) und die jüngste Rotation (`mode`, `due_at`, Kommentar) mit der Zahl noch nicht erneuerter Konten (`pending_users`) liefern. Die Seite `/wartung` SHALL Kommentar und Modus erfassen und das Auslösen erst nach einer Bestätigung senden, die die Folgen nennt.

Der Server-Befehl `teamwerk password-rotation cancel [--db <pfad>]` SHALL die jüngste Rotation entfernen (Notausgang bei gestörtem Mailversand).

#### Scenario: Sofort mit Puffer
- **WHEN** ein Admin eine Rotation mit `mode=warn` und Kommentar auslöst
- **THEN** zeigt `GET /api/me` sofort `password_rotation` mit Kommentar und `due_at` nach der Vorwarnzeit; der Login gelingt ohne Flag, nach der Vorwarnzeit mit `pw_change_required`

#### Scenario: Sofort
- **WHEN** ein Admin eine Rotation mit `mode=lock` auslöst
- **THEN** antwortet der Login eines bestehenden Kontos mit HTTP 403 `password_expired` samt Kommentar, der Refresh mit 401, und nach einem Reset gelingt der Login wieder

#### Scenario: Kein Admin
- **WHEN** ein Nutzer ohne System-Rolle `admin` die Route aufruft
- **THEN** antwortet das System mit HTTP 403 und legt keine Rotation an

### Requirement: Anleitung beim Setzen eines Passworts

Jedes Formular, das ein neues Passwort setzt (Passwort ändern, Reset, Registrierung), SHALL unter dem Passwortfeld eine Checkliste anzeigen, die sich mit der Eingabe aktualisiert: Mindestlänge (Pflicht) sowie Groß- und Kleinbuchstaben, Ziffern und Sonderzeichen (Empfehlung), dazu den Hinweis auf die serverseitigen Regeln (keine eigenen Daten, keine früheren und keine verbreiteten Passwörter). Die Wiederholung des neuen Passworts SHALL direkt unter dem Feld „Neues Passwort“ stehen, Checkliste und Erklärung darunter. Daneben SHALL eine kurze, standardmäßig eingeklappte Erklärung („Warum und wie?“) stehen: warum ein regelmäßiger Wechsel sinnvoll ist, dass ein Passwort nirgendwo sonst verwendet werden soll, und die Merksatz-Methode (erster oder letzter Buchstabe jedes Worts eines nur selbst bekannten Satzes) mit einem Beispiel. Das Beispiel SHALL die Richtlinie des Servers bestehen.

#### Scenario: Checkliste folgt der Eingabe
- **WHEN** der Nutzer `A3.M2025hwdDeg!` eingibt
- **THEN** sind alle fünf Kriterien als erfüllt markiert

#### Scenario: Beispiel ist gültig
- **WHEN** das Merksatz-Beispiel als neues Passwort gesendet wird
- **THEN** akzeptiert der Server es (HTTP 204)
