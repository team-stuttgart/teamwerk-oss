-- Verbrauchte Refresh-Tokens (nur Hash) für die Reuse-Erkennung: taucht ein
-- bereits rotiertes Token wieder auf, hat es jemand kopiert. Dann enden alle
-- Sitzungen des Kontos. Einträge leben so lange wie ein Refresh-Token (7 Tage),
-- der Scheduler räumt sie ab.
CREATE TABLE refresh_token_reuse (
    token_hash TEXT     PRIMARY KEY,
    user_id    INTEGER  NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    used_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
