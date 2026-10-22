# Frontend-Konventionen

**Auth:** `const { user, login, logout, loading } = useAuth()` — `user` hat `email`, `role` (aus JWT).
**API:** `import { api } from '../lib/api'` → `api.get('/members')` (Bearer + Auto-Refresh bei 401).
**Neue Seite:** Datei in `web/src/pages/`, Route in `App.tsx` unter dem `AppShell`-Outlet **per `lazy(() => import(...))`** (eigener Chunk; das `Suspense` sitzt in `AppShell`, sofort geladen werden nur Einstiegsseiten und Dashboard), ggf. Nav-Eintrag in `AppShell.tsx` (`roles`-Array). Schwere Bibliotheken nur in nachgeladenen Komponenten importieren und nicht in den Precache aufnehmen (`globIgnores` in `vite.config.ts`, Vorbild hls.js/pdf.js).

## Styling (Tailwind v4)

Keine eigene CSS-Datei außer `index.css` (CSS-first-Konfiguration: `@import 'tailwindcss'`, `@theme` mit den Tokens, wenige v3-Kompatibilitätsregeln — `hover:` ohne `@media (hover: hover)`, graue Default-Rahmenfarbe, Placeholder-Farbe, `cursor: pointer` auf Buttons). Eine `tailwind.config.js` gibt es nicht mehr. Schrift: Hanken Grotesk.
Marke (Standard, je Instanz über `theme.css` ersetzbar): Grundton `brand-ink` `#0F172A`, Akzent `brand-accent` `#2DD4BF`, Weiß `#FFFFFF`; sekundär Blau `#3E4A98`, Grün `#6EB42E`.
**Instanz-Branding ohne Neubau:** Name und Logo kommen aus `GET /api/instance` (`useInstance()` in `lib/instance.ts`), nie aus dem Code. Eine Instanz ersetzt Logo, Icons und Farben über `INSTANCE_ASSETS_DIR` (`logo.svg`, `icons/*.png`, `theme.css` mit `:root { --color-brand-*: … }`); der Server bindet `theme.css` nach dem gebauten Stylesheet ein. Deshalb **keine Hex-Farben in Komponenten** — auch SVG-Diagramme nutzen `var(--color-brand-*)` (Gate `designTokens.gate.test.ts`). Den neutralen Standard-Satz erzeugt `scripts/gen-icons.py`. **Mails** folgen demselben Branding: `mailer.UseInstanceLogo`/`UseInstanceTheme` lesen Icon und die sechsstelligen `--color-brand-*`-Werte aus `theme.css`, `mailer.UseUIVariant` schaltet bei `UI_VARIANT=matchday` auf den Matchday-Rahmen (`internal/mailer/theme.go`, Farben vorab gemischt, weil Mail-Clients kein `color-mix` kennen).
**Keine raw Tailwind-Farben** — immer `brand-*`-Tokens (`@theme` in `web/src/index.css`):

| Token | Wert | Ersetzt |
|---|---|---|
| `brand-surface-card` | `#F9FAFB` | `bg-gray-50` |
| `brand-text` | `#111827` | `text-gray-900`, `text-black` |
| `brand-text-muted` | `#6B7280` | `text-gray-500` |
| `brand-text-subtle` | `#9CA3AF` | `text-gray-400`, Placeholder |
| `brand-border` | `#D1D5DB` | `border-gray-300` |
| `brand-border-subtle` | `#E5E7EB` | `border-gray-200`, Divider |
| `brand-danger` | `#C0253A` | `text-red-600`, destruktiv |
| `brand-danger-light` | `#FCEEF1` | `bg-red-50/100` in Alerts |
| `brand-info` | `#3B82F6` | Info-Alert |
| `brand-table-select` | `#E5E7EB` | Row-Hover |

**Verbindliche Klassen-Strings:** Maßgeblich ist `web/src/lib/buttonStyles.ts`. Die Konstanten werden **importiert, nicht abgetippt** (`buttonStyles.gate.test.ts` prüft das):

| Konstante | Einsatz |
|---|---|
| `HEADER_CTRL` (+ `HEADER_PRIMARY`/`_NEUTRAL`/`_DANGER`/`_GHOST`), `HEADER_CTRL_ICON`, `HEADER_SPLIT_MAIN`/`_CARET` | Aktion, Filter-Chip, Split-Button in der Zeile der `<h1>` |
| `PAGE_HEADER` (mit Tab-Leiste als letzter Zeile: `PAGE_HEADER_TABS`) | Kopfzeile jeder App-Seite: `<h1>` samt Filtern, Suche und Aktionen bleibt beim Scrollen von `<main>` oben stehen. Direktes Kind des Seiten-Wrappers, nie in `max-w-*`/`overflow`/`transform` — eine schmale Seite trägt `max-w-*` innen im Header und im Inhalt darunter |
| `HEADER_FIELD` | Input/Select in der Kopfzeile |
| `HEADER_GROUP` | Filter-/Suchgruppe in umbrechender Kopfzeile (`min-w-48`, sonst quetscht sie sich auf Mobile unter die Buttons) |
| `BTN_PRIMARY`, `BTN_SECONDARY`, `BTN_DANGER` | Bestätigung, Abbrechen bzw. destruktive Aktion eines Formulars/Modals (gleiche Höhe, auch auf Mobile) |
| `BTN_PRIMARY_SPLIT_MAIN`/`_CARET` | Karten-Aktion mit Zusatzmenü in Primary-Größe |
| `BTN_SMALL`, `BTN_SMALL_DANGER` | Zeilen-Aktion in Tabellen |
| `INPUT`, `LABEL` | Formularfeld und Beschriftung |
| `TAB_BAR`, `TAB`, `TAB_ACTIVE`, `TAB_INACTIVE` | Tab-Leisten (scrollen auf Mobile horizontal, brechen nie um) |
| `CARD`, `MODAL`, `CARD_FRAME` | Kachel (`${CARD} p-6`, Tabellen-Container `${CARD} overflow-hidden`), Modal-Fläche (`${MODAL} p-6 w-full max-w-md`), Form allein für Status- oder Sonderkarten (`${CARD_FRAME} shadow-sm ${colors.card.bg} ${colors.card.border}`) |

