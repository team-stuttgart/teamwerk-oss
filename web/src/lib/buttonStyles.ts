/**
 * Die verbindlichen Klassen-Strings für Buttons und Bedienelemente.
 * Einzige Fundstelle — siehe Capability `component-standards`.
 *
 * Zwei Rollen, die nicht gegeneinander austauschbar sind:
 *
 * - **Header-Control** (`HEADER_*`): alles, was in der Zeile der Seitenüberschrift
 *   steht — Aktions-Button, Filter-Chip, Suchfeld, Auswahlfeld. 32px, auf jeder
 *   Breite gleich.
 * - **Formular-Aktion** (`BTN_*`): die Bestätigungs-Aktion eines Formulars oder
 *   Modals. Größer (`text-sm`), weil sie am Ende eines Eingabeflusses steht und
 *   nicht neben einer Überschrift.
 *
 * **Warum die Header-Controls ihre Höhe fix setzen und nicht über `py-*`:**
 * `index.css` zwingt unterhalb von 640px `font-size: 16px` auf `input`, `select`
 * und `textarea` (gegen den iOS-Auto-Zoom, Capability `ios-input-zoom-prevention`),
 * auf `button` aber nicht. Aus derselben `py-2.5`-Klasse entsteht dort deshalb ein
 * 41px hohes Auswahlfeld neben einem 38px hohen Button — eine Kopfzeile aus
 * Suchfeld, Filter und Button läuft auseinander, und kein Padding-Wert repariert
 * das für beide gleichzeitig, weil die Differenz aus der Schriftgröße kommt.
 * Bei fixer Höhe zentriert der Browser den Inhalt unabhängig von der Schriftgröße.
 *
 * Der Wert selbst steht bei `HEADER_H`.
 *
 * Verwendung: Basis + Farbsatz kombinieren, Layout-Klassen am Aufrufer anhängen.
 *
 *   className={`${HEADER_CTRL} ${HEADER_PRIMARY}`}
 *   className={`${HEADER_CTRL} ${active ? HEADER_PRIMARY : HEADER_NEUTRAL}`}
 */

/**
 * Die Höhe jedes Bedienelements in einer Kopfzeile. Auch für Elemente gedacht,
 * die sonst keinen der Strings hier verwenden können, etwa ein Suchfeld mit
 * Icon-Padding.
 *
 * Desktop 30px — die gewachsene Höhe der Filterleiste, unverändert. Mobile 32px,
 * die Höhe des „Bild hochladen"-Buttons im Profil (`px-3 py-1.5 text-sm`).
 *
 * Die 32px unterschreiten bewusst das 44px-Touch-Target aus
 * `docs/agent/05-frontend.md`: die Kopfzeile ist eine dichte Leiste aus
 * Suchfeld, Filtern und einer Aktion, und ein Sprung auf 44px macht sie auf
 * kleinen Geräten unverhältnismäßig hoch. Für Buttons außerhalb der Kopfzeile
 * gilt die Regel unverändert.
 */
export const HEADER_H = 'h-8 sm:h-[30px]'

/**
 * Platz für den Auswahlpfeil eines `<select>`. `@tailwindcss/forms` zeichnet ihn
 * als Hintergrundbild 0,5rem vom rechten Rand, 1,5em breit, und reserviert dafür
 * `padding-right: 2.5rem` — ein `px-3` am Feld überschreibt das, und der Text
 * läuft unter den Pfeil (Staffel-Auswahl: „mA1" mit Chevron mitten im Wort).
 * Bei 16px (Mobile, iOS-Zoom-Schutz) braucht der Pfeil 32px, daher `pr-9`.
 * Nur für `select`: Text- und Suchfelder behalten ihr symmetrisches Padding.
 */
export const SELECT_CHEVRON_ROOM = '[select]:pr-9'

