# Design: ui-matchday

## 1. Umschalten über die bestehende Variante

`UI_VARIANT` setzt heute `data-ui` am `<html>` (`internal/app/ui_variant.go`, nur `eckfahne`). `matchday` kommt als zweiter Wert dazu. Alles Weitere entscheidet das Frontend:

- **Aussehen** über CSS unter `[data-ui='matchday'] …` in `index.css`, ungeschichtet wie bei der Eckfahne, damit es die Utilities unabhängig von der Reihenfolge schlägt.
- **Struktur** (Tab-Leiste unten, Spielfeld-Kopf als eigenes Element wo CSS nicht reicht) über `useUiVariant()` aus `lib/uiVariant.ts`, das `document.documentElement.dataset.ui` einmal liest. Die Variante ändert sich zur Laufzeit nicht.

Verworfen: eigene Seiten-Dateien je Variante (doppelter Code, driftet) und ein Build-Flag (Beta und Prod laufen mit derselben Binary, `beta-umgebung`).

## 2. Marker an den Konstanten

Jede Konstante in `buttonStyles.ts` und `typography.ts` bekommt Marker (Grundform + Ausprägung), z. B.

| Konstante | Marker |
|---|---|
| `HEADER_CTRL`, `HEADER_CTRL_ICON`, `HEADER_SPLIT_*` | `ui-hctl` |
| `HEADER_PRIMARY` / `_NEUTRAL` / `_DANGER` / `_GHOST` | `ui-hctl-primary` … |
| `HEADER_FIELD` | `ui-hfield` |
| `BTN_PRIMARY`, `BTN_SECONDARY`, `BTN_DANGER`, `BTN_SMALL`, `BTN_SMALL_DANGER`, `BTN_PRIMARY_SPLIT_*` | `ui-btn ui-btn-primary` … |
| `INPUT`, `LABEL` | `ui-input`, `ui-label` |
| `PAGE_HEADER`, `PAGE_HEADER_TABS` | `ui-page-header` |
| `TAB_BAR`, `TAB`, `TAB_ACTIVE`, `TAB_INACTIVE` | `ui-tabbar`, `ui-tab`, `ui-tab-on`, `ui-tab-off` |
| `CARD`, `MODAL` | bestehender Marker `kachel` + `ui-card` / `ui-modal` |
| `PAGE_TITLE` … `OVERLINE`, `MENU_ITEM*` | `ui-t-page`, `ui-t-entry`, `ui-t-modal`, `ui-t-section`, `ui-t-sub`, `ui-t-over`, `ui-menu` |

Ohne Variante haben die Marker keine Regel; das klassische Aussehen bleibt bitgleich. Ein Gate (`matchday.gate.test.ts`) prüft, dass jede exportierte Control-Konstante ihren Marker trägt.

## 3. Aussehen in der Variante (aus dem abgestimmten Entwurf)

- **Farben:** nur Tokens. `brand-accent` = Gelb, `brand-ink` = Schrift/Hauptaktion; je Instanz per `theme.css` (Team Stuttgart: `#FDE400`/`#181310`). Grün nur Zusage, Rot nur Absage und Fehler. Text auf Gelb ist immer `brand-ink`.
- **Schrift:** Titel, Zahlen, Buttons, Tabs, Chips in Barlow Condensed Italic 800–900, Versalien; Fließtext Barlow 400/600, mindestens 16 px.
- **Form:** keine Rundungen außer Avataren, keine Schatten. Buttons, Chips und Stempel um −8° geschert (Inhalt zurückgeschert). Hauptaktion Ink, Nebenaktion weiß mit 2-px-Ink-Rahmen.
- **Seitenkopf:** `ui-page-header` bekommt `brand-accent` als Fläche, darauf die Spielfeldlinien als `::before` mit `mask-image` (inline-SVG) in `brand-ink` 28 %, Unterkante schräg (`clip-path`). Weil `PAGE_HEADER` sticky ist, ist er bereits positioniert; das Pseudo-Element braucht keine Markup-Änderung.
- **Karten/Modals:** weiße Fläche, keine Oberkante, Haarlinie; Modals auf dem Handy als Sheet von unten mit gelber Oberkante.

## 4. Komponenten

`web/src/components/ui/` mit dünnen Komponenten über den Konstanten (keine eigene Styling-Logik):

`Button` (`variant`: primary · secondary · danger · small · smallDanger), `HeaderButton` (`tone`: primary · neutral · danger · ghost, `icon`), `Chip` + `ChipGroup` (Filter, Ein-/Mehrfachauswahl, `aria-pressed`), `Tabs` (`role="tablist"`), `Field` (Label + Kind, `id`-Verknüpfung), `Card`, `Stamp` (`tone`: neutral · accent · ink · muted · danger · warn), `ListRow` (Icon, Titel, Untertitel, rechts), `Sheet` (Dialog von unten, auf Desktop Modal), `PageHeader` (Titel, Untertitel, Aktionen, Filterzeile, Tabs), `BottomNav`.

Seiten stellen bei ihrer Überarbeitung auf diese Komponenten um. Neue Seiten verwenden nur sie. Das bestehende `buttonStyles.gate.test.ts` bleibt maßgeblich; ein Folge-Gate kann später rohe `<button className={BTN_…}>` in `pages/` melden, sobald alle Seiten umgestellt sind.

