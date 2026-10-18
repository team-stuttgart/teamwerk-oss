# Finanzen: SEPA-XML, Beitragslauf, Bankdaten-Tresor

> Nicht per `@` importiert — lesen, bevor du hier arbeitest: `web/src/lib/sepaXml.ts`/`sepa.ts`/`bankCrypto.ts`/`crypto.ts`, `VaultContext`, `/admin/beitragslauf`, `internal/beitragslauf`, `PUT /api/members/{id}/bank-details`, `clubs.sepa_*`.

## Modell B (Krypto)

**Bank-/SEPA-PII (Zero-Knowledge, clientseitig verschlüsselt — Modell B):** Mitglieds-Bankdaten (`member_sensitive.ciphertext` + `dek_enc_vorstand`), Vereins-SEPA-Stammdaten (`clubs.sepa_ciphertext`/`sepa_dek_enc`), `member_change_drafts` mit `field_name='bankdaten'` (Envelope im `new_value`) und SEPA-Mandat-PDFs (Datei-Blob + `members.sepa_mandat_dek_enc`) werden **im Browser** verschlüsselt; der **Server sieht nie Klartext und besitzt keinen Entschlüsselungsschlüssel**.
- **Krypto:** asymmetrisches Vereins-Keypair (RSA-OAEP). Der öffentliche Schlüssel (`clubs.group_public_key`, via `GET /api/encryption-pubkey`, nicht geheim) wrappt pro Datensatz einen zufälligen AES-GCM-DEK → **jeder** kann schreiben (Mitglied/Eltern/Beitritt). Der private Schlüssel liegt `AES-GCM(PKCS8, PBKDF2(passphrase))`-verschlüsselt (`clubs.group_private_key_enc`) und entschlüsselt nur mit der geteilten Tresor-Passphrase (`vorstand`/`kassierer`) → **nur die Finance-Gruppe liest**. Frontend: `web/src/lib/crypto.ts` (Primitive) + `bankCrypto.ts` (Envelope) + `VaultContext` (entsperrter Privatschlüssel, sessionStorage, 30-min-Timeout).
- **Server-Regeln:** Schreib-Routen nehmen `{*_ciphertext, *_dek_enc}` entgegen und **lehnen Klartext-Bankfelder mit 400 ab**; Lese-Routen liefern den Envelope nur an admin/vorstand/kassierer (kein Server-Decrypt; kein `policy.CanDecryptBankData` mehr). Eigentümer/Eltern lesen Bankdaten **nicht** zurück (G2). IBAN-Validierung clientseitig (`web/src/lib/sepa.ts`); SEPA-`pain.008` baut der Browser des Kassierers (`web/src/lib/sepaXml.ts`, `POST /api/fee-run/export-data` liefert nur Ciphertext).
- **Modellgrenze:** schützt gegen passive Kompromittierung (Backup/Snapshot/Hoster/Admin), **nicht** gegen aktiv bösartigen Server (liefert das JS aus) oder Endgerät. Kein Recovery — Passphrase-Verlust = Datenverlust. Der Server hält **keinen** Entschlüsselungsschlüssel mehr: `internal/crypto` enthält nur noch `IsClientEncryptedBytes` (Client-Magic-Erkennung beim Upload); die frühere Brücke (`Decrypt`/`DecryptBytes`, `FIELD_ENCRYPTION_KEY`) wurde nach der Bestandsmigration entfernt.

## Gotchas