/**
 * Gemeinsame Basis aller Header-Controls — ohne Rundung und ohne horizontales
 * Padding, weil Split-Buttons und Icon-only-Varianten beides verändern.
 * Das farblose `border` steht bewusst hier: ohne Rahmen wäre ein Control 2px
 * flacher als seine Nachbarn, und genau diese Abweichung war einer der Ausreißer.
 */
const HEADER_BASE =
  `inline-flex items-center justify-center gap-1 border ${HEADER_H} ` +
  'text-xs font-medium transition-colors shrink-0 ' +
  'disabled:opacity-40 disabled:cursor-not-allowed'

/** Header-Control mit Beschriftung. */
export const HEADER_CTRL = `${HEADER_BASE} rounded-md px-3 ui-hctl`

/**
 * Header-Control ohne Beschriftung (Compact-Modus, Icon-Buttons).
 * Schmaler, aber gleich hoch — der Compact-Modus weicht horizontalem
 * Platzmangel aus, nicht vertikalem.
 */
export const HEADER_CTRL_ICON = `${HEADER_BASE} rounded-md px-2 ui-hctl ui-hctl-icon`

/** Linke Hälfte eines Split-Buttons (Hauptaktion). */
export const HEADER_SPLIT_MAIN = `${HEADER_BASE} rounded-l-md px-3 ui-hctl ui-split-main`

/** Rechte Hälfte eines Split-Buttons (Caret, öffnet das Menü). */
export const HEADER_SPLIT_CARET = `${HEADER_BASE} rounded-r-md px-2 border-l-brand-ink/20 ui-hctl ui-split-caret`

/** Farbsatz: Hauptaktion / aktiver Toggle. */
export const HEADER_PRIMARY =
  'border-brand-accent bg-brand-accent text-brand-ink ' +
  'hover:bg-brand-ink hover:text-brand-accent hover:border-brand-ink ui-tone-primary'

/** Farbsatz: Nebenaktion / inaktiver Toggle. */
export const HEADER_NEUTRAL =
  'bg-white text-brand-text-muted border-brand-border ' +
  'hover:border-brand-text hover:text-brand-text ui-tone-neutral'

/** Farbsatz: destruktive Aktion in der Kopfzeile. */
export const HEADER_DANGER =
  'border-brand-danger bg-brand-danger text-white hover:bg-brand-danger/90 ui-tone-danger'

/**
 * Farbsatz: rahmenloses Icon in der Kopfzeile (Schließen, Abbrechen).
 * `border-transparent` statt gar keinem Rahmen, damit die Höhe die der
 * Nachbarn bleibt.
 */
export const HEADER_GHOST =
  'border-transparent bg-transparent text-brand-text-muted ' +
  'hover:bg-brand-table-select hover:text-brand-text ui-tone-ghost'

/**
 * Eingabe- und Auswahlfeld in der Kopfzeile. Kein `shrink-0` — anders als die
 * Buttons dürfen Felder in einer engen Zeile schmaler werden, und auf Mobile
 * hängen die Aufrufer `w-full` an.
 */
export const HEADER_FIELD =
  `border border-brand-border rounded-md ${HEADER_H} px-3 ${SELECT_CHEVRON_ROOM} bg-white ` +
  'text-xs text-brand-text placeholder:text-brand-text-subtle ' +
  'focus:outline-hidden focus:ring-2 focus:ring-brand-accent focus:border-brand-accent ui-hfield'

/** Formular- und Modal-Aktion. */
export const BTN_PRIMARY =
  'bg-brand-accent text-brand-ink rounded-md px-4 py-2.5 sm:py-2 text-sm font-medium ' +
  'hover:bg-brand-ink hover:text-brand-accent transition-colors ' +
  'disabled:opacity-40 disabled:cursor-not-allowed ui-btn ui-btn-primary'

