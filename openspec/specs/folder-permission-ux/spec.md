# folder-permission-ux Specification

## Purpose

Diese Spezifikation beschreibt die Capability `folder-permission-ux`. (Automatisch normalisiert; Purpose bei Bedarf verfeinern.)
## Requirements
### Requirement: Anzeigename statt User-ID in der Berechtigungsliste
Das System SHALL für `principal_type=user`-Einträge in `GET /api/folders/{id}/permissions` einen `display_name`-String im Response mitliefern (`VORNAME NACHNAME`), der aus der `users`-Tabelle stammt. Ist der Nutzer gelöscht oder nicht auffindbar, MUSS `display_name` auf `principal_ref` (die User-ID) zurückfallen. Das Frontend MUSS diesen Namen anstelle der rohen User-ID darstellen.

#### Scenario: Berechtigung für existierenden User wird mit Name angezeigt
- **WHEN** `GET /api/folders/{id}/permissions` gibt einen Eintrag mit `principal_type=user, principal_ref="42"` zurück
- **THEN** enthält der Response-Eintrag `display_name: "Max Mustermann"` und das Frontend zeigt „Person: Max Mustermann" statt „Person (User-ID): 42"

#### Scenario: Berechtigung für gelöschten User fällt auf ID zurück
- **WHEN** `principal_type=user, principal_ref="99"` und User 99 existiert nicht mehr in der DB
- **THEN** ist `display_name: "99"` und das Frontend zeigt die ID

### Requirement: Team-scoped Nutzer-Picker beim Hinzufügen von User-Berechtigungen
Das System SHALL in der `PermissionsModal`-Komponente für den `principal_type=user`-Fall ein Dropdown (`<select>`) anstelle des Freitext-Inputs rendern. Das Dropdown MUSS ausschließlich Nutzer enthalten, die der anfragende Nutzer gemäß der bestehenden Teamsichtbarkeits-Logik sehen darf. Beim Absenden MUSS die ausgewählte User-ID als `principal_ref` übermittelt werden.

Die Sichtbarkeitsregel für `GET /api/users/picker` lautet:
- `role=admin` oder `club_function=vorstand`: alle Nutzer (`SELECT … FROM users`)
- Alle anderen: Nutzer, die in mindestens einem Team sichtbar sind, das der Aufrufer in der aktiven Saison über `user_accessible_teams` erreicht — d.h. Trainer, Spieler und Elternteile dieser Teams (identisch mit der Logik in `GET /api/teams/{id}/roster`)

#### Scenario: Admin sieht alle Nutzer im Picker
- **WHEN** ein Admin `GET /api/users/picker` aufruft
- **THEN** erhält er alle Nutzer des Systems sortiert nach Name

#### Scenario: Spieler sieht nur Nutzer seiner Teams
- **WHEN** ein Spieler U in Team T ist und `GET /api/users/picker` aufruft
- **THEN** enthält die Liste genau die Trainer, Spieler und Elternteile aller Teams, in denen U oder seine Kinder in der aktiven Saison eingetragen sind; Nutzer anderer Teams erscheinen nicht

#### Scenario: Elternteil sieht Teams seiner Kinder
- **WHEN** ein Elternteil E via `family_links` mit Mitglied M (in Team T) verknüpft ist und `GET /api/users/picker` aufruft
- **THEN** enthält die Liste die Nutzer aus Team T (Trainer, Spieler, Elternteile)

#### Scenario: Dropdown zeigt sichtbare Nutzer nach Name sortiert
- **WHEN** Nutzer wählt `principal_type=user` im Berechtigungen-Formular
- **THEN** erscheint ein `<select>` mit den erlaubten Nutzern sortiert nach Name; kein Freitext-Input

#### Scenario: Ausgewählter Name wird als ID gespeichert
- **WHEN** Nutzer wählt „Anna Beispiel" (user_id=7) und klickt „Hinzufügen"
- **THEN** sendet der POST-Request `principal_ref: "7"` ans Backend

#### Scenario: Nicht eingeloggte Nutzer werden abgewiesen
- **WHEN** ein nicht authentifizierter Request an `GET /api/users/picker` geht
- **THEN** antwortet das Backend mit 401

### Requirement: Mannschafts-Auswahl im Berechtigungsdialog

