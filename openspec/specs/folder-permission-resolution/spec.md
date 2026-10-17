# folder-permission-resolution Specification

## Purpose

Diese Spezifikation beschreibt die Capability `folder-permission-resolution`. (Automatisch normalisiert; Purpose bei Bedarf verfeinern.)
## Requirements
### Requirement: Nearest-Ancestor-Wins Berechtigungsauflösung
Das System SHALL die Zugriffsrechte auf einen Ordner ausschließlich anhand der Berechtigungen des nächsten Vorfahren (inkl. des Ordners selbst) bestimmen, der eigene Berechtigungseinträge besitzt. Berechtigungen weiter entfernter Vorfahren MÜSSEN ignoriert werden, sobald ein näherer Vorfahre eigene Einträge hat. Ein Ordner ohne Berechtigungseinträge an keiner Stelle seiner Vorfahren-Kette gilt als nicht zugänglich.

#### Scenario: Unterordner mit eigenen Regeln schlägt Elternregel
- **WHEN** ein Elternordner `everyone: can_read=true` hat und ein Unterordner `role=vorstand: can_read=true` hat
- **THEN** darf ein Standard-Nutzer (kein Vorstand) den Unterordner NICHT lesen (403)

#### Scenario: Unterordner ohne eigene Regeln erbt vom Elternordner
- **WHEN** ein Elternordner `everyone: can_read=true` hat und ein Unterordner keine eigenen Berechtigungen hat
- **THEN** darf ein beliebiger eingeloggter Nutzer den Unterordner lesen (200)

#### Scenario: Unterordner ohne Regeln erbt vom nächsten Vorfahren mit Regeln
- **WHEN** Root `everyone: can_read=true` hat, Kind keine Regeln, Enkel keine Regeln
- **THEN** darf ein beliebiger eingeloggter Nutzer den Enkel lesen (200)

#### Scenario: Restriktiver Unterordner, sein Kind erbt Restriktion
- **WHEN** Elternordner `club_function=vorstand: can_read=true`, Unterordner A hat eigene Regeln für Vorstand, Unterordner A/B hat keine eigenen Regeln
- **THEN** erbt A/B von A (nur Vorstand darf lesen); Elternregel spielt keine Rolle mehr

#### Scenario: Ordner ohne jegliche Vorfahren-Regeln ist nicht zugänglich
- **WHEN** weder der Ordner noch eines seiner Vorfahren Berechtigungseinträge hat
- **THEN** erhält jeder Nicht-Admin-Nutzer 403

#### Scenario: Admin hat immer Vollzugriff
- **WHEN** ein Nutzer `role=admin` hat
- **THEN** darf er jeden Ordner lesen und schreiben, unabhängig von Berechtigungseinträgen

### Requirement: Family-Context für club_function-Berechtigungen
Das System SHALL einem Nutzer Lesezugriff auf einen Ordner gewähren, wenn der Ordner `principal_type=club_function` mit einem bestimmten Wert hat und der Nutzer über `family_links` mit einem Mitglied verknüpft ist, dessen Nutzerkonto diese Vereinsfunktion trägt — auch wenn der anfragende Nutzer selbst diese Funktion nicht hat.

#### Scenario: Elternteil liest Spieler-Ordner über family_links
- **WHEN** Ordner hat `club_function=spieler: can_read=true` und Nutzer U ist via `family_links` mit Mitglied M verknüpft, dessen User-Account `club_function=spieler` hat
- **THEN** darf Nutzer U den Ordner lesen (200)

#### Scenario: Nutzer ohne family_links zur gesuchten Funktion hat keinen Zugriff
- **WHEN** Ordner hat `club_function=spieler: can_read=true` und Nutzer U hat selbst nicht `club_function=spieler` und hat keine family_links zu einem Spieler
- **THEN** erhält Nutzer U 403

### Requirement: Family-Context für user-ID-Berechtigungen
Das System SHALL einem Nutzer Lesezugriff auf einen Ordner gewähren, wenn der Ordner `principal_type=user` mit einer bestimmten User-ID hat und der anfragende Nutzer über `family_links` mit einem Mitglied verknüpft ist, dessen `user_id` dieser ID entspricht.

#### Scenario: Elternteil liest Ordner der explizit für sein Kind freigegeben ist
- **WHEN** Ordner hat `user=42: can_read=true` und Nutzer P ist via `family_links` mit Mitglied M verknüpft, dessen `user_id=42`
- **THEN** darf Nutzer P den Ordner lesen (200)

#### Scenario: Elternteil ohne Verknüpfung zu User 42 hat keinen Zugriff
- **WHEN** Ordner hat `user=42: can_read=true` und Nutzer P hat keine family_links zu User 42
- **THEN** erhält Nutzer P 403

### Requirement: Eigentümer-Vorrang vor der Pfad-Auflösung