/** Nebenaktion neben einer Formular-Aktion (Abbrechen, Zurück). */
export const BTN_SECONDARY =
  'border border-brand-border text-brand-text rounded-md px-4 py-2.5 sm:py-2 text-sm font-medium ' +
  'hover:bg-brand-table-select transition-colors ' +
  'disabled:opacity-40 disabled:cursor-not-allowed ui-btn ui-btn-secondary'

/** Kleiner Button innerhalb einer Tabellenzeile. */
export const BTN_SMALL =
  'bg-brand-accent text-brand-ink rounded-md px-3 py-1 text-xs font-medium ' +
  'hover:bg-brand-ink hover:text-brand-accent transition-colors ' +
  'disabled:opacity-40 disabled:cursor-not-allowed ui-btn ui-btn-small'

/**
 * Destruktiver kleiner Button in einer Tabellen- oder Listenzeile (Austragen,
 * Dokument löschen) — Maße wie `BTN_SMALL`, Farbe wie `BTN_DANGER`.
 */
export const BTN_SMALL_DANGER =
  'bg-brand-danger text-white rounded-md px-3 py-1 text-xs font-medium ' +
  'hover:bg-brand-danger/90 transition-colors ' +
  'disabled:opacity-40 disabled:cursor-not-allowed ui-btn ui-btn-small-danger'

/**
 * Linke Hälfte eines Split-Buttons in Primary-Größe (Karten-Aktion mit
 * Zusatzmenü, etwa „Bild hochladen“ + Entfernen). Gegenstück zu
 * `HEADER_SPLIT_MAIN` außerhalb der Kopfzeile.
 */
export const BTN_PRIMARY_SPLIT_MAIN =
  'bg-brand-accent text-brand-ink rounded-l-md border-r border-brand-ink/20 px-4 py-2.5 sm:py-2 text-sm font-medium ' +
  'hover:bg-brand-ink hover:text-brand-accent transition-colors ' +
  'disabled:opacity-40 disabled:cursor-not-allowed ui-btn ui-btn-primary ui-split-main'

/**
 * Rechte Hälfte (Caret). Ohne Text wäre sie flacher als die linke Hälfte;
 * `inline-flex items-center` im `inline-flex`-Elternteil streckt sie auf
 * dieselbe Höhe.
 */
export const BTN_PRIMARY_SPLIT_CARET =
  'inline-flex items-center bg-brand-accent text-brand-ink rounded-r-md px-2 ' +
  'hover:bg-brand-ink hover:text-brand-accent transition-colors ' +
  'disabled:opacity-40 disabled:cursor-not-allowed ui-btn ui-btn-primary ui-split-caret'

/** Destruktive Formular- und Modal-Aktion. */
export const BTN_DANGER =
  'bg-brand-danger text-white rounded-md px-4 py-2.5 sm:py-2 text-sm font-medium ' +
  'hover:bg-brand-danger/90 transition-colors ' +
  'disabled:opacity-40 disabled:cursor-not-allowed ui-btn ui-btn-danger'

/**
 * Eingabefeld in Formularen und Modals (Text, Datum, Zahl, Select, Textarea).
 * Layout-Klassen (`mb-*`, `resize-none`, Icon-Padding) hängt der Aufrufer an.
 */
export const INPUT =
  `w-full border border-brand-border rounded-md px-3 ${SELECT_CHEVRON_ROOM} py-2 text-sm text-brand-text ` +
  'placeholder:text-brand-text-subtle focus:outline-hidden focus:ring-2 ' +
  'focus:ring-brand-accent focus:border-brand-accent ui-input'

/** Beschriftung über einem Formularfeld. */
export const LABEL = 'block text-sm font-medium text-brand-text-muted mb-1 ui-label'

