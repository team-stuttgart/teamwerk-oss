# Frontend conventions

**Auth:** `const { user, login, logout, loading } = useAuth()` — `user` has `email`, `role` (from the JWT).
**API:** `import { api } from '../lib/api'` → `api.get('/members')` (bearer + auto refresh on 401).
**New page:** file in `web/src/pages/`, route in `App.tsx` under the `AppShell` outlet **via `lazy(() => import(...))`** (own chunk; the `Suspense` is in `AppShell`; only entry pages and the dashboard load eagerly), and a nav entry if needed: `policy.NavFor` decides who sees it. Import heavy libraries only in lazily loaded components and keep them out of the precache (`globIgnores` in `vite.config.ts`, examples hls.js/pdf.js).

## Styling (Tailwind v4)

No CSS files of our own except `index.css` (CSS-first configuration: `@import 'tailwindcss'`, `@theme` with the tokens, a few v3 compatibility rules — `hover:` without `@media (hover: hover)`, grey default border colour, placeholder colour, `cursor: pointer` on buttons) and `matchday.css` (variant, see below). There is no `tailwind.config.js` any more. Font: Hanken Grotesk.
Brand (default, replaceable per instance via `theme.css`): base `brand-ink` `#0F172A`, accent `brand-accent` `#2DD4BF`, white `#FFFFFF`; secondary blue `#3E4A98`, green `#6EB42E`.

**Instance branding without a rebuild:** name and logo come from `GET /api/instance` (`useInstance()` in `lib/instance.ts`), never from code. An instance replaces logo, icons and colours via `INSTANCE_ASSETS_DIR` (`logo.svg`, `icons/*.png`, `theme.css` with `:root { --color-brand-*: … }`); the server includes `theme.css` after the built stylesheet. Therefore **no hex colours in components** — SVG charts use `var(--color-brand-*)` too (gate `designTokens.gate.test.ts`). `scripts/gen-icons.py` generates the neutral default set. **Emails** follow the same branding: `mailer.UseInstanceLogo`/`UseInstanceTheme` read the icon and the six-digit `--color-brand-*` values from `theme.css`; `mailer.UseUIVariant` switches to the matchday frame for `UI_VARIANT=matchday` (`internal/mailer/theme.go`, colours pre-mixed because mail clients do not know `color-mix`).

**No raw Tailwind colours** — always `brand-*` tokens (`@theme` in `web/src/index.css`):

| Token | Value | Replaces |
|---|---|---|
| `brand-surface-card` | `#F9FAFB` | `bg-gray-50` |
| `brand-text` | `#111827` | `text-gray-900`, `text-black` |
| `brand-text-muted` | `#6B7280` | `text-gray-500` |
| `brand-text-subtle` | `#9CA3AF` | `text-gray-400`, placeholder |
| `brand-border` | `#D1D5DB` | `border-gray-300` |
| `brand-border-subtle` | `#E5E7EB` | `border-gray-200`, divider |
| `brand-danger` | `#C0253A` | `text-red-600`, destructive |
| `brand-danger-light` | `#FCEEF1` | `bg-red-50/100` in alerts |
| `brand-info` | `#3B82F6` | info alert |
| `brand-table-select` | `#E5E7EB` | row hover |

**Binding class strings:** `web/src/lib/buttonStyles.ts` is authoritative. **Import the constants, do not retype them** (`buttonStyles.gate.test.ts` checks this):