## 5. Tab-Leiste

Nur unter `data-ui="matchday"` und unter 640 px. Fünf Plätze: Start `/`, Kalender `/termine` (Liste; Woche/Monat bleiben `/kalender` bis zur Zusammenlegung), Dienste `/dienste`, Chat `/chat` (Badge = ungelesen, gleiche Quelle wie heute), Mehr (öffnet die bestehende Seitenleiste als Overlay). Aktiv ist der Tab, dessen Bereich die aktuelle Route enthält; Unterseiten behalten ihn. `<main>` bekommt unten Platz für die Leiste plus `env(safe-area-inset-bottom)`. Der Hamburger in der Kopfzeile entfällt in der Variante.

## 6. Reihenfolge (Priorisierung)

Kriterium: Reichweite (wie viele Nutzer) × Häufigkeit × sichtbarer Gewinn; Verwaltung zuletzt, weil wenige Nutzer am Desktop.

| Prio | Seite(n) | Wer | Wie oft |
|---|---|---|---|
| P0 | Fundament: Variante, Schrift, Marker, Komponenten, Spielfeld-Kopf, Tab-Leiste | alle | – |
| P1.1 | Start (Dashboard) | alle | täglich |
| P1.2 | Termine-Liste + Termin-Detail (Zu-/Absage, Absagegrund) | alle | täglich |
| P1.3 | Kalender Woche/Monat | alle, Trainer | wöchentlich+ |
| P1.4 | Termine-Tabelle (Zusage-Matrix) | Trainer, Spieler | wöchentlich |
| P1.5 | Dienste (Dienstbörse), Dienst-Rangliste | alle | wöchentlich |
| P1.6 | Chat (Liste, Verlauf) | alle | täglich |
| P2.1 | Profil, Kind-Profil | alle | selten, aber jeder |
| P2.2 | Mitfahrten | Eltern | wöchentlich |
| P2.3 | Mein Team (Team, Kasse, Strafen) | Spieler, Trainer | wöchentlich |
| P2.4 | Staffeln/Tabelle | alle | wöchentlich |
| P2.5 | Anwesenheit, Trainingstagebuch | Trainer, Spieler | wöchentlich |
| P3.1 | Videos, Video-Detail | Spieler | gelegentlich |
| P3.2 | Dokumente | alle | gelegentlich |
| P3.3 | Spielberichte (Liste, Formular, Prüfen) | Medien | gelegentlich |
| P3.4 | Einstieg: Login, Registrieren, Passwort, Beitrittsantrag | alle | selten |
| P4.1 | Mitglieder, Mitglied-Detail, Nutzer | Vorstand | wöchentlich |
| P4.2 | Kader, Übungsgruppen, Vereinsfunktionen | Vorstand | saisonal |
| P4.3 | Diensttypen, Dienstplan-Vorlagen, Veranstaltungsorte | Vorstand | saisonal |
| P4.4 | Beitragslauf, Tresor, Einstellungen, Wartung, Protokoll | Admin/Kasse | selten |

## 7. Abnahme je Seite

`scripts/ui-vergleich.sh` baut einmal, anonymisiert eine Kopie der lokalen DB (`docs/schulung/tools/anon.py`), startet zwei Server auf derselben Kopie (ohne und mit `UI_VARIANT=matchday`) und nimmt laut `docs/ui-matchday/shots.txt` je Funktion ein Bildpaar im Handy-Format auf (Playwright, Personas `vorstand-mobil`/`trainer-mobil`, optional Ausschnitt per CSS-Selektor). Die Bilder landen unter `docs/ui-matchday/.build/` (nicht eingecheckt) und werden auf das vboard-Board „TeamWERK 5D – Abnahme“ gelegt: je Funktion ein Rahmen mit „alt“ links, „neu“ rechts und Status. Personenbezogene Daten verlassen die Maschine nicht, weil die DB vorher anonymisiert ist und vboard lokal läuft.

## 8. Arbeitsteilung

Fundament (P0) und Komponenten-API entstehen zuerst und in einem Zug, weil alle Seiten darauf aufbauen. Danach sind die Seiten unabhängig und werden in Paketen parallel umgestellt; Seiten mit eigener Logik (Kalender-Raster, Matrix, Chat) bekommen das größere Modell, reine Listen-/Formularseiten ein kleineres. Jede Seite ist ein eigener Task und ein eigener Commit.

## 9. Risiken

- **Fremde Klassen gewinnen:** Seiten setzen teils eigene Farben neben die Konstanten. Die Variante schlägt sie über ungeschichtetes CSS; wo das nicht reicht, stellt die Seite auf eine Komponente um (das ist ohnehin der Seiten-Task).
- **Sticky-Kopf + `clip-path`:** schneidet Dropdowns im Kopf ab. Deshalb liegt die Schräge auf dem `::before`, nicht auf dem Kopf selbst.
- **Tab-Leiste verdeckt Inhalt:** `<main>` reserviert unten Platz; Sheets und Toasts liegen darüber (`z-index`).