Das System SHALL einem Nutzer `can_read` **und** `can_write` auf einen Ordner gewähren, wenn seine
`user_id` in `file_folders.created_by` des Ordners **oder eines beliebigen Vorfahren** im Pfad zur
Wurzel steht. Diese Prüfung MUSS **vor** der Nearest-Ancestor-Auflösung erfolgen und diese
kurzschließen; sie ist unabhängig davon, welche Berechtigungseinträge auf dem Ordner oder seinen
Vorfahren existieren.

Das Recht ist absolut und unbefristet: Es besteht unabhängig von System-Rolle, Vereinsfunktionen
und ACL-Einträgen fort und endet nur, wenn `file_folders.created_by` geändert wird.

Da `file_folders.created_by` `NOT NULL` ist und für jeden bestehenden Ordner gefüllt, wirkt diese
Regel ohne Datenmigration rückwirkend auf alle Bestandsordner.

#### Scenario: Ersteller vergibt Rechte an eine andere Person und behält seine eigenen
- **WHEN** Nutzer F einen Unterordner anlegt (dessen Elternordner ihm `can_write` gewährt), auf
  diesem Ordner keine weiteren Berechtigungseinträge existieren, und er anschließend
  `POST /api/folders/{id}/permissions` mit `principal_type=user, principal_ref=<B>, can_read=1,
  can_write=1` aufruft
- **THEN** liefert die Auflösung für Nutzer F weiterhin `can_read=true, can_write=true`
- **THEN** erscheint der Ordner weiterhin in `GET /api/folders/{parent}/contents` für Nutzer F
- **THEN** darf Nutzer F `GET /api/folders/{id}/permissions` weiterhin aufrufen (200)

#### Scenario: Ersteller ohne jeden passenden ACL-Eintrag behält Vollzugriff
- **WHEN** der Ordner ausschließlich Berechtigungseinträge besitzt, die auf den Ersteller nicht
  zutreffen (weder `everyone`, noch seine Rolle, Vereinsfunktion oder User-ID)
- **THEN** liefert die Auflösung für den Ersteller `can_read=true, can_write=true`

#### Scenario: Eigentümerrecht gilt im gesamten Unterbaum
- **WHEN** Nutzer F Ordner X angelegt hat und Nutzer B darin den Unterordner X/Y anlegt, dessen
  einziger Berechtigungseintrag `user=<B>` lautet
- **THEN** liefert die Auflösung für Nutzer F auch auf X/Y `can_read=true, can_write=true`

#### Scenario: Eigentümerrecht überlebt den Verlust der Vereinsfunktion
- **WHEN** Nutzer F einen Ordner angelegt hat, während er die Vereinsfunktion `trainer` besaß, und
  ihm diese Funktion später entzogen wird
- **THEN** liefert die Auflösung für Nutzer F auf diesem Ordner weiterhin
  `can_read=true, can_write=true`

#### Scenario: Fremder Nutzer erhält kein Eigentümerrecht
- **WHEN** Nutzer G weder Ersteller des Ordners noch eines Vorfahren ist und kein
  Berechtigungseintrag auf ihn zutrifft
- **THEN** liefert die Auflösung `can_read=false, can_write=false`

#### Scenario: Anti-Eskalation erlaubt dem Eigentümer das Vergeben von Rechten
- **WHEN** der Ersteller eines Ordners `POST /api/folders/{id}/permissions` mit `can_write=1`
  aufruft, obwohl kein ACL-Eintrag ihm selbst Rechte gewährt
- **THEN** wird der Eintrag gespeichert (201), weil die Eskalationsprüfung auf derselben
  Auflösung basiert

### Requirement: Auflösung der Principal-Typen `team` und `team_parents`

Das System SHALL die Principal-Typen `team` und `team_parents` unterstützen. `principal_ref` ist in
beiden Fällen eine `teams.id` als Text. Die Zugehörigkeit MUSS **bei jedem Zugriff** gegen den
Kader der **aktiven Saison** (`seasons.is_active = 1`) aufgelöst werden; es darf keine
Personenliste zum Zeitpunkt der Rechtevergabe eingefroren werden.

- `team` matcht einen Nutzer, wenn sein Mitglieds-Datensatz in der aktiven Saison in einem Kader
  dieser Mannschaft als Spieler (`kader_members`), als erweiterter Kader
  (`kader_extended_members`) **oder** als Trainer (`kader_trainers`) geführt wird.
- `team_parents` matcht einen Nutzer, wenn er über `family_links` mit einem Mitglied verknüpft ist,
  das in der aktiven Saison in einem Kader dieser Mannschaft als Spieler oder erweiterter Kader
  geführt wird. Trainer-Verknüpfungen zählen für `team_parents` nicht.

