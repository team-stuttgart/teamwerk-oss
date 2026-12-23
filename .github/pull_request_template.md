## What and why

<!-- In short: what changes, and which problem does it solve? Link the OpenSpec change, if any. -->

## Checklist

- [ ] Commits follow Conventional Commits (`feat(scope): …`)
- [ ] New or changed routes: tests for success **and** failure (401/403/400/404/409), rights on the object checked
- [ ] Mutations call `h.hub.Broadcast(...)`, affected pages use `useLiveUpdates`
- [ ] Frontend: only `brand-*` tokens, icons from `lucide-react`, classes from `buttonStyles`/`typography`
- [ ] New migration with the next free number (`.up.sql` + `.down.sql`)
- [ ] Documentation updated (English; usage, operations and development kept apart)
- [ ] `openspec validate --all` passes; tasks in the change ticked
- [ ] No personal data, secrets, club values or hosts (pseudonyms, `example.org`)
