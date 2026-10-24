# parked/

Proposals zur Wiedervorlage, bei denen eine Grundsatzentscheidung noch aussteht
(Bedrohungsmodell, Umfang). Kein aktiver Change: `openspec list` zeigt sie nicht als
offene Arbeit. Bewusst **außerhalb** von `openspec/changes/` — ein Change ohne
Spec-Deltas ließe `openspec validate --all` scheitern („No deltas found“, siehe
`parked-audit/README.md`).

Wird die offene Entscheidung getroffen, zieht der Proposal nach `openspec/changes/<name>/`
um und bekommt dort Spec-Deltas und `tasks.md`.

Enthält aktuell: `chat-e2ee/`.
