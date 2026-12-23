# Documents: folder permissions

> Not imported via `@` — read before you work here: `internal/files`, `policy.FolderAccess`, `/dokumente`, `folder_permissions`.

## Gotchas

**Folder permissions (Ordner-Rechte, `/dokumente`):** resolved only in `policy.FolderAccess`; `files` delegates through the thin adapter `folderAccess(db, claims, folderID)`. New rules go in that one place.

- **Owner precedence (Eigentümer-Vorrang):** whoever created a folder **or one of its ancestors** (`file_folders.created_by`) always has `can_read` and `can_write`.
  - The check runs **before** the nearest-ancestor walk and short-circuits it. Otherwise the first ACL row on a new folder would cut inheritance and lock out the creator, including from `ListPermissions`, which requires `can_write` (no way back without an admin).
  - The right is **absolute**: it survives losing the club function and can be withdrawn only with `UPDATE file_folders SET created_by`.
  - `ListPermissions` returns it as a synthetic entry `principal_type: "owner"` with `id: 0` that cannot be deleted; `AddPermission` rejects `owner` with 400.
  - **In tests** that check a *restriction*, the folder's creator must be a different user from the one making the request, otherwise the precedence masks the assertion.
- **Team principals (Team-Principals):** `team` (players, extended squad, coaches) and `team_parents` (parents via `family_links`, without coaches) carry a `teams.id` as `principal_ref`. They are resolved **on every access** against the squad of the **active season**: changes of squad or season take effect at once, and without an active season nobody matches (fail-closed). Only squads without a `teams` row, the practice groups (`kind='practice'`), cannot be addressed this way.
- The principal context (`principalCtx`) loads family and team sets **lazily**: `everyone`/`role` rows trigger no query.
