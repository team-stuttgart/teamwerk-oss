# Konzept: Frei definierbare Vereinsfunktionen mit Rechte-Blöcken

Stand: 16.10.2026 · Status: Entscheidungen getroffen (§9) · Grundlage für ein OpenSpec-Proposal

## 1. Ziel

Der Admin soll Vereinsfunktionen selbst anlegen, umbenennen und archivieren können und jeder Funktion pro **Rechte-Block** eine Stufe zuweisen:

| Stufe | Bedeutung |
|---|---|
| — kein Zugriff | Bereich ist unsichtbar, Routen antworten 403 |
| L lesen | Bereich sichtbar, nur lesende Routen |
| S lesen + schreiben | zusätzlich alle verändernden Routen des Bereichs |

Die Rechte-Blöcke selbst sind **statisch im Code** definiert. Nur ihre Zuordnung zu Funktionen ist Konfiguration. Pflegen dürfen das die System-Rolle `admin` uneingeschränkt und der `vorstand` eingeschränkt (§6.1).

## 2. Ausgangslage (Analyse)

### 2.1 Zwei Dimensionen, eine davon fest verdrahtet

- **System-Rolle** `users.role` (`admin` | `standard`): bleibt unverändert. `admin` umgeht alle Prüfungen.
- **Vereinsfunktion** `member_club_functions.function`: ein fester `CHECK` über sieben Werte (`spieler`, `trainer`, `sportliche_leitung`, `vorstand`, `vorstand_beisitzer`, `kassierer`, `medien`; Migration 024). Sie landet als `club_functions: string[]` im JWT.

### 2.2 Wo die Funktionsnamen heute stecken

| Stelle | Umfang | Beispiel |
|---|---|---|
| Router-Gates `RequireClubFunction(...)` | 9 Gruppen in `internal/app/router.go` | `RequireClubFunction("vorstand","kassierer")` |
| `claims.HasFunction/HasAnyFunction` in Handlern | **90 Aufrufe in 27 Dateien** | `attendance`, `videos`, `games`, `members`, `trainingdiary` … |
| Policy-Prädikate | `internal/policy/rules.go`: `IsVorstandLike`, `IsTrainerLike`, `IsKassiererLike`, `IsMatchReportReviewer`, 15 `Can*`/`Scope*` | `CanEditGame = admin ∨ vorstand ∨ trainer ∨ sL` |
| Capabilities für das Frontend | 18 Konstanten in `/api/me` (`manage_members`, `manage_games`, …) | |
| SQL mit Funktionsnamen | 15 Dateien | Reviewer-Empfänger `IN ('medien','vorstand')`, Leitungs-Chatgruppe `IN ('vorstand','sportliche_leitung','vorstand_beisitzer')` |
| Frontend | 8 Dateien mit `includes('vorstand')` u. ä., dazu `EXTERN_CLUB_FUNCTIONS` | |
| Migration 047 | `chat_visible`-Default nach Funktion | |

### 2.3 Befund: Funktionen tragen drei verschiedene Dinge

1. **Rechte:** „darf Mitglieder bearbeiten“. Das sind die Rechte-Blöcke, die konfigurierbar werden sollen.
2. **Geltungsbereich:** Ein Trainer darf Spiele, Kader, Trainings und Dienste bearbeiten, aber **nur für seine Mannschaften** (`kader_trainers`, in rund 30 Dateien). `sportliche_leitung` darf dasselbe **vereinsweit**. Mit drei Stufen allein lässt sich dieser Unterschied nicht ausdrücken.
3. **Fachliche Zugehörigkeit:** Wer ist Empfänger von Freigabe-Erinnerungen? Wer sitzt in der Leitungs-Chatgruppe? Wer ist in Dienst-Zielgruppen (`duty_types`-Audiences) oder Ordnerrechten (`folder_permissions.principal_type='club_function'`)? Wer darf als `extern` geführt werden? Das sind keine Rechte, sondern Mengen von Personen.