| Constant | Use |
|---|---|
| `HEADER_CTRL` (+ `HEADER_PRIMARY`/`_NEUTRAL`/`_DANGER`/`_GHOST`), `HEADER_CTRL_ICON`, `HEADER_SPLIT_MAIN`/`_CARET` | action, filter chip, split button in the row of the `<h1>` |
| `PAGE_HEADER` (with a tab bar as last row: `PAGE_HEADER_TABS`) | header row of every app page: the `<h1>` with filters, search and actions stays at the top when `<main>` scrolls. Direct child of the page wrapper, never inside `max-w-*`/`overflow`/`transform` — a narrow page puts `max-w-*` inside the header and in the content below |
| `HEADER_FIELD` | input/select in the header row |
| `HEADER_GROUP` | filter/search group in a wrapping header row (`min-w-48`, otherwise it is squeezed below the buttons on mobile) |
| `BTN_PRIMARY`, `BTN_SECONDARY`, `BTN_DANGER` | confirm, cancel or destructive action of a form/modal (same height, also on mobile) |
| `BTN_PRIMARY_SPLIT_MAIN`/`_CARET` | card action with extra menu in primary size |
| `BTN_SMALL`, `BTN_SMALL_DANGER` | row action in tables |
| `INPUT`, `LABEL` | form field and label |
| `TAB_BAR`, `TAB`, `TAB_ACTIVE`, `TAB_INACTIVE` | tab bars (scroll horizontally on mobile, never wrap) |
| `CARD`, `MODAL`, `CARD_FRAME` | tile (`${CARD} p-6`, table container `${CARD} overflow-hidden`), modal surface (`${MODAL} p-6 w-full max-w-md`), shape alone for status or special cards (`${CARD_FRAME} shadow-sm ${colors.card.bg} ${colors.card.border}`) |

**UI variant per instance:** `UI_VARIANT=eckfahne` in the env (beta only) makes the server deliver `<html data-ui="eckfahne">`; `index.css` then draws the corner flag on every element with the marker `kachel` (from `CARD_FRAME`); prod stays classic. Status cards set the flag colour with `fahne-*` next to the border colour (`eventColors.ts`). A tile must not be `sticky`/`fixed`/`absolute`. `eckfahne.gate.test.ts` checks both and reports every retyped `border-t-4`.

**Variant `matchday` (new design, change `ui-matchday`):** `UI_VARIANT=matchday` delivers `<html data-ui="matchday">`. The look lives exclusively in `web/src/matchday.css` under `[data-ui='matchday']` and hangs on the `ui-*` markers of the constants (`buttonStyles.ts`, `typography.ts`; `matchday.gate.test.ts` requires a marker on every constant) and on page-specific markers. Without the variant no rule applies — prod stays pixel-identical. Where the structure differs (bottom tab bar, start header, date blocks), `useUiVariant()` from `lib/uiVariant.ts` decides. **Central controls** are in `web/src/components/ui/` (`Button`, `HeaderButton`, `Chip`/`ChipGroup`, `Tabs`, `Field`/`Input`/`Select`/`Textarea`, `Card`, `Stamp`, `ListRow`, `Sheet`, `PageHeader`, `BottomNav`); they take their classes only from the constants. New pages use these components. Converting a page: `docs/development/matchday-ui.md`.

**Design rules of the variant** (change `ui-matchday-regeln`, spec `matchday-gestaltungsregeln`): green always carries `brand-ink` (training as well as "yes"). Responses always via `RsvpMark` (`components/ui`): yes = ink tick on green, no = white cross on red, maybe = `QuestionMark`, no response = empty box; in classic it renders the symbol passed in. What you press, select or fill in is sheared (fields included); surfaces and date blocks stay straight; roundings only on avatars (`.ui-avatar`, `.ui-avatar-slot`, photos). Focus in fields: `--md-ring` (accent, 3 px inside). Type stripes only via `data-type` (`eventTypeAttr` in `lib/eventColors.ts`) on event, duty and ride cards; date block everywhere `TerminDayBlock` or `DayBlock`. No text below 12 px. **Touch shell:** touch devices below 1024 px get the app bar and tab bar like a phone (`AppShell`, `data-shell="touch"`).

**Two button roles, not interchangeable:** a *header control* sits in the row of the `<h1>` (action, filter chip, search field, select) and is **30 px high (mobile 32 px)**; a *primary* is the confirming action of a form or modal and stays larger (`text-sm`). Header controls set their height **explicitly** (`h-8 sm:h-[30px]`), never via `py-*` — below 640 px `index.css` forces only `input`/`select`/`textarea` to 16 px, not `button`, so the same padding class would give a 41 px field next to a 38 px button.

Without a constant, therefore literal here:

