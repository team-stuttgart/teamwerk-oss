# Sicherheit

TeamWERK verwaltet personenbezogene Daten von Vereinsmitgliedern, oft
Minderjährigen. Wir nehmen Sicherheitsmeldungen deshalb ernst.

## Eine Lücke melden

Bitte **kein öffentliches Issue**. Melde Schwachstellen über GitHubs
**Private Vulnerability Reporting** dieses Repositories
(Reiter „Security“ → „Report a vulnerability“). Die Meldung ist nur für die
Maintainer sichtbar.

Hilfreich sind: betroffene Version bzw. Commit, Schritte zum Nachvollziehen,
erwartete und tatsächliche Wirkung. Bitte keine echten Mitgliederdaten in die
Meldung kopieren.

Wir bestätigen den Eingang in der Regel innerhalb einer Woche, stimmen eine Frist
für die Veröffentlichung mit dir ab und nennen dich auf Wunsch im Release-Hinweis.

## Unterstützte Versionen

Sicherheitskorrekturen gibt es für den jeweils **neuesten Release** (Tag
`vX.Y.Z`). Betreibe deine Instanz deshalb aktuell; Migrationen sind additiv, ein
Update auf den neuesten Stand ist der vorgesehene Weg.

## Was im Modell bereits angelegt ist

- Bankdaten und SEPA-Mandate werden im Browser verschlüsselt; der Server hat
  keinen Schlüssel (Zero-Knowledge).
- Detail- und Mutationsrouten prüfen Rechte am Objekt; Tests in
  `internal/permissions` decken jede Route mit Pfad-ID ab.
- Uploads werden am Inhalt erkannt, nicht an Endung oder behauptetem Typ.

Eine Meldung, die eine dieser Annahmen widerlegt, ist besonders wertvoll.
