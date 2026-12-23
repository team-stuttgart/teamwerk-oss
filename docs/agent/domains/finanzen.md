# Finance: SEPA XML, fee run, bank data vault

> Not imported via `@` — read before you work here: `web/src/lib/sepaXml.ts`/`sepa.ts`/`bankCrypto.ts`/`crypto.ts`, `VaultContext`, `/beitragslauf`, `internal/beitragslauf`, `PUT /api/members/{id}/bank-details`, `clubs.sepa_*`.

## Model B (cryptography)

**Bank/SEPA PII is zero-knowledge and encrypted on the client (Modell B).** Members' bank details (`member_sensitive.ciphertext` + `dek_enc_vorstand`), the club's SEPA master data (`clubs.sepa_ciphertext`/`sepa_dek_enc`), `member_change_drafts` with `field_name='bankdaten'` (envelope in `new_value`) and SEPA mandate PDFs (file blob + `members.sepa_mandat_dek_enc`) are encrypted **in the browser**. The **server never sees plain text and has no decryption key**.
- **Cryptography:** an asymmetric key pair of the club (RSA-OAEP). The public key (`clubs.group_public_key`, via `GET /api/encryption-pubkey`, not secret) wraps a random AES-GCM DEK per record → **everyone** can write (member, parent, membership request). The private key is stored encrypted as `AES-GCM(PKCS8, PBKDF2(passphrase))` (`clubs.group_private_key_enc`) and opens only with the shared vault passphrase (`vorstand`/`kassierer`) → **only the finance group reads**. Frontend: `web/src/lib/crypto.ts` (primitives), `bankCrypto.ts` (envelope), `VaultContext` (unlocked private key as a non-exportable `CryptoKey` in IndexedDB, locked after 30 minutes without activity).
- **Server rules:** write routes accept `{*_ciphertext, *_dek_enc}` and **reject plain-text bank fields with 400**; read routes return the envelope only to admin/vorstand/kassierer (no decryption on the server). Owners and parents **cannot** read bank details back. The IBAN is validated on the client (`web/src/lib/sepa.ts`); the treasurer's browser builds the SEPA `pain.008` (`web/src/lib/sepaXml.ts`; `POST /api/fee-run/export-data` returns only ciphertext).
- **Limits of the model:** it protects against passive compromise (leaked backup, disk snapshot, curious host, reading admin), **not** against an actively malicious server (which delivers the JavaScript) or a compromised device. There is no recovery: losing the passphrase means losing the data. `internal/crypto` contains only `IsClientEncryptedBytes` (recognises the client format at upload).

## Gotchas

**SEPA XML schema, pain.008.001.08 (SEPA-XML-Schema):** the current **DK-TVS** is binding. Version, origin and upgrade process: `web/src/lib/__schemas__/README.md` (single source of truth). `web/src/lib/sepaXml.xsd.test.ts` checks every change to `web/src/lib/sepaXml.ts` against it (Vitest shells out to `xmllint`; skipped with a warning if missing locally, mandatory in CI via `TEAMWERK_REQUIRE_XSD=1`).

**Bank-relevant hardening in the generator,** because the DK-TVS is stricter than the ISO XSD:
- `<Nm>` is limited to 70 characters (debtor, creditor, InitgPty); truncations are returned as `warnings`, which the treasurer confirms before the download. `<Ustrd>` is limited to 140.
- `<PstlAdr>` is all or nothing: omitted without `city`, otherwise with `<TwnNm>` + `<Ctry>`.
- `<DtOfSgntr>` falls back to `DEFAULT_MANDAT_DATUM` if the mandate date is missing (the comment in `sepaXml.ts` explains the trade-off).
- `betragCent <= 0` throws.

**SEPA fee run (SEPA-Beitragslauf):** `/beitragslauf` (`vorstand`, `kassierer`, `admin`). Deliberately simple: **no monthly pro rata**, due date **always 1 July** of the season, all debits **RCUR** (no FRST), players count as children.
- **Exact halving (`betrag_cent / 2`)** applies if one of three conditions holds (reductions do **not** stack; priority in this order):
  1. the season is `seasons.is_inaugural` (the club's first billing year, once → **everyone** pays half);
  2. `members.join_date` is within the season `[start_date, end_date]` (joined during the year);
  3. `members.status='ausgetreten'` **and** `members.exit_date` within the season (left during the year).
- People who left during the season are **included** in the run, unlike extern/anwaerter (category from `home_club_id` as for active members, halved); those who left earlier stay invisible.
- `members.join_date` is mandatory when creating or editing (HTTP 400 otherwise), `exit_date` mandatory with status `ausgetreten`. Migration `014` gave existing members an implicit `join_date` **before** the first season start (→ full fee from year 2).
- The remittance text contains only the **fee year** (such as `26`), not the season span (`abrechnungsjahr()` in `web/src/lib/sepaXml.ts`).
- The SEPA master data (creditor ID, IBAN, BIC, account holder) must be maintained in the settings before the first run, otherwise `POST /api/fee-run/export-data` returns 400.
- The treasurer must **unlock the vault** (*Tresor*); the file is created **in the browser**.
- Fee matrix: three categories, in cents, history via `valid_from`. *Lauf bestätigen* writes the append-only season log (only member_id, amount, success; no IBANs). The treasurer corrects bank details via `PUT /api/members/{id}/bank-details` (envelope).

## Zero-knowledge operation (Zero-Knowledge: Betrieb)

**Set-up** (once, page *Tresor*): set a passphrase → create the key pair → `group_public_key`, `group_private_key_enc`, salt and key check are stored. The passphrase never leaves the browser.

**The former server-side encryption is gone.** Old `v1:` data was re-encrypted in the browser, then migration `009` removed the bridge (server-side decryption, migration endpoint, `FIELD_ENCRYPTION_KEY`, plain-text columns such as `members.iban` and `clubs.glaeubiger_id`). The server runs **without** a decryption key.

**Backup and recovery (critical):** there is **no recovery on the server**. If every holder loses the vault passphrase, **all bank and SEPA data is lost for good**. At least two responsible people must know it, and it belongs in the board's password manager.

**Undoing a rotation (`vault_history`, migration `084`):** the server cannot check whether someone with `finanzen: write` knows the passphrase. `PUT /api/admin/rotate-encryption` therefore stores the previous state (`group_public_key`, `group_private_key_enc`, salt, key check; none of it secret) in `vault_history` before every write.
- If a rotation made the vault unusable, restore the last good state with SQL (`UPDATE clubs SET … = (SELECT … FROM vault_history WHERE id = ?)`). The activity log shows who rotated.
- The scheduler deletes entries after **30 days** (`purgeVaultHistory`). Only then does a passphrase rotation fully lock out someone who has left; until then their old passphrase opens the entry in the history. If you suspect abuse, delete the rows by hand right after the rotation.
- Every rotation notifies everyone with `finanzen: write` and all admins by push and event log (category `admin`; `notifyVaultRotation` in `cmd/teamwerk/main.go`, wired via `config.Handler.SetVaultHooks`). This replaces a four-eyes check, which the server cannot perform in a zero-knowledge model.
- **Every rotation** (passphrase or key pair) requires the system role `admin` (403 `rotation_admin_only`); the page shows *Passphrase ändern* only to admins.
- A key pair rotation (`group_public_key` + `wraps`) must rewrap **every** row in `member_sensitive` exactly once and is rejected (409) while SEPA mandates or open bank detail requests depend on the group key.