**Folgerung:** Wer nur Punkt 1 konfigurierbar macht, verliert 2 und 3, oder sie bleiben an fest kodierten Namen hängen. Das Konzept muss alle drei abbilden.

### 2.4 Vorlage im eigenen Code

`folder_permissions` hat bereits genau dieses Muster: ein Principal (`everyone|role|club_function|user|team`) mit `can_read`/`can_write`. Die Ordnerrechte bleiben objektbezogen. Die Rechte-Blöcke übertragen dasselbe Muster auf Funktionsbereiche.

## 3. Modell

### 3.1 Begriffe

- **Rechte-Block:** ein statischer, im Code benannter Funktionsbereich (Katalog in §4) mit den Stufen `none < read < write`.
- **Vereinsfunktion:** ein Datensatz mit Label, Beschreibung, Zuordnung *Block → Stufe* und Eigenschaften (§3.3).
- **Geltungsbereich:** `verein` oder `mannschaft`. Er ist eine Eigenschaft der **Funktion**, nicht der einzelnen Zuordnung.
- **Effektives Recht** eines Nutzers je Block: das Maximum über alle seine Funktionen. `admin` hat überall `write`/`verein`.

### 3.2 Geltungsbereich (zentrale Entscheidung)

**Entschieden (E1):** Eine Funktion ist entweder **vereinsweit** oder **mannschaftsgebunden**.

- *Vereinsweit* (Vorstand, Kassierer, Medien, neue Funktionen wie „Jugendleitung“): Die Stufen gelten für alle Daten des Blocks.
- *Mannschaftsgebunden* (Trainer, später z. B. „Teammanager“, „Betreuer“): Die Stufen gelten nur für Mannschaften und Übungsgruppen, denen die Person in **dieser Funktion** zugeordnet ist. Heute ist das `kader_trainers`. Künftig wird daraus eine allgemeine Zuordnung `kader_staff(kader_id, member_id, function_id)`.

Für Blöcke ohne Mannschaftsbezug (Finanzen, Nutzer, Vereinsdaten) bleibt eine mannschaftsgebundene Funktion wirkungslos. Die Oberfläche blendet diese Zellen aus.

*Verworfene Alternative:* Geltungsbereich pro Zelle (`lesen/verein`, `schreiben/mannschaft`). Das ist flexibler, verdoppelt aber die Matrix und erlaubt widersprüchliche Kombinationen. Für einen Verein dieser Größe bringt es keinen Nutzen.

### 3.3 Eigenschaften einer Funktion (ersetzen die fest kodierten Mengen aus §2.3)

| Eigenschaft | Ersetzt heute |
|---|---|
| `scope`: `verein` / `mannschaft` | Trainer-Scoping über `kader_trainers` |
| `extern_erlaubt` | `externClubFunctions` / `EXTERN_CLUB_FUNCTIONS` (`trainer`, `medien`) |
| `leitungsgruppe` (Mitglied der Leitungs-Chatgruppe) | `IN ('vorstand','sportliche_leitung','vorstand_beisitzer')` in `chat/team_groups.go` |
| `chat_sichtbar_default` | Migration 047 |
| `spielerfunktion` (zählt als Spieler: Kader-Auswahl, Anwesenheit, Tagebuch, Zielgruppe „Spieler“) | `HasFunction("spieler")`, `chat/audiences.go` |
| `system` (nicht löschbar, Schlüssel nicht änderbar) | – (schützt `spieler`, `trainer`) |

Empfänger fachlicher Benachrichtigungen werden **aus Blöcken abgeleitet** statt aus Namen. Beispiele: Spielbericht-Freigeber = `spielberichte ≥ write`, Erinnerung an offene Dienste = `dienste ≥ write` vereinsweit. Dienst-Zielgruppen und Ordnerrechte referenzieren die Funktion künftig über ihre ID statt über ihren Namen.

### 3.4 Datenmodell

