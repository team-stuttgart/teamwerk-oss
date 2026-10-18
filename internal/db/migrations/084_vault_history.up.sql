-- Tresor-Historie: jede Rotation legt die bisherige Konfiguration ab. Der
-- Server kann im Zero-Knowledge-Modell nicht prüfen, ob der Rotierende die
-- Passphrase kennt; ohne Historie machte ein Inhaber von finanzen:write mit
-- einer Rotation die Bankdaten des Vereins unwiederbringlich unlesbar. Alle
-- Werte sind nicht geheim (der private Schlüssel ist passphrase-verschlüsselt).
CREATE TABLE vault_history (
    id                    INTEGER   PRIMARY KEY AUTOINCREMENT,
    group_public_key      TEXT,
    group_private_key_enc TEXT,
    vorstand_kdf_salt     TEXT,
    vorstand_key_check    TEXT,
    replaced_at           TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