**SEPA-XML-Schema (pain.008.001.08):** Verpflichtend ist das aktuelle **DK-TVS** — konkret welche Version, Herkunft und Upgrade-Prozess siehe `web/src/lib/__schemas__/README.md` (Single Source of Truth). Jede Änderung an `web/src/lib/sepaXml.ts` wird von `web/src/lib/sepaXml.xsd.test.ts` mechanisch gegen dieses Schema geprüft (Vitest shell-outet `xmllint`). Lokal ohne `xmllint` (libxml2) skippt der Test mit sichtbarem Hinweis; im CI-Gate (`.github/workflows/ci.yml`) ist `libxml2-utils` verpflichtend installiert und die Env-Var `TEAMWERK_REQUIRE_XSD=1` sorgt dafür, dass fehlendes xmllint dort hart fällt statt still zu skippen. **Bank-relevante Härtungen im Generator** (weil DK-TVS strenger als ISO-XSD): `<Nm>` auf 70 Zeichen begrenzt (Debtor/Creditor/InitgPty, Truncation-Events werden als `warnings` an den Aufrufer zurückgegeben — Kassierer bestätigt vor Download), `<Ustrd>` auf 140, `<PstlAdr>` all-or-nothing (weglassen wenn `city` fehlt, sonst mit `<TwnNm>` + `<Ctry>`), `<DtOfSgntr>` fällt bei fehlendem Mandatsdatum auf `DEFAULT_MANDAT_DATUM` (Kommentar in `sepaXml.ts` dokumentiert Trade-off), `betragCent <= 0` wirft (kein Silent-Math-Abs).

