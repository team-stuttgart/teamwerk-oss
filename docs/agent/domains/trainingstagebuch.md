# Training diary (individual training)

> Not imported via `@` — read before you work here: `internal/trainingdiary`, `/profil/trainingstagebuch`, `TRAINING_DIARY_DIR`.

## Gotchas

**Training diary (Trainingstagebuch, Eigentraining):** `internal/trainingdiary` holds individual sessions reported by the players themselves, strictly separate from `internal/trainings` (team sessions with responses and attendance).

1. **`season_id` comes from the season active when the entry is recorded** (`seasons.is_active=1`), **not** from comparing dates with `trained_on`. Seasons are free periods without a check for gaps; matching by date would lose all entries from the summer break, the main use case. Without an active season, `NULL` is stored, and the retention job **never** touches such entries (fail-safe, as with videos).
2. **Retention deletes only the proof file, never the entry:** season end + 90 days → file deleted, `proof_purged_at` set, `proof_disk_name` NULL. Date, type, duration and RPE stay as history. `GET /api/training-diary/{id}/proof` then answers **410 Gone** (as opposed to 404, "never had a proof"), and the frontend shows *Nachweis gelöscht* instead of a broken `<img>`. Deliberately **without** a warning seven days before, unlike videos.
3. **Own store, not `internal/media`:** `media` IDs can be enumerated, and personal proofs (often of minors, partly health-related) need a check per object. Files are in `TRAINING_DIARY_DIR`, metadata in columns of the entry instead of a `media` row.

**Write access:** only the owner. Coaches and parents may read, but neither change entries nor upload proofs.

**Only players have a diary:** the nav entry *Mein Trainingstagebuch* depends on the player function (`policy.NavFor`), not on the member record. The route `/profil/trainingstagebuch` is locked for everyone else, and `POST /api/training-diary` answers 403 without the function (`trainingdiary.isPlayer`, **no** admin bypass). After losing the function, existing entries stay readable and editable (read/PUT/DELETE depend on ownership); only new entries are blocked. Parents reach their children's diaries through the tab on the child's profile page.

**Read access** mirrors `attendance.canSeeMemberStats` (the member, parents via `family_links`, coaches of a squad of the **active** season, `sportliche_leitung`, `vorstand`, `admin`). It is a copy, not an import; the diary's coach branch reads only team squads.

**Image compression** stays on the client (`imageCompress.ts`), with tighter limits (150 KB / 1280 px instead of 1 MB / 1920 px). Formats the browser cannot decode (HEIC in Chrome/Firefox) hit the server's MIME whitelist and get HTTP 400. This is accepted, because iOS nearly always converts to JPEG in the file picker.