Das Typ-Dropdown in `PermissionsModal` SHALL zusätzlich zu `Alle Nutzer`, `Rolle`,
`Vereinsfunktion` und `Person` die Einträge **„Team"** (`team`) und **„Eltern"**
(`team_parents`) anbieten. Für beide Typen MUSS dasselbe zweite Dropdown erscheinen, das die
Kaderteams der aktiven Saison zur Auswahl stellt — analog zu den bestehenden bedingten Dropdowns
für `Rolle`, `Vereinsfunktion` und `Person`. Die Struktur des Dialogs bleibt im Übrigen unverändert;
es kommen keine zusätzlichen Bedienelemente hinzu.

Datenquelle ist `GET /api/teams/names` (aktive Saison, `teams.is_active = 1`), beschriftet mit dem
Kurznamen aus `buildTeamShortNames` („mA1", „mA2", „wB"). Die Liste MUSS wie der bestehende
Nutzer-Picker erst beim Wechsel auf einen der beiden Typen geladen werden. Beim Absenden MUSS die
`teams.id` als `principal_ref` übermittelt werden. Solange keine Mannschaft gewählt ist, bleibt der
Absende-Button deaktiviert.

#### Scenario: Team-Typ blendet die Mannschaftsauswahl ein
- **WHEN** ein Nutzer im Typ-Dropdown „Team" wählt
- **THEN** erscheint ein zweites `<select>` mit den Kaderteams der aktiven Saison, beschriftet mit
  ihren Kurznamen
- **THEN** ist der Button „Hinzufügen" deaktiviert, solange keine Mannschaft gewählt ist

#### Scenario: Eltern-Typ nutzt dieselbe Mannschaftsauswahl
- **WHEN** ein Nutzer im Typ-Dropdown „Eltern" wählt
- **THEN** erscheint dasselbe Mannschafts-Dropdown wie bei „Team"

#### Scenario: Gewählte Mannschaft wird als ID gespeichert
- **WHEN** ein Nutzer „Eltern" und die Mannschaft „mA1" (`teams.id = 7`) wählt, „Lesen" ankreuzt
  und absendet
- **THEN** sendet der POST-Request `principal_type: "team_parents"` und `principal_ref: "7"`

#### Scenario: Team-Eintrag wird mit Kurznamen dargestellt
- **WHEN** die Berechtigungsliste einen Eintrag mit `principal_type=team, principal_ref="7"`
  enthält und die Mannschaftsliste geladen ist
- **THEN** zeigt die Liste „Team: mA1"; für `team_parents` entsprechend „Eltern: mA1"

#### Scenario: Fallback ohne geladene Mannschaftsliste
- **WHEN** die Mannschaftsliste (noch) nicht geladen ist
- **THEN** zeigt die Liste den vom Server gelieferten `display_name` (Langname der Mannschaft aus
  `teams.name`), ersatzweise die rohe `principal_ref`

### Requirement: Eigentümer als nicht löschbarer Eintrag in der Berechtigungsliste

`GET /api/folders/{id}/permissions` SHALL der Liste einen synthetischen Eintrag voranstellen, der
den Ersteller des Ordners (`file_folders.created_by`) mit `principal_type: "owner"`, `id: 0`,
`can_read: true` und `can_write: true` ausweist. `display_name` MUSS `VORNAME NACHNAME` des
Erstellers enthalten und bei nicht auflösbarem Nutzer auf die User-ID zurückfallen.

Das Frontend MUSS diesen Eintrag ohne Löschen-Schaltfläche und als Eigentümer erkennbar darstellen.
Ohne ihn wäre das stärkste Recht am Ordner das einzige, das in keiner Oberfläche sichtbar ist.

#### Scenario: Eigentümer erscheint in der Liste
- **WHEN** ein Berechtigter `GET /api/folders/{id}/permissions` für einen von Nutzer F angelegten
  Ordner aufruft
- **THEN** enthält die Antwort als ersten Eintrag
  `{id: 0, principal_type: "owner", display_name: "<Name von F>", can_read: true, can_write: true}`

#### Scenario: Eigentümer-Eintrag ist nicht löschbar
- **WHEN** die Berechtigungsliste im Frontend gerendert wird
- **THEN** trägt die Eigentümer-Zeile keine Löschen-Schaltfläche

#### Scenario: Unauflösbarer Ersteller fällt auf die ID zurück
- **WHEN** der in `created_by` hinterlegte Nutzer nicht mehr auflösbar ist
- **THEN** enthält `display_name` die User-ID

## Test-Anforderungen

- Route `GET /api/folders/{id}/permissions`: display_name im Response für user-Einträge vorhanden
- Route `GET /api/users/picker`: Admin sieht alle; Spieler sieht nur Team-Nutzer; 401 ohne Auth