```sql
CREATE TABLE club_functions (
  id               INTEGER PRIMARY KEY,
  key              TEXT    NOT NULL UNIQUE,        -- stabil, für Seeds/Tests ('vorstand'); neue: generiert
  label            TEXT    NOT NULL,
  description      TEXT    NOT NULL DEFAULT '',
  scope            TEXT    NOT NULL CHECK (scope IN ('verein','mannschaft')),
  extern_allowed   INTEGER NOT NULL DEFAULT 0,
  leadership_group INTEGER NOT NULL DEFAULT 0,
  chat_visible_default INTEGER NOT NULL DEFAULT 0,
  is_player        INTEGER NOT NULL DEFAULT 0,
  is_system        INTEGER NOT NULL DEFAULT 0,
  sort_order       INTEGER NOT NULL DEFAULT 0,
  archived_at      DATETIME                         -- archivieren statt löschen, solange zugewiesen
);

CREATE TABLE club_function_permissions (
  function_id INTEGER NOT NULL REFERENCES club_functions(id) ON DELETE CASCADE,
  block       TEXT    NOT NULL,                     -- Katalog im Code; unbekannte Blöcke ignoriert
  level       TEXT    NOT NULL CHECK (level IN ('read','write')),
  PRIMARY KEY (function_id, block)
);
-- „kein Zugriff“ = keine Zeile.
```

- `member_club_functions.function` wird zu `function_id` (FK), bei einem Rebuild ohne `CHECK`. Die Migration ist additiv. Die bestehenden sieben Werte werden mit `key` = altem Namen geseedet, damit Tests, Fixtures und Bestandsdaten weiterlaufen.
- `block` steht bewusst **nicht** als `CHECK` in der DB, weil der Katalog im Code lebt. Ein Arch-Test stellt sicher, dass jeder Katalog-Block eine Prüfstelle hat und umgekehrt.

### 3.5 Auswertung zur Laufzeit

- **JWT:** Statt `club_functions: string[]` trägt der Token `perm: {"mitglieder":"w","finanzen":"r",…}`. Dazu kommen die Funktions-IDs für die fachlichen Mengen und die Mannschafts-IDs der mannschaftsgebundenen Funktionen (`perm_scope`). Die Werte werden beim Login und Refresh aus der DB berechnet.
- **Server:** `auth.RequirePermission(block, level)` ersetzt `RequireClubFunction(...)`. `policy.Can(p, block, level)` ersetzt `hasFunction`. Für mannschaftsgebundene Blöcke prüft der Handler zusätzlich, wie heute schon, die Mannschaft am Objekt.
- **Aktualität:** Ändert der Admin eine Funktion oder eine Zuordnung, sendet der Server ein SSE-Event `permissions-changed`. Das Frontend holt daraufhin sofort einen neuen Access-Token. Ohne aktive Sitzung gilt die Änderung spätestens nach 15 Minuten, der Laufzeit des Access-Tokens. Für das Entziehen von Rechten reicht das. Eine sofortige Sperre bleibt der Weg über „Nutzer sperren“.
- **Frontend:** `hasCapability(...)` bleibt die einzige Schnittstelle. Die Capabilities werden aus den Blöcken abgeleitet. Die Prüfungen `includes('vorstand')` in 8 Dateien entfallen.

## 4. Katalog der Rechte-Blöcke

Abgeleitet aus den heutigen Gates und Capabilities. Pro Block: was *lesen* und was *schreiben* freischaltet.