/**
 * Filter-/Suchgruppe in einer umbrechenden Kopfzeile (`flex flex-wrap`).
 *
 * Bewusst `min-w-48` und nicht `min-w-0`: ein `flex-1`-Item hat Basis 0,
 * und mit Mindestbreite 0 passt es beim Zeilenumbruch rechnerisch IMMER noch in
 * die erste Zeile. Auf Mobile wurde die Gruppe dadurch auf wenige Pixel
 * gequetscht, und Filter-Button und Suchfeld lagen über den Aktions-Buttons
 * rechts daneben (Kalender: Abwesenheits-Button komplett verdeckt). Mit
 * Mindestbreite bricht die Gruppe stattdessen in eine eigene Zeile um.
 *
 * Enthält die Gruppe das Suchfeld (`EventSearchInput`, Marker `ui-search`), löst
 * sie sich unter 640 px auf (`contents`): die Chips stehen mit den Aktionen neben
 * dem Titel, das Suchfeld bekommt als letzte Zeile die volle Breite. Neben den
 * Chips blieben ihm sonst gut 120 px.
 */
export const HEADER_GROUP = 'flex items-center gap-1.5 flex-1 flex-nowrap min-w-48 max-sm:has-[>.ui-search]:contents ui-hgroup'

/**
 * Kopfzeile einer App-Seite (`<h1>` samt Filtern, Suche und Aktionen): bleibt beim
 * Scrollen oben in `<main>` stehen, nur der Inhalt darunter läuft durch. Die
 * negativen Ränder ziehen den weißen Grund über das Padding von `<main>`
 * (`px-4 py-4 sm:p-8`, AppShell), sonst schaute gescrollter Inhalt seitlich und
 * oben daneben hervor. `top` ist negativ, weil Sticky am Inhaltsrand des
 * Scroll-Containers (innerhalb seines Paddings) andockt. Muss ein direktes Kind des Seiten-Wrappers sein und darf
 * in keinem Element mit `overflow`, `transform` oder `max-w-*` stecken, sonst
 * klebt sie dort statt an `<main>`. Abstand nach unten setzt der Aufrufer (`mb-4`).
 */
export const PAGE_HEADER =
  'sticky -top-4 sm:-top-8 z-20 bg-brand-white -mx-4 px-4 sm:-mx-8 sm:px-8 -mt-3 pt-3 pb-3 ' +
  'border-b border-brand-border-subtle ui-page-header'

/**
 * `PAGE_HEADER` für Kopfzeilen, die mit einer `TAB_BAR` enden: deren Unterstrich
 * ist dann die Trennlinie. Mit `pb-3` und eigener Linie stünden zwei Striche
 * übereinander.
 */
export const PAGE_HEADER_TABS =
  'sticky -top-4 sm:-top-8 z-20 bg-brand-white -mx-4 px-4 sm:-mx-8 sm:px-8 -mt-3 pt-3 ui-page-header ui-page-header-tabs'

/**
 * Tab-Leiste unter der Seitenüberschrift. Scrollt auf schmalen Bildschirmen
 * horizontal statt umzubrechen: eine umbrochene Leiste mit Unterstrich sieht aus
 * wie zwei Leisten, eine nicht scrollende (so war es in den Einstellungen) schiebt
 * die ganze Seite seitlich aus dem Bild. Abstand nach unten setzt der Aufrufer.
 */
export const TAB_BAR =
  'flex gap-1 border-b border-brand-border-subtle overflow-x-auto ' +
  // Scrollbalken ausblenden: er lag als zweite, graue Linie unter dem Unterstrich.
  // Wischen bleibt möglich, der angeschnittene letzte Tab zeigt, dass es weitergeht.
  'scrollbar-none [&::-webkit-scrollbar]:hidden ui-tabbar'

/** Einzelner Tab; mit `TAB_ACTIVE` bzw. `TAB_INACTIVE` kombinieren. */
export const TAB =
  'inline-flex items-center gap-1 px-4 py-2 text-sm font-medium border-b-2 ' +
  'transition-colors whitespace-nowrap shrink-0 ui-tab'
export const TAB_ACTIVE = 'border-brand-accent text-brand-text ui-tab-on'
export const TAB_INACTIVE = 'border-transparent text-brand-text-muted hover:text-brand-text ui-tab-off'