**SEPA-Beitragslauf:** `/admin/beitragslauf` (`vorstand`, `kassierer`, `admin`). Bewusst einfach: **keine monatsgenaue Pro-rata-Berechnung**, Fälligkeit **immer 01.07.** der Saison, alle Lastschriften **RCUR** (keine FRST), Spieler gelten als Kinder. **Exakte Halbierung (`betrag_cent / 2`)** statt vollem Beitrag, wenn eine von drei Bedingungen greift (Ermäßigungen stapeln **nicht**, Priorität in dieser Reihenfolge): (1) Saison ist `seasons.is_inaugural` (erstes Abrechnungsjahr des Vereins, einmalig → **alle** halb); (2) `members.join_date` liegt im Saisonfenster `[start_date, end_date]` (unterjähriger Eintritt); (3) `members.status='ausgetreten'` **und** `members.exit_date` im Saisonfenster (unterjähriger Austritt). Unterjährige Austritte werden — abweichend von extern/anwaerter — **wieder in den Lauf einbezogen** (Kategorie aus `home_club_id` wie aktiv, halbiert); früher Ausgetretene bleiben unsichtbar. `members.join_date` ist Pflichtfeld (Anlage/Bearbeitung, HTTP 400 sonst), `exit_date` Pflicht bei Status `ausgetreten`; Bestandsmitglieder bekamen per Migration `014` ein implizites `join_date` **vor** dem ersten Saisonstart (→ voller Beitrag ab Jahr 2). Im SEPA-XML-Verwendungszweck steht nur das **Beitragsjahr** (z. B. `26`), nicht die Saison-Spanne (`web/src/lib/sepaXml.ts`, `abrechnungsjahr()`). Vor dem ersten Lauf müssen die SEPA-Stammdaten (`glaeubiger_id`, `iban`, `bic`, `kontoinhaber`) unter Einstellungen → Verein gepflegt sein, sonst liefert `POST /api/fee-run/export-data` HTTP 400. **Zero-Knowledge (Modell B):** der Kassierer muss den **Bankdaten-Tresor entsperren** (Menü „Tresor"); `export-data` liefert nur Ciphertext + Wraps, die `pain.008`-Datei wird **im Browser** erzeugt (`web/src/lib/sepaXml.ts`, IBAN-Prüfung `lib/sepa.ts`) — der Server sieht keine Klartext-IBAN. Beitragsmatrix unter Einstellungen → Beiträge (3 Kategorien, Cent, Historie via `valid_from`). „Lauf bestätigen" schreibt das append-only Saison-Protokoll (nur member_id/Betrag/Erfolg, keine IBANs). Kassierer korrigiert Bankdaten via `PUT /api/members/{id}/bank-details` (Envelope, clientseitig verschlüsselt).

## Zero-Knowledge: Betrieb

Bank-/SEPA-Felder werden **clientseitig** verschlüsselt (`internal/crypto` ist serverseitig
nicht mehr am Lese-/Schreibpfad beteiligt; nur noch Client-Magic-Erkennung beim Upload). Der
Server speichert nur Ciphertext + gewrappte Schlüssel und **besitzt keinen
Entschlüsselungsschlüssel**:
- Vereins-**Keypair** (RSA-OAEP): öffentlicher Schlüssel `clubs.group_public_key` (nicht
  geheim) zum Schreiben; privater Schlüssel `clubs.group_private_key_enc` =
  `AES-GCM(PKCS8, PBKDF2(passphrase))`, entschlüsselbar nur mit der geteilten
  Tresor-Passphrase (Vorstand/Kassierer).
- **Einrichtung** (einmalig, über die UI „Tresor"): Passphrase setzen → Keypair erzeugen →
  `group_public_key` + `group_private_key_enc` + Salt + Key-Check werden gespeichert. Die
  Passphrase verlässt den Browser nie.

**Bestandsmigration: abgeschlossen.** Der einmalige `v1:`-Altbestand wurde über eine
temporäre Server-Brücke (`FIELD_ENCRYPTION_KEY`) im Browser eines Tresor-Inhabers nach
Modell B re-verschlüsselt; danach wurden der Schlüssel aus der Umgebung entfernt und die
Brücke (`internal/crypto`-Decrypt, Migrations-Endpoint, Legacy-Spalten `members.iban/
account_holder`, `clubs.glaeubiger_id/iban/bic/kontoinhaber`) per Migration `009` entfernt.
Der Server startet und läuft seitdem **ohne** Entschlüsselungsschlüssel (envelope-only). Das
Migrations-Werkzeug (Endpoint + UI + `make zk-finalize-remote`) existiert nicht mehr.

**Modellgrenze (ehrlich):** schützt gegen passive Kompromittierung (geleaktes DB-Backup,
Disk-Snapshot, neugieriger Hoster, lesender App-Admin), **nicht** gegen einen aktiv
bösartigen Server (liefert das JS aus) oder ein kompromittiertes Kassierer-Endgerät.

**Backup-/Recovery-Regel (kritisch):** Es gibt **kein serverseitiges Recovery**. Geht die
Tresor-Passphrase verloren (alle Inhaber), sind **alle Bank-/SEPA-Daten unwiederbringlich
verloren** (`group_private_key_enc` ist dann nicht mehr entschlüsselbar). Passphrase
mindestens zwei verantwortlichen Personen bekannt machen + sicher hinterlegen
(Passwort-Manager des Vorstands). **DB-Backup vor dem Migrationslauf** ziehen.

**Rotation rückgängig machen (`vault_history`, Migration 084):** Der Server kann nicht
prüfen, ob jemand mit `finanzen: write` die Passphrase kennt. `PUT /api/admin/rotate-encryption`
legt deshalb vor jedem Schreiben den bisherigen Stand (`group_public_key`,
`group_private_key_enc`, Salt, Key-Check; alles nicht geheim) in `vault_history` ab. Hat
eine Rotation den Tresor unbrauchbar gemacht, spielt man den letzten guten Stand per SQL
zurück (`UPDATE clubs SET … = (SELECT … FROM vault_history WHERE id = ?)`); wer rotiert
hat, zeigt das Aktivitätsprotokoll. Der Scheduler löscht Einträge nach **30 Tagen**
(`purgeVaultHistory`): erst dann sperrt eine Passphrase-Rotation eine ausgeschiedene Person
vollständig aus — bis dahin entschlüsselt ihre alte Passphrase den Eintrag in der Historie.
Bei einem Verdacht auf Missbrauch die Zeilen nach der Rotation sofort von Hand löschen. Jede Rotation meldet sich per Push und Event-Log (Kategorie `admin`) bei allen mit
`finanzen: write` und allen Admins (`notifyVaultRotation` in `cmd/teamwerk/main.go`, verdrahtet
über `config.Handler.SetVaultHooks`). Das ersetzt das Vier-Augen-Prinzip, das der Server im
Zero-Knowledge-Modell nicht prüfen kann. **Jede Rotation** (Passphrase wie Keypair) darf nur
die System-Rolle `admin` (403 `rotation_admin_only`, Produktentscheidung 10/2026); die
Tresor-Seite zeigt „Passphrase ändern“ nur Admins. Eine Keypair-Rotation (`group_public_key` + `wraps`)
muss **jede** Zeile in `member_sensitive` genau einmal neu verpacken und wird abgelehnt
(409), solange SEPA-Mandate oder offene Bankdaten-Anträge am Gruppenschlüssel hängen.