| Block | lesen | schreiben | Mannschafts-fähig |
|---|---|---|---|
| `mitglieder` | Mitgliederliste, Detail, Verwaltungsfelder (Geburtsdatum, Nr.) | anlegen, bearbeiten, löschen, Anträge annehmen, CSV-Import/Export | ja (Kaderliste) |
| `nutzer` | Nutzerverwaltung, Einladungen | einladen, Konten anlegen/sperren, Rollenfremdes | nein |
| `finanzen` | Bankdaten-Envelope, Beitragsläufe, Beitragssätze | Beitragslauf ausführen, Bankdaten pflegen, SEPA-Stammdaten | nein |
| `vereinsdaten` | Saisons, Teams, Hallen, Stammvereine | anlegen/bearbeiten | nein |
| `spielbetrieb` | alle Spiele inkl. interner Felder | Spiele anlegen/bearbeiten/löschen | ja |
| `spielplan_import` | – | H4A-Import, BWHV-Abruf anstoßen | nein |
| `kader` | Kader, Übungsgruppen | Kader/Übungsgruppen pflegen | ja |
| `training` | Trainings, Anwesenheit, Trainingstagebuch (fremd) | Trainings/Serien anlegen, Anwesenheit erfassen | ja |
| `dienste` | Dienstpläne, Dienst-Bilanz | Slots/Diensttypen/Vorlagen pflegen, Belegungen entfernen | ja |
| `dienste_massenlauf` | – | Massen-Dienstregeneration | nein |
| `spielberichte` | Prüfwarteschlange | prüfen, veröffentlichen | nein |
| `videos` | fremde Mannschaftsvideos | hochladen, bearbeiten | ja |
| `dokumente` | – | Wurzelordner anlegen (Ordnerrechte bleiben objektbezogen) | nein |
| `mitteilungen` | – | Rundschreiben an Zielgruppen | ja |
| `termine_still` | – | Termine ohne Benachrichtigung löschen | ja |

**Nicht vergebbar, bleibt System-Rolle `admin`:** Impersonation, Wartungsmodus, Passwort-Rotation, Aktivitätsprotokoll, Chat-Moderation, Dokumentenverwaltung gesamt. Die Pflege der Funktionen selbst ist **kein Block**, sondern fest geregelt (§6.1). Wäre sie über einen Block vergebbar, könnte eine Funktion sich selbst Rechte geben, und jede Begrenzung wäre umgehbar.

**Sensible Blöcke** (nur `admin` darf sie einer Funktion geben oder entziehen): `finanzen`, `nutzer`, `mitglieder` in der Stufe *schreiben*.

`spielplan_import` und `dienste_massenlauf` bleiben eigene Blöcke (E2). Damit bleibt die heutige Abstufung erhalten: Trainer pflegen Spiele, importieren aber nicht.

**Selbstbedienung ohne Block** (immer erlaubt, objektbezogen): eigenes Profil, eigene Kinder, eigene Dienste, Chat, Mitfahrten, eigene Anwesenheit.

Blöcke mit nur einer sinnvollen Stufe (`spielplan_import`, `dienste_massenlauf`, `dokumente`, `mitteilungen`, `termine_still`) zeigt die Oberfläche als Schalter statt als Dreifachauswahl.

## 5. Abbildung des Ist-Zustands (Seed = heutiges Verhalten)

Ziel der ersten Ausbaustufe: **kein beobachtbarer Unterschied.** Die vorhandenen Matrix-Tests (`permissions/matrix_test.go`, `object_matrix_test.go`, Vitest-Personas) beweisen das.

| Block | spieler | trainer (M) | sportl. Leitung | vorstand | beisitzer | kassierer | medien |
|---|---|---|---|---|---|---|---|
| mitglieder | – | L (M) | L | S | – | L | – |
| nutzer | – | – | – | S | – | – | – |
| finanzen | – | – | – | S | – | S | – |
| vereinsdaten | – | L | L | S | – | S¹ | – |
| spielbetrieb | – | S (M) | S | S | – | – | – |
| spielplan_import | – | – | – | S | – | – | – |
| kader | – | S (M) | S | S | – | – | – |
| training | – | S (M) | S | L | – | – | – |
| dienste | – | S (M) | S | S | – | – | – |
| dienste_massenlauf | – | – | – | S | – | – | – |
| spielberichte | – | – | – | S | – | – | S |
| mitteilungen | – | S (M) | S | S | – | – | – |
| dokumente | – | – | – | S | – | – | – |
| termine_still | – | – | – | S | – | – | – |
| **Eigenschaften** | Spieler | M, extern | | Leitung | Leitung | | extern |