- **Modal backdrop:** `bg-brand-ink/40` (full-screen images `bg-brand-ink/80`); modal head like `EditModal` (title `MODAL_TITLE`, close as `<X>` with `aria-label`).
- **Page title:** `PAGE_TITLE` — also on detail pages. `<main>` sets `text-brand-text` as base colour.
- **Info alert:** `p-3 bg-brand-info/10 border border-brand-info/30 rounded-lg text-sm text-brand-text`
- **Error alert:** `p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger`
- **Table header (th):** `bg-brand-surface-card text-brand-text-muted text-xs uppercase px-4 py-3 text-left`
- **Table row:** `hover:bg-brand-table-select transition-colors` / cell `px-4 py-3 text-sm text-brand-text`

## Typography roles

Headings and menu entries have exactly one look per **role**. That does not mean they all look the same: the roles form a descending staircase, and no lower level is larger or bolder than the one above. The class strings are in `web/src/lib/typography.ts` and are imported, not retyped. The caller appends only layout classes (`mb-*`, `truncate`, `flex …`) or state colours, **never** a size or weight class.

| Constant | Role |
|---|---|
| `PAGE_TITLE` | `<h1>` of an app page, also detail pages |
| `ENTRY_TITLE` | card title on entry pages (sign in, register, password) — one step smaller because the brand stands above it |
| `MODAL_TITLE` | head of a modal/dialog |
| `SECTION_TITLE` | section of a page, card head |
| `SUBSECTION_TITLE` | subdivision within a section or modal |
| `OVERLINE` | small caps line (like the table header) |
| `MENU_ITEM` / `MENU_ITEM_DANGER` | entry in dropdown/action menus, always with `role="menuitem"` |

The tag (`h1`/`h2`/`h3`) follows the document outline, the role follows the look. A card on a page is `SECTION_TITLE`, whether in the profile or the admin area. `typography.gate.test.ts` reports every `<h1>`–`<h3>` without a role constant or with a hand-set size or weight class, and every `role="menuitem"` without `MENU_ITEM*`. Exceptions (Markdown renderer, viewer header bar) are justified in the allowlist.

**Icons (lucide-react):** no Unicode/emoji in JSX. `☰`→`<Menu>`, `✕`→`<X>`, `⋮`→`<MoreVertical>`, `▸/▾`→`<ChevronRight>/<ChevronDown>`, `✓`→`<Check>`, `⚠`→`<AlertTriangle>`, `🗑`→`<Trash2>`, `«/»`→`<ChevronsLeft>/<ChevronsRight>`, home→`<Home>`, away→`<MapPin>`. Sizes `w-4 h-4` (inline) · `w-5 h-5` (buttons/nav) · `w-6 h-6` (standalone). Icon-only buttons need an `aria-label`.

**Button position:** lists → primary at the top right next to the `<h1>`; forms → bottom; inline form in a card → bottom of the card. The position determines the size: at the top next to the `<h1>` = header control, at the bottom of the form/card = primary.

## Mobile and PWA

- **Breakpoint:** `sm:` (640px) is the only mobile/desktop boundary. No `md:` logic for mobile.
- **Navigation:** the hamburger (`<Menu>`) opens the sidebar as a fixed overlay (`z-50`) with a backdrop. The desktop sidebar is always visible. Main padding on mobile `px-4 py-4` instead of `p-8`; decorative classes (`rounded-tl-3xl …`) only `sm:`.
- **Tables on mobile:** card layout instead of `<table>`; actions behind a `<MoreVertical>` dropdown; multi-field inline edit as a modal. Shared: `MobileCard`, `ActionMenu`, `EditModal` in `web/src/components/`.
- **Touch targets:** min. 44px height → `py-2.5` on mobile (`sm:py-1.5`). **Header controls are exempt** (`h-8 sm:h-[30px]` = 32/30px): the header row is a dense bar, and a jump to 44px makes it disproportionately tall on small devices.
- **PWA** (`vite-plugin-pwa`): service worker network-first for `/api/*`, cache-first for assets. Manifest `web/public/manifest.json`, icons `web/public/icons/`. Offline shell with a notice.