**Oberflächen-Variante pro Instanz:** `UI_VARIANT=eckfahne` in der Env (nur Beta) lässt den Server `<html data-ui="eckfahne">` ausliefern; `index.css` zeichnet dann an jedem Element mit dem Marker `kachel` (aus `CARD_FRAME`) die Eckfahne, Prod bleibt klassisch. Statuskarten setzen die Fahnenfarbe mit `fahne-*` neben der Rahmenfarbe (`eventColors.ts`). Eine Kachel darf nicht `sticky`/`fixed`/`absolute` sein. `eckfahne.gate.test.ts` prüft beides und meldet jedes abgetippte `border-t-4`.

**Variante `matchday` (neues Design, Change `ui-matchday`):** `UI_VARIANT=matchday` liefert `<html data-ui="matchday">`. Das Aussehen steht ausschließlich in `web/src/matchday.css` unter `[data-ui='matchday']` und hängt an den `ui-*`-Markern der Konstanten (`buttonStyles.ts`, `typography.ts`; `matchday.gate.test.ts` verlangt an jeder Konstante einen Marker) und an seitenspezifischen Markern. Ohne Variante greift keine Regel — Prod bleibt pixelgleich. Wo die Struktur abweicht (Tab-Leiste unten, Start-Kopf, Datumsblöcke), entscheidet `useUiVariant()` aus `lib/uiVariant.ts`. **Zentrale Bedienelemente** liegen in `web/src/components/ui/` (`Button`, `HeaderButton`, `Chip`/`ChipGroup`, `Tabs`, `Field`/`Input`/`Select`/`Textarea`, `Card`, `Stamp`, `ListRow`, `Sheet`, `PageHeader`, `BottomNav`); sie beziehen ihre Klassen nur aus den Konstanten. Neue Seiten verwenden diese Komponenten; eine Seite für die Variante umbauen: `docs/ui-matchday/LEITFADEN.md`.

**Gestaltungsregeln der Variante** (Change `ui-matchday-regeln`, Spec `matchday-gestaltungsregeln`): Grün trägt immer `brand-ink` (Training wie Zusage). Rückmeldung immer über `RsvpMark` (`components/ui`): Zusage Ink-Haken auf Grün, Absage weißes Kreuz auf Rot, vielleicht `QuestionMark`, keine Rückmeldung leere Box; klassisch rendert sie das übergebene Symbol. Was man drückt, wählt oder ausfüllt, ist geschert (Felder eingeschlossen), Flächen und Datumsblöcke bleiben gerade; Rundungen nur an Avataren (`.ui-avatar`, `.ui-avatar-slot`, Fotos). Fokus in Feldern: `--md-ring` (Akzent 3 px innen). Typstreifen nur über `data-type` (`eventTypeAttr` in `lib/eventColors.ts`) an Termin-, Dienst- und Mitfahrt-Karten; Datumsblock überall `TerminDayBlock` bzw. `DayBlock`. Keine Schrift unter 12 px. **Touch-Shell:** Touch-Geräte unter 1024 px bekommen App-Leiste und Tab-Leiste wie das Handy (`AppShell`, `data-shell="touch"`).

**Zwei Button-Rollen, nicht austauschbar:** *Header-Control* steht in der Zeile der `<h1>` (Aktion, Filter-Chip, Suchfeld, Auswahlfeld) und ist **30 px hoch (Mobile 32 px)**; *Primary* ist die Bestätigungs-Aktion eines Formulars oder Modals und bleibt größer (`text-sm`). Header-Controls setzen ihre Höhe **fix** (`h-8 sm:h-[30px]`), nie über `py-*` — `index.css` zwingt unter 640 px nur `input`/`select`/`textarea` auf 16 px, nicht `button`, sodass dieselbe Padding-Klasse dort ein 41-px-Feld neben einem 38-px-Button ergibt.

Ohne Konstante, deshalb hier wörtlich:

- **Modal-Backdrop:** `bg-brand-ink/40` (Bild-Vollansichten `bg-brand-ink/80`); Modal-Kopf wie `EditModal` (Titel `MODAL_TITLE`, Schließen als `<X>` mit `aria-label`).
- **Seitentitel:** `PAGE_TITLE` — auch auf Detailseiten. `<main>` setzt `text-brand-text` als Grundfarbe.
- **Alert Info:** `p-3 bg-brand-info/10 border border-brand-info/30 rounded-lg text-sm text-brand-text`
- **Alert Fehler:** `p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger`
- **Tabellen-Header (th):** `bg-brand-surface-card text-brand-text-muted text-xs uppercase px-4 py-3 text-left`
- **Tabellen-Row:** `hover:bg-brand-table-select transition-colors` / Zelle `px-4 py-3 text-sm text-brand-text`

## Typografie-Rollen

Überschriften und Menüeinträge haben je **Rolle** genau ein Aussehen. Das heißt nicht, dass alle gleich aussehen: Die Rollen bilden eine absteigende Treppe, und keine tiefere Ebene ist größer oder kräftiger als ihre übergeordnete. Die Klassen-Strings stehen in `web/src/lib/typography.ts` und werden importiert, nicht abgetippt. Der Aufrufer hängt nur Layout-Klassen (`mb-*`, `truncate`, `flex …`) oder Zustandsfarben an, **nie** eine Größen- oder Schnittklasse.

| Konstante | Rolle |
|---|---|
| `PAGE_TITLE` | `<h1>` einer App-Seite, auch Detailseiten |
| `ENTRY_TITLE` | Kartentitel auf Einstiegsseiten (Anmelden, Registrieren, Passwort) — eine Stufe kleiner, weil darüber die Marke steht |
| `MODAL_TITLE` | Kopf eines Modals/Dialogs |
| `SECTION_TITLE` | Abschnitt einer Seite, Kartenkopf |
| `SUBSECTION_TITLE` | Gliederung innerhalb eines Abschnitts oder Modals |
| `OVERLINE` | kleine Versal-Zwischenzeile (wie der Tabellenkopf) |
| `MENU_ITEM` / `MENU_ITEM_DANGER` | Eintrag in Dropdown-/Aktionsmenüs, immer mit `role="menuitem"` |

Der Tag (`h1`/`h2`/`h3`) folgt der Dokumentgliederung, die Rolle dem Aussehen. Eine Karte auf einer Seite ist `SECTION_TITLE`, egal ob sie im Profil oder im Admin-Bereich steht. `typography.gate.test.ts` meldet jede `<h1>`–`<h3>` ohne Rollen-Konstante oder mit handgesetzter Größen- bzw. Schnittklasse sowie jedes `role="menuitem"` ohne `MENU_ITEM*`. Ausnahmen (Markdown-Renderer, Viewer-Kopfleiste) stehen begründet in der Allowlist.

**Icons (lucide-react):** Keine Unicode/Emojis in JSX. `☰`→`<Menu>`, `✕`→`<X>`, `⋮`→`<MoreVertical>`, `▸/▾`→`<ChevronRight>/<ChevronDown>`, `✓`→`<Check>`, `⚠`→`<AlertTriangle>`, `🗑`→`<Trash2>`, `«/»`→`<ChevronsLeft>/<ChevronsRight>`, Heim→`<Home>`, Auswärts→`<MapPin>`. Größen `w-4 h-4` (inline) · `w-5 h-5` (Buttons/Nav) · `w-6 h-6` (standalone). Icon-only-Buttons brauchen `aria-label`.

**Button-Position:** Listen → Primär oben rechts neben `<h1>`; Formulare → unten; Inline-Form in Karte → unten in der Karte. Die Position bestimmt die Größe: oben neben `<h1>` = Header-Control, unten im Formular/in der Karte = Primary.

## Mobile & PWA

- **Breakpoint:** `sm:` (640px) ist die einzige Mobile/Desktop-Grenze. Keine `md:`-Logik für Mobile.
- **Navigation:** Hamburger (`<Menu>`) öffnet die Sidebar als Fixed-Overlay (`z-50`) mit Backdrop. Desktop-Sidebar immer sichtbar. Main-Padding Mobile `px-4 py-4` statt `p-8`; Deko-Klassen (`rounded-tl-3xl …`) nur `sm:`.
- **Tabellen auf Mobile:** Card-Layout statt `<table>`; Actions hinter `<MoreVertical>`-Dropdown; Multi-Feld-Inline-Edit als Modal. Shared: `MobileCard`, `ActionMenu`, `EditModal` in `web/src/components/`.
- **Touch-Targets:** min. 44px Höhe → `py-2.5` auf Mobile (`sm:py-1.5`). **Header-Controls sind davon ausgenommen** (`h-8 sm:h-[30px]` = 32/30px): die Kopfzeile ist eine dichte Leiste, ein Sprung auf 44px macht sie auf kleinen Geräten unverhältnismäßig hoch.
- **PWA** (`vite-plugin-pwa`): Service Worker network-first für `/api/*`, cache-first für Assets. Manifest `web/public/manifest.json`, Icons `web/public/icons/`. Offline-Shell mit Hinweis.