(M) = mannschaftsgebunden. ¹ Kassierer heute: „Verein“-Stammdaten (SEPA) und Beitragssätze. Die SEPA-Stammdaten wandern in `finanzen`, `vereinsdaten:S` für den Kassierer entfällt dann. **Diese Tabelle ist vor der Umsetzung Zeile für Zeile gegen die Matrix-Tests zu verifizieren.** Einzelne Zellen sind aus `rules.go` abgeleitet, nicht aus jedem Handler (z. B. Lesesicht des Trainers auf Vereinsdaten).

**Seed bildet exakt den Ist-Zustand ab** (E3), auch dort, wo er fachlich fragwürdig wirkt. Grund: Mehr Rechte im Seed würden Personen beim Deploy ungefragt Zugriff geben, und die Matrix-Tests könnten die Verhaltensneutralität nicht mehr beweisen. Anpassungen erfolgen danach bewusst über die Oberfläche.

**Bekannte Auffälligkeiten, die der Umbau sichtbar macht** (nach dem Umbau über die Oberfläche zu entscheiden):
- `vorstand_beisitzer` hat außer der Leitungs-Chatgruppe praktisch keine Rechte.
- `vorstand` hat beim Training nur Leserechte (`CanManageTrainings` schließt ihn aus).
- `sportliche_leitung` ist heute ein „Trainer aller Mannschaften“. Künftig ist das schlicht eine vereinsweite Funktion mit denselben Blöcken.

## 6. Oberfläche (admin, Vorstand eingeschränkt)

*Verwaltung → Vereinsfunktionen* (`/vereinsfunktionen`), sichtbar für `admin` und `vorstand`:

```
Vereinsfunktionen                                   [+ Funktion]
┌──────────────────┬──────┬──────┬──────┬──────┬──────┬─────┐
│                  │Mitgl.│Finanz│Spiel │Kader │Train.│ …   │
├──────────────────┼──────┼──────┼──────┼──────┼──────┼─────┤
│ Vorstand         │  S   │  S   │  S   │  S   │  L   │     │
│ Kassierer        │  L   │  S   │  –   │  –   │  –   │     │
│ Trainer  ⓜ       │  L   │  ·   │  S   │  S   │  S   │     │
│ Jugendleitung    │  L   │  –   │  L   │  L   │  L   │     │
└──────────────────┴──────┴──────┴──────┴──────┴──────┴─────┘
  –/L/S je Zelle (Segmented Control), · = für Mannschaftsfunktion nicht anwendbar
  ⓜ = mannschaftsgebunden · Zeile anklicken → Eigenschaften, Beschreibung, Archivieren
```

- **Vorschau:** „Wer verliert/gewinnt durch diese Änderung welches Recht?“ zeigt die betroffenen Personen, bevor gespeichert wird.
- **Archivieren statt Löschen**, solange eine Funktion zugewiesen ist. Systemfunktionen (`spieler`, `trainer`) lassen sich nicht löschen, ihre Blöcke aber anpassen.
- Die Zuweisung an Mitglieder bleibt, wo sie ist (Mitglied bearbeiten). Die Auswahlliste kommt künftig aus der DB.

### 6.1 Wer darf was (E6)

| Aktion | admin | vorstand |
|---|---|---|
| Funktion anlegen, umbenennen, beschreiben, archivieren | ja | ja, außer Funktionen, die er selbst innehat |
| nicht-sensible Blöcke einer Funktion setzen | ja | ja, außer bei Funktionen, die er selbst innehat |
| sensible Blöcke setzen (`finanzen`, `nutzer`, `mitglieder:S`) | ja | **nein** |
| Eigenschaften (Bereich, extern, Leitungsgruppe, Spieler, System) | ja | nur Label/Beschreibung |
| Funktion einem **anderen** Mitglied zuweisen/entziehen, auch sensible wie „Kassierer“ | ja | **ja, wie heute** (E6a) |
| Funktionen des **eigenen** Mitglieds ändern | ja | **nein, 403** (E6b) |

