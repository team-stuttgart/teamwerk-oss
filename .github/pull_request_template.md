## Was und warum

<!-- Kurz: was ändert sich, welches Problem löst es? Verweis auf OpenSpec-Change, falls vorhanden. -->

## Checkliste

- [ ] Commits im Conventional-Commits-Format (`feat(scope): …`)
- [ ] Neue/geänderte Routen: Test für Erfolg **und** Fehlerfall (401/403/400/404/409), Objektrecht geprüft
- [ ] Mutationen rufen `h.hub.Broadcast(...)`, betroffene Seiten nutzen `useLiveUpdates`
- [ ] Frontend: nur `brand-*`-Tokens, Icons aus `lucide-react`, Klassen aus `buttonStyles`/`typography`
- [ ] Neue Migration mit nächster freier Nummer (`.up.sql` + `.down.sql`)
- [ ] `openspec validate --all` grün; Tasks im Change abgehakt
- [ ] Keine personenbezogenen Daten, Secrets oder Vereins-/Hostwerte (Pseudonyme, `example.org`)
