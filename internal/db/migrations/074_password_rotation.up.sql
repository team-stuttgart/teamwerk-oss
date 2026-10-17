-- Passwort-Rotation (passwort-rotation).
-- password_changed_at: Zeitpunkt der letzten Passwort-Setzung. NULL fällt im Code
-- auf users.created_at zurück, damit kein INSERT-Pfad die Spalte kennen muss.
-- Bestandskonten mit Passwort starten mit „jetzt" — die erste altersbedingte
-- Rotation fällt so ein Intervall nach dem Deploy, nicht sofort.
-- Additiv: das Vorgänger-Binary ignoriert Spalte und Tabellen.

ALTER TABLE users ADD COLUMN password_changed_at DATETIME;
UPDATE users SET password_changed_at = CURRENT_TIMESTAMP WHERE password <> '';

-- Frühere bcrypt-Hashes für die Wiederverwendungs-Sperre. Der Handler hält je
-- Nutzer nur PASSWORD_HISTORY-1 Einträge (der aktuelle steht in users.password).
CREATE TABLE password_history (
    id         INTEGER  PRIMARY KEY AUTOINCREMENT,
    user_id    INTEGER  NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    hash       TEXT     NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_password_history_user ON password_history(user_id, id);

-- Einstellungen der Rotation, änderbar unter /wartung: Fälligkeit in Tagen
-- (0 = altersbedingte Rotation aus) und Vorwarnzeit davor.
INSERT OR IGNORE INTO system_settings (key, value) VALUES ('password_max_age_days', '365');
INSERT OR IGNORE INTO system_settings (key, value) VALUES ('password_warn_days', '7');

-- Manuell (über /wartung) ausgelöste Rotationen. Betroffen ist jedes Konto,
-- dessen Passwort zum Auslösezeitpunkt oder früher gesetzt wurde.
-- mode 'warn': Vorwarnung ab created_at, Pflichtwechsel ab due_at.
-- mode 'lock': Sperre ab created_at (due_at = created_at), Rückweg per Mail.
CREATE TABLE password_rotations (
    id           INTEGER  PRIMARY KEY AUTOINCREMENT,
    triggered_by INTEGER  REFERENCES users(id) ON DELETE SET NULL,
    comment      TEXT     NOT NULL DEFAULT '' CHECK (length(comment) <= 500),
    mode         TEXT     NOT NULL CHECK (mode IN ('warn', 'lock')),
    due_at       DATETIME NOT NULL,
    created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