Existiert keine aktive Saison, matchen `team`- und `team_parents`-Einträge niemanden
(Fail-Closed). Kader ohne `team_id` (Trainingsgruppen) sind über diese Typen nicht adressierbar.

#### Scenario: Spieler der Mannschaft erhält Zugriff
- **WHEN** ein Ordner den Eintrag `team=<T>: can_read=1` hat und Nutzer S in der aktiven Saison
  über `kader_members` im Kader der Mannschaft T geführt wird
- **THEN** darf Nutzer S den Ordner lesen (200)

#### Scenario: Trainer der Mannschaft erhält Zugriff über den Team-Eintrag
- **WHEN** ein Ordner den Eintrag `team=<T>: can_read=1, can_write=1` hat und Nutzer C in der
  aktiven Saison über `kader_trainers` im Kader der Mannschaft T geführt wird
- **THEN** darf Nutzer C den Ordner lesen und beschreiben

#### Scenario: Erweiterter Kader zählt als Team-Mitglied
- **WHEN** ein Ordner den Eintrag `team=<T>: can_read=1` hat und Nutzer E in der aktiven Saison
  über `kader_extended_members` im Kader der Mannschaft T geführt wird
- **THEN** darf Nutzer E den Ordner lesen (200)

#### Scenario: Elternteil erhält keinen Zugriff über den Team-Eintrag
- **WHEN** ein Ordner ausschließlich den Eintrag `team=<T>: can_read=1` hat und Nutzer P lediglich
  über `family_links` mit einem Spieler der Mannschaft T verknüpft ist
- **THEN** erhält Nutzer P HTTP 403

#### Scenario: Elternteil erhält Zugriff über den Eltern-Eintrag
- **WHEN** ein Ordner den Eintrag `team_parents=<T>: can_read=1` hat und Nutzer P über
  `family_links` mit einem Mitglied verknüpft ist, das in der aktiven Saison im Kader der
  Mannschaft T geführt wird
- **THEN** darf Nutzer P den Ordner lesen (200)

#### Scenario: Spieler erhält keinen Zugriff über den Eltern-Eintrag
- **WHEN** ein Ordner ausschließlich den Eintrag `team_parents=<T>: can_read=1` hat und Nutzer S
  Spieler der Mannschaft T ist, ohne selbst Elternteil eines Kadermitglieds zu sein
- **THEN** erhält Nutzer S HTTP 403

#### Scenario: Mitglied einer anderen Mannschaft erhält keinen Zugriff
- **WHEN** ein Ordner den Eintrag `team=<T>: can_read=1` hat und Nutzer S ausschließlich im Kader
  der Mannschaft U geführt wird
- **THEN** erhält Nutzer S HTTP 403

#### Scenario: Kaderwechsel wirkt ohne Änderung der Berechtigung
- **WHEN** ein Ordner den Eintrag `team=<T>: can_read=1` hat und Nutzer S nachträglich aus dem
  Kader der Mannschaft T entfernt wird
- **THEN** erhält Nutzer S beim nächsten Zugriff HTTP 403, ohne dass der Berechtigungseintrag
  geändert wurde

#### Scenario: Kader einer inaktiven Saison zählt nicht
- **WHEN** ein Ordner den Eintrag `team=<T>: can_read=1` hat und Nutzer S nur im Kader der
  Mannschaft T einer **nicht** aktiven Saison geführt wird
- **THEN** erhält Nutzer S HTTP 403

### Requirement: Einheitliche Auflösungsfunktion

Das System SHALL die Ordner-Rechteauflösung an genau einer Stelle implementieren
(`policy.FolderAccess`). Alle Routen unter `/api/folders/*` und `/api/files/*` MÜSSEN diese
Funktion verwenden; eine zweite, parallele Implementierung darf nicht existieren.

#### Scenario: Alle Ordner-Routen liefern dieselbe Entscheidung
- **WHEN** derselbe Nutzer denselben Ordner über `GET /api/folders/{id}/contents` und über
  `GET /api/folders` (Wurzelliste) bzw. eine Mutations-Route erreicht
- **THEN** ist die zugrundeliegende Lese-/Schreib-Entscheidung in allen Fällen identisch

## Test-Anforderungen

- `resolveAccess`: TestResolveAccess_NearestAncestorWins (Unterordner-Regel schlägt Eltern-Regel)
- `resolveAccess`: TestResolveAccess_InheritFromParent (Unterordner ohne Regeln erbt)
- `resolveAccess`: TestResolveAccess_NoRulesAnywhere (kein Zugriff ohne Einträge)
- `resolveAccess`: TestResolveAccess_FamilyContext_ClubFunction (Elternteil via club_function)
- `resolveAccess`: TestResolveAccess_FamilyContext_UserID (Elternteil via user-ID)
- Route `GET /api/folders/{id}/contents`: TestFolderContents_RestrictedSubfolder (403 für Standard-User)