/**
 * Form von Kachel und Modal: Radius, farbige Oberkante, `transform-gpu` (gegen
 * die gelbe Haarlinie, Gotcha in `docs/agent/06-gotchas.md`) und der Marker
 * `kachel`. Über `kachel` schaltet `index.css` die Form pro Instanz um: mit
 * `UI_VARIANT=eckfahne` (`<html data-ui="eckfahne">`, Beta) wird daraus die
 * „Eckfahne" (2 px Radius, 2 px Oberkante, Dreieck oben links), ohne bleibt die
 * klassische Form. Die Farbe der Oberkante (`border-*`) setzt der Aufrufer, bei
 * Statuskarten zusammen mit der Fahnenfarbe (`fahne-*`, siehe `eventColors.ts`).
 *
 * Eine Kachel darf nicht `sticky`/`fixed`/`absolute` sein: die Eckfahne setzt
 * `position: relative` für ihr Dreieck (`eckfahne.gate.test.ts`).
 */
export const CARD_FRAME = 'rounded-xl border-t-4 transform-gpu kachel'

/** Kachel (Card) mit gelber Oberkante; Innenabstand und Layout hängt der Aufrufer an. */
export const CARD = `bg-brand-surface-card ${CARD_FRAME} shadow-sm border-brand-accent ui-card`

/**
 * Tabellen (Komponente `DataTable` in `components/ui`): Kachel um die Tabelle,
 * Kopfzelle, Datenzelle, Zeile. `ui-admtable` am Rahmen setzt das Aussehen der
 * Variante `matchday` für alle `th`/`td` darin.
 */
export const TABLE_FRAME = `${CARD} overflow-hidden ui-admtable`
export const TABLE_TH = 'bg-brand-surface-card text-brand-text-muted text-xs uppercase px-4 py-3 ui-th'
export const TABLE_TD = 'px-4 py-3 text-sm text-brand-text ui-td'
export const TABLE_ROW = 'hover:bg-brand-table-select transition-colors ui-tr'

/** Modal-/Dialog-Fläche mit gelber Oberkante; Breite und Innenabstand hängt der Aufrufer an. */
export const MODAL = `bg-white ${CARD_FRAME} shadow-xl border-brand-accent ui-modal`

/**
 * Status-Stempel (kleines Etikett: Status, Rolle, Zähler). Grundform + genau ein
 * Farbsatz, z. B. `${STAMP} ${STAMP_DANGER}`. In der Variante `matchday` ein
 * geschertes, eckiges Etikett in Condensed-Schrift.
 */
export const STAMP = 'inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium whitespace-nowrap ui-stamp'
export const STAMP_NEUTRAL = 'bg-brand-surface-card text-brand-text border border-brand-border ui-stamp-neutral'
export const STAMP_ACCENT = 'bg-brand-accent/20 text-brand-ink border border-brand-accent ui-stamp-accent'
export const STAMP_INK = 'bg-brand-ink text-brand-white border border-brand-ink ui-stamp-ink'
export const STAMP_MUTED = 'bg-transparent text-brand-text-muted border border-brand-border-subtle ui-stamp-muted'
export const STAMP_OK = 'bg-brand-success-light text-brand-text border border-brand-success/40 ui-stamp-ok'
export const STAMP_WARN = 'bg-brand-warning-light text-brand-text border border-brand-warning/40 ui-stamp-warn'
export const STAMP_DANGER = 'bg-brand-danger-light text-brand-danger border border-brand-danger/30 ui-stamp-danger'

/** Zeile einer Liste (Icon/Avatar, Titel + Untertitel, rechts Aktion oder Wert). */
export const LIST_ROW =
  'flex items-center gap-3 px-4 py-3 min-h-[52px] border-b border-brand-border-subtle last:border-b-0 ui-row'
