# Converting a page to the "matchday" variant

`UI_VARIANT=matchday` switches the interface to the new design. Without it, a page must look
exactly as before. Design rules: [Frontend conventions](../agent/05-frontend.md) and
`openspec/specs/matchday-gestaltungsregeln`.

1. Read the page and its tests. Logic, data flow, wording and tests stay unchanged.
2. Use the components from `web/src/components/ui/`:

   | Instead of | Use |
   |---|---|
   | `PAGE_HEADER` with `<h1 className={PAGE_TITLE}>` | `<PageHeader title actions filters tabs>` |
   | `<button className={BTN_*}>` | `<Button variant>` |
   | `HEADER_CTRL` with `HEADER_*` | `<HeaderButton tone>` |
   | filter toggles | `<Chip selected onToggle>` in `<ChipGroup label>` |
   | tab bars | `<Tabs>` |
   | `<input className={INPUT}>` | `<Input>`, `<Select>` or `<Textarea>` in `<Field>` |
   | `${CARD} …` | `<Card className>` |
   | hand-made status badges | `<Stamp tone>` |
   | custom modals | `<Sheet>`, if behaviour stays the same; otherwise keep `EditModal` |

3. If the design needs more than a change of classes, build the difference for the variant only:
   CSS in `web/src/matchday.css` using the page's `ui-*` markers, or
   `useUiVariant() === 'matchday'` if the structure differs. Do not restructure the classic DOM.
4. Use no raw colours and no Unicode icons. The gates `buttonStyles`, `designTokens`,
   `typography`, `eckfahne` and `matchday` check this.
5. Run `pnpm -C web exec tsc -b --noEmit`, the affected Vitest files and ESLint.
6. Compare images: `FILTER=<task> make ui-vergleich`, then open
   `docs/ui-matchday/.build/{alt,neu}/<name>.jpg`. *alt* must look as before.

Do not add routes, change the API, reword text or weaken tests.
