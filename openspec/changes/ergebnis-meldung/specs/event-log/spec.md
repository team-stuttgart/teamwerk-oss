## MODIFIED Requirements

### Requirement: Vollständiger Event-Log je Nutzer

Das System SHALL jede über `notify.Send` versandte Meldung als Zeile in `user_events` festhalten — eine Zeile je Empfänger, geschrieben aus der **ungefilterten** Empfängerliste, bevor Push- oder Email-Präferenzen ausgewertet werden.

Der Log SHALL für jede Kategorie außer `chat` eine **Obermenge** der tatsächlich zugestellten Pushes sein. Ein Nutzer, der Push für eine Kategorie abgeschaltet hat, keine Push-Subscription besitzt oder dessen Push am Transport scheitert, SHALL die Meldung dennoch im Log vorfinden.

Eine Zeile SHALL `category`, `title`, `body`, `url`, `created_at` und `seen_at` tragen. `category` SHALL auf die Nicht-Chat-Kategorien beschränkt sein (`games`, `trainings`, `duties`, `duty_reminders`, `carpooling`, `membership`, `operativ`, `sonstiges`, `admin`, `ergebnisse_eigene`, `ergebnisse_verein`).

Der Log SHALL **keine** Fremdschlüssel auf Domänen-Objekte tragen. Die Meldung wird zum Sendezeitpunkt eingefroren, weil die referenzierten Objekte (gelöschte Termine, entfernte Dienst-Slots) danach nicht mehr existieren — genau die Fälle, in denen Nachlesen am wichtigsten ist. `url` ist ein Sprungziel und DARF ins Leere zeigen.

#### Scenario: Meldung erreicht alle Empfänger im Log

- **WHEN** ein Trainer einen Termin ändert, der 12 Team-Mitglieder betrifft
- **THEN** entstehen 12 `user_events`-Zeilen, je eine pro Mitglied
- **THEN** tragen alle dieselbe `category`, `title`, `body` und `url`

#### Scenario: Push abgeschaltet, Log trotzdem vollständig

- **WHEN** ein Empfänger `push_enabled=0` für die Kategorie hat
- **THEN** erhält er keine Push Notification
- **THEN** existiert dennoch seine `user_events`-Zeile

#### Scenario: Keine Push-Subscription, Log trotzdem vollständig

- **WHEN** ein Empfänger keine Zeile in `push_subscriptions` hat (Berechtigung nie erteilt, iOS nicht als PWA installiert)
- **THEN** existiert dennoch seine `user_events`-Zeile

#### Scenario: Chat schreibt nicht in den Log

- **WHEN** eine Chat-Nachricht oder eine Mitteilung versandt wird
- **THEN** entsteht keine `user_events`-Zeile — Chat läuft über `push.SendToUserWithBadge` und hat eigene Ungelesen-Zähler

#### Scenario: Ergebnis-Kategorien sind speicherbar

- **WHEN** eine Ergebnis-Meldung in der Kategorie `ergebnisse_eigene` oder `ergebnisse_verein` versandt wird
- **THEN** entstehen die `user_events`-Zeilen ohne CHECK-Fehler
