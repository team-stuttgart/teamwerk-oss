# Leitfaden: eine Seite auf ui-matchday umstellen

Für Menschen und Agenten. Gilt für jeden Seiten-Task in `openspec/changes/ui-matchday/tasks.md`.

## Ziel

Die Seite verwendet die zentralen Komponenten aus `web/src/components/ui/` und sieht unter
`<html data-ui="matchday">` aus wie im Entwurf (Board „TeamWERK – Seiten im Stil 5D“). Ohne
Variante (Prod) sieht sie aus wie vorher.

## Schritte

1. Seite und ihre Tests lesen. Fachliche Logik, Datenflüsse, Texte und Tests bleiben unverändert.
2. Ersetzen, wo vorhanden:
   - Kopfzeile `<div className={PAGE_HEADER}> <h1 className={PAGE_TITLE}>` → `<PageHeader title actions filters tabs>`
   - `<button className={BTN_*}>` → `<Button variant>`; `HEADER_CTRL + HEADER_*` → `<HeaderButton tone>`; Filter-Toggles → `<Chip selected onToggle>` in `<ChipGroup label>`
   - Tab-Leisten → `<Tabs>`; `<input className={INPUT}>` → `<Input>` (bzw. `Select`, `Textarea`) mit `<Field>`
   - `${CARD} …` → `<Card className>`; Status-Badges (handgebaute `rounded-full px-2 text-xs`) → `<Stamp tone>`
   - eigene Modals → `<Sheet>` (nur wenn ohne Verhaltensänderung möglich; sonst `EditModal` lassen)
3. Wo der Entwurf ein anderes Layout zeigt, als die Klassen-Umschaltung liefert, die Abweichung
   **nur** für die Variante bauen: CSS in `web/src/matchday.css` über `ui-*`-Marker der Seite
   (z. B. `ui-termin-karte`) oder, wenn Struktur nötig ist, `useUiVariant() === 'matchday'`.
   Klassisches DOM nicht umbauen.
4. Keine Raw-Farben, keine Unicode-Icons (lucide-react), nur `brand-*`-Tokens. Gates:
   `buttonStyles.gate`, `designTokens.gate`, `typography.gate`, `eckfahne.gate`, `matchday.gate`.
5. Prüfen: `pnpm -C web exec tsc -b --noEmit`, betroffene Vitest, `pnpm -C web exec eslint <dateien>`.
6. Bildpaar: `SKIP_WEB_BUILD=0 FILTER=<task> make ui-vergleich` (baut Frontend), Bilder ansehen
   (`docs/ui-matchday/.build/{alt,neu}/<name>.jpg`): alt muss aussehen wie vorher, neu wie der Entwurf.
7. Commit: `feat(web): <Seite> im Stil matchday (ui-matchday <task>)` mit Co-Authored-By-Zeile.
   `tasks.md` abhaken, `docs/ui-matchday/status.txt` auf `abgenommen` bzw. `in-arbeit` setzen.

## Nicht tun

Keine neuen Routen, keine API-Änderungen, keine Texte umformulieren, keine Tests abschwächen,
keine personenbezogenen Daten (nur Pseudonyme).
