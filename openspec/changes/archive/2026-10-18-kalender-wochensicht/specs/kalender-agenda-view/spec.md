## REMOVED Requirements

### Requirement: Agenda-Liste auf Mobile
**Reason**: Ersetzt durch die Wochensicht (`kalender-wochensicht`), die auf Mobile ohnehin eine Tagesliste zeigt. Die Monats-Agenda war im Code nicht (mehr) umgesetzt.
**Migration**: keine; Requirements „Tagesliste auf dem Handy“ in `kalender-wochensicht`.

### Requirement: Event-Karte Spiel
**Reason**: Karteninhalt ist in `kalender-wochensicht` („Spielkarte“) neu und umfassender festgelegt.
**Migration**: keine.

### Requirement: Event-Karte Training
**Reason**: Karteninhalt ist in `kalender-wochensicht` („Trainingskarte“) neu festgelegt.
**Migration**: keine.

### Requirement: Monatswechsel-Navigation
**Reason**: Der Kalender kennt keinen Monat mehr, nur noch Wochen.
**Migration**: Wochen-Navigation in `kalender-wochensicht`.

### Requirement: FAB für Admins und Trainer
**Reason**: Im Code nicht umgesetzt; Anlegen läuft über die Kopfzeile und das [+] je Tag.
**Migration**: keine.

### Requirement: Leerzustand
**Reason**: Leere Tage erscheinen je Tag als „Keine Termine“ (`kalender-wochensicht`), ein Monats-Leerzustand entfällt.
**Migration**: keine.
