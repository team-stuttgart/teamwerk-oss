## MODIFIED Requirements

### Requirement: Gruppen-Konversation für alle Mitglieder löschen

Das System SHALL dem Ersteller erlauben, eine Gruppen-Konversation samt aller Nachrichten endgültig zu entfernen, per `DELETE /api/chat/conversations/{id}/everyone`. Diese Operation ist unwiderruflich und löscht die Datensätze hart (FK-Cascade auf `messages`, `message_reactions`, `message_read_marks`, `conversation_members`). Direct-Konversationen können hier nicht gelöscht werden.

#### Scenario: Ersteller löscht Gruppe für alle

- **WHEN** der Ersteller `DELETE /api/chat/conversations/{id}/everyone` aufruft
- **THEN** wird die Zeile in `conversations` und per Cascade alle abhängigen Daten gelöscht
- **THEN** erhalten alle vorherigen aktiven Mitglieder ein SSE-Event `chat:conv-deleted:<conversationId>`
- **THEN** antwortet der Server mit HTTP 204

#### Scenario: Nicht-Ersteller versucht für-alle-Löschung

- **WHEN** ein Mitglied (nicht Ersteller) `DELETE /api/chat/conversations/{id}/everyone` aufruft
- **THEN** antwortet der Server mit HTTP 403

#### Scenario: Versuch auf Direct-Konversation

- **WHEN** ein User `DELETE /api/chat/conversations/{id}/everyone` auf eine Direct-Konversation aufruft
- **THEN** antwortet der Server mit HTTP 400
