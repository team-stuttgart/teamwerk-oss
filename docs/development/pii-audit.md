# Checking a repository for personal data

Run this before every publication of a repository (first public push, mirror, copy for others)
and whenever you suspect a leak. Record the result in the
[publication checklist](publication-checklist.md).

**The check prints locations only** (path, blob ID, count), never the text it found. The list of
names is personal data itself. It exists only locally in `~/.config/teamwerk/pii-denylist.txt`
(mode 600). Never copy or commit it, or paste it into tickets or chats. Do not use commands that
print matches, such as `rg -o`, or `grep` without `-c` or `-l`.

## Steps

1. **Fresh clone with all refs.** The mirror includes `refs/pull/*`, which a normal clone lacks:

   ```bash
   git clone --mirror <url> audit.git && git clone audit.git audit
   ```
2. **Update the list of names:** `make pii-denylist` reads the current production database
   without changing it.
3. **Check the whole history:** run `scripts/pii-audit.sh` in the clone. It looks for databases,
   dumps and storage directories, SQLite content under any name, names and addresses from the
   list, and private email addresses. Expected: exit code 0, after about 20 minutes.
4. **Look at each finding locally** with `git cat-file blob <id>`. If it is real data, clean the
   history with `git filter-repo` and start again at step 1. Anything already published may have
   been copied: treat it as an incident. Data that is public on purpose belongs in
   `~/.config/teamwerk/pii-allowlist.txt`.
5. **Look yourself** at what no list recognises: notes, screenshots and images
   (`git log --all --stat -- '*.png' '*.jpg'`), free text in specs and tests.
6. **Second person:** repeats step 3 on their own computer with their own, fresh list.
7. **Record** date, commit, both people's roles and the result.

## Continuous checks

- `scripts/pii-scan.sh` runs in the hooks `pre-commit`, `commit-msg` and `pre-push`
  (`make hooks`). It stops if the list of names is missing.
- `scripts/public-scan.sh` reports hosts and club values of a real instance.
- CI fails if the repository is public without a passed publication gate.