Begründung und Konsequenzen:
- **Keine Selbstbegünstigung:** Der Vorstand kann weder sich selbst eine Funktion geben noch eine Funktion ändern, die er selbst hat. Damit ist der Umweg „Funktion bauen → mir zuweisen“ und „eigene Funktion aufwerten“ geschlossen.
- **Kein Baukasten für Kassierer-Rechte:** Sensible Blöcke vergibt nur der Admin. Eine neue Funktion mit Finanzzugriff kann der Vorstand also nicht bauen, wohl aber den gewählten Kassierer in die bestehende Funktion eintragen (Vereinsgeschäft).
- **Verhaltensänderung gegenüber heute:** Bisher darf ein Vorstand seine eigenen Funktionen bearbeiten. Das entfällt. Bei nur einem aktiven Vorstandsmitglied braucht es dafür den Admin. Vor dem Deploy ankündigen.
- „Funktion, die er selbst innehat“ wird zum Zeitpunkt der Anfrage aus der DB bestimmt, nicht aus dem Token.
- Prüfung **serverseitig** in jeder schreibenden Route, die Oberfläche blendet nur aus. Jede Änderung landet im Aktivitätsprotokoll.
- Jede Änderung landet im Aktivitätsprotokoll (`audit-log`, existiert bereits) und erzeugt das SSE-Event `permissions-changed`.

## 7. Umsetzung in Stufen

| Stufe | Inhalt | Ergebnis | Risiko |
|---|---|---|---|
| **0 Absichern** | Persona-Matrix auf alle heutigen Gates erweitern (Tier und Objekt), Tabelle §5 dagegen verifizieren | Charakterisierungstests als Sicherheitsnetz | gering |
| **1 Datenmodell** | Tabellen §3.4, Seed nach §5, `member_club_functions.function_id`, Token trägt `perm` **zusätzlich** zu `club_functions` | Daten da, Verhalten unverändert | gering |
| **2 Prüfstellen umstellen** | `RequirePermission`, `policy.Can`. `Is*Like`/`Can*` intern auf Blöcke, dann die 90 `HasFunction`-Aufrufe Domäne für Domäne; SQL-Mengen (§2.3) auf Eigenschaften und Blöcke | Matrix-Tests unverändert grün | **hoch** (Umfang, Scoping) |
| **3 Admin-Oberfläche** | Seite §6, Routen `GET/POST/PUT /api/admin/club-functions`, Vorschau, SSE, Audit | Rechte änderbar | mittel |
| **4 Eigene Funktionen** | anlegen, archivieren; `kader_staff` für mannschaftsgebundene Funktionen über Trainer hinaus | neue Funktionen nutzbar | mittel |
| **5 Aufräumen** | `club_functions`-Claim, `RequireClubFunction`, Frontend-Namensprüfungen entfernen; Arch-Gate „kein Funktionsname im Code außer Seed“ | keine Altlast | gering |

Stufen 0 bis 2 lassen sich ausliefern, ohne dass jemand einen Unterschied bemerkt. Erst Stufe 3 macht die Funktion sichtbar. `main` bleibt dabei jederzeit beförderbar.

**Mechanischer Schutz** (analog zu Broadcast- und Goroutine-Gate):
- Arch-Test: kein `HasFunction("…")` und kein `'vorstand'`-Literal in Handlern, Ausnahmen nur Seed und Tests.
- Arch-Test: jeder Katalog-Block hat mindestens eine Prüfstelle, jede `RequirePermission` nennt einen Katalog-Block.
- Matrix-Tests laufen künftig über den Seed. Eine geänderte Seed-Zelle macht sie bewusst rot.

## 8. Risiken

