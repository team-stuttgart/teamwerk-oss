# Auftrag für einen Seiten-Agenten (Vorlage)

Repo `/Users/ulrich/Dev/teamwerk-oss`, Branch `feat/ui-matchday`. Lies zuerst:
`CLAUDE.md`, `docs/ui-matchday/LEITFADEN.md`, `openspec/changes/ui-matchday/design.md` (§3, §4),
`web/src/matchday.css`, `web/src/components/ui/index.ts`, und als Referenz den fertigen
Start-Task (`git show` des Commits „Start im Stil matchday“, `web/src/pages/DashboardPage.tsx`).

Entwurf (Soll) als HTML-Quellen: `/private/tmp/claude-501/-Users-ulrich-Dev-teamwerk-oss/52bd01c1-4c1b-4267-84d1-496b83d67932/scratchpad/detail/screens/<datei>.html`
(im Browser oder als Text lesbar; Farben dort = Team-Stuttgart-Werte, im Code nur Tokens).

Task: <TASK> — Dateien: <DATEIEN> — Entwurf: <SCREENS>

Regeln: Klassisch (ohne data-ui) bleibt die Seite optisch und fachlich unverändert; nur die
Variante matchday ändert sich. Keine API-/Routen-/Textänderungen. Tests nicht abschwächen.

Prüfen: `pnpm -C web exec tsc -b --noEmit`; `pnpm -C web exec vitest run <betroffene Tests> src/lib/__tests__`;
`pnpm -C web exec eslint <geänderte Dateien>`; dann Bildpaar:
`FILTER=<TASK> make ui-vergleich` (baut Frontend+Binary, ~2 min) und die Bilder
`docs/ui-matchday/.build/neu/<name>.jpg` und `alt/<name>.jpg` mit dem Read-Tool ansehen.
Iteriere, bis neu dem Entwurf entspricht und alt unverändert ist (höchstens 3 Runden).

Ergebnis: NICHT committen. Kurzer Bericht: geänderte Dateien, was umgestellt wurde,
was bewusst nicht (und warum), Test-/Lint-Ergebnis, offene Punkte.