| Risiko | Gegenmaßnahme |
|---|---|
| Ein Admin vergibt zu viel, z. B. `finanzen:S` an Trainer | Vorschau der Betroffenen, Audit-Eintrag, Hinweistext an sensiblen Blöcken (`finanzen`, `nutzer`, `mitglieder`) |
| Zero-Knowledge-Tresor: `finanzen:L` liefert Ciphertext | Unverändert ein zweiter Faktor: Ohne Tresor-Passphrase bleibt der Ciphertext unlesbar. Die Passphrase-Verteilung bleibt organisatorisch. |
| Selbstaussperrung | Unmöglich: `admin` umgeht alles und darf als Einziger sensible Blöcke ändern |
| Selbstbegünstigung durch Vorstand | §6.1: keine Änderung eigener Funktionen, keine Selbstzuweisung, keine sensiblen Blöcke; Tests je Regel |
| Rechte wirken bis zu 15 Minuten nach | SSE-Refresh für aktive Sitzungen; für sofortige Wirkung „Nutzer sperren“ |
| Scope-Fehler in Stufe 2 (Trainer sieht fremde Mannschaft) | Objekt-Matrix (`object_matrix_test.go`) mit Fixture „fremde Mannschaft“ für jeden mannschaftsfähigen Block |
| Fachliche Mengen (Empfänger, Chatgruppe) verschieben sich unbemerkt | Eigenschaften §3.3 explizit seeden, Tests auf Empfängermengen |
| Umfang Stufe 2 | Domänenweise PRs, je mit grünem Matrix-Test, kein Big Bang |
| Open-Source-Strategie | Positiv: Fest kodierte Funktionen eines einzelnen Vereins sind ein Hindernis für andere Vereine (vgl. `opensource-2-entbranding`). Freie Funktionen lösen das. |

## 9. Entscheidungen (16.10.2026)

| # | Frage | Entscheidung | Konsequenz |
|---|---|---|---|
| E1 | Geltungsbereich | **pro Funktion** (vereinsweit / mannschaftsgebunden) | einfache Matrix; „vereinsweit lesen, nur eigene schreiben“ braucht zwei Funktionen |
| E2 | Import und Massenlauf | **eigene Blöcke** | heutige Abstufung bleibt; zwei Spalten mehr |
| E3 | Vorstand-Beisitzer im Seed | **wie heute** (keine Rechte) | Umbau verhaltensneutral; Rechte danach frei über die Oberfläche |
| E4 | Spieler | **Systemfunktion** mit Eigenschaft „zählt als Spieler“, nicht löschbar | keine Datenänderung; Doppelpflege Funktion + Kader bleibt |
| E5 | Eltern | **außerhalb des Modells** (`family_links`, objektbezogen) | Eltern können nie versehentlich Vereinsrechte bekommen |
| E6 | Pflege | **admin + Vorstand eingeschränkt** (§6.1) | Entlastung des Admins; +2 Tage, mehr Testfälle |
| E6a | Vorstand weist sensible Funktionen zu | **ja, wie heute** | Kassiererwechsel bleibt Vorstandssache |
| E6b | Vorstand ändert eigene Funktionen | **nein** | schließt Selbstbegünstigung; Verhaltensänderung, ankündigen |

## 10. Aufwand (grobe Schätzung)

| Stufe | Umfang |
|---|---|
| 0 | 1–2 Tage (Matrix erweitern, §5 verifizieren) |
| 1 | 1–2 Tage |
| 2 | 6–10 Tage, domänenweise (members, games/kader, trainings/attendance, duties, videos, finance, chat/notify) |
| 3 | 4–5 Tage (inkl. Vorstands-Regeln §6.1 und deren Tests) |
| 4 | 2–3 Tage (`kader_staff`) |
| 5 | 1 Tag |

Der größte Brocken ist Stufe 2: 90 Prüfstellen in 27 Dateien plus 15 SQL-Stellen. Das spricht für den gestuften Weg mit unverändertem Verhalten bis einschließlich Stufe 2.
