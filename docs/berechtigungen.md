# TeamWERK — Berechtigungen

Stand: Change `vereinsfunktionen-rechte`. Maßgeblich für einzelne Routen ist der Code: der
Routenbaum mit allen Gates steht in `internal/app/router.go`, die Zuordnung je Prüfstelle in
`openspec/changes/archive/2026-10-17-vereinsfunktionen-rechte/seed-mapping.md`. Diese Seite erklärt das Modell, sie listet keine Routen.

## Drei Dimensionen

| Dimension | Wo | Wirkung |
|---|---|---|
| **System-Rolle** | `users.role`: `admin` \| `standard` | `admin` besteht jede Prüfung und hat in jedem Rechte-Block „lesen + schreiben“ vereinsweit |
| **Vereinsfunktion** | `club_functions` + `member_club_functions` | verleiht je Rechte-Block eine Stufe; frei anlegbar unter *Einstellungen → Funktionen und Rechte* |
| **Beziehung** | Eigentum, `family_links`, Kader-Zugehörigkeit, Ordnerrechte | objektbezogen: eigenes Profil, eigene Kinder, eigene Dienste, Chat, eigene Mannschaft |

Eltern sind **keine** Vereinsfunktion. Der Elternstatus entsteht aus `family_links` und verleiht nie
einen Rechte-Block. Der Schlüssel `elternteil` ist reserviert.

## Rechte-Blöcke und Stufen

Jede Funktion trägt je Block eine Stufe: — kein Zugriff, **L** lesen oder **S** lesen + schreiben.
Blöcke ohne Lesesicht sind Schalter (aus oder S). Der Katalog steht in `internal/rights/catalog.go`
und lässt sich zur Laufzeit nicht erweitern.

| Block | lesen | schreiben | mannschaftsfähig | sensibel |
|---|---|---|---|---|
| `mitglieder` | Mitgliederliste vollständig, Detail, Export | anlegen, bearbeiten, löschen, Konten verknüpfen, Änderungsanträge | ja | ab S |
| `nutzer` | (Schalter) | Nutzer, Einladungen, Beitrittsanträge | nein | ja |
| `finanzen` | Bankdaten-Envelope, Beitragssätze, Beitragslauf | Bankdaten, SEPA-Stammdaten, Tresor, Beitragslauf | nein | ja |
| `vereinsdaten` | Saisonliste | Saisons, Teams, Stammvereine, Altersklassen | nein | |
| `spielbetrieb` | alle Spiele, alle Staffeln | Spiele, Treffpunkte, Hallen | ja | |
| `spielplan_import` | (Schalter) | H4A-Import, BWHV-Abruf und Staffel-Katalog | nein | |
| `kader` | Kader, Übungsgruppen, Kaderliste der Mitglieder | Kader und Übungsgruppen pflegen | ja | |
| `training` | Trainings, Anwesenheit, Trainingstagebuch fremder Mitglieder | Trainings, Serien, Anwesenheit erfassen, Trainingsnotiz | ja | |
| `dienste` | Dienstbörse aller Slots, Rangliste aller Teams | Slots, Regen, Ausrichter-Tag, Abhaken, Barablöse | ja | |
| `dienste_verwaltung` | (Schalter) | Diensttypen, Vorlagen, Dienst-Soll, Fremdeinträge, Bewirtung, Ausrichter | nein | |
| `dienste_massenlauf` | (Schalter) | Massen-Dienstregeneration | nein | |
| `spielberichte` | (Schalter) | Prüfwarteschlange: prüfen, zurückgeben, veröffentlichen | nein | |
| `videos` | Videos aller Mannschaften | hochladen, bearbeiten, löschen | ja | |
| `dokumente` | (Schalter) | Ordner auf oberster Ebene anlegen | nein | |
| `mitteilungen` | (Schalter) | Mitteilungen an Zielgruppen; vereinsweit zusätzlich jeden Nutzer finden und anschreiben | ja | |
| `chat_gruppen` | (Schalter) | Standardgruppen aller Mannschaften und Übungsgruppen sehen, auflösen und deren Mitglieder anschreiben | nein | |
| `termine_still` | (Schalter) | Termine ohne Benachrichtigung löschen | nein | |

Immer der System-Rolle `admin` vorbehalten und **nicht** vergebbar: „Testen als“, Wartungsmodus,
Passwort-Rotation, Aktivitätsprotokoll, Chat-Moderation, Dokumentenverwaltung gesamt.

## Geltungsbereich

Jede Funktion ist **vereinsweit** oder **mannschaftsgebunden**. Eine mannschaftsgebundene Funktion
(Seed: `trainer`) wirkt nur für die Kader, denen die Person in dieser Funktion zugeordnet ist, und nur
in mannschaftsfähigen Blöcken. Der Handler prüft dabei die Mannschaft am Objekt; das Router-Gate lässt
mannschaftsgebundene Rechte durch (`RequirePermission`), wo der Handler das tut, sonst nur vereinsweite
(`RequireClubPermission`).

Effektives Recht = Maximum über alle nicht archivierten Funktionen einer Person, getrennt nach
vereinsweit und mannschaftsgebunden.

## Eigenschaften einer Funktion

| Eigenschaft | Wirkung |
|---|---|
| Geltungsbereich | vereinsweit oder mannschaftsgebunden |
| extern erlaubt | darf an Mitgliedern mit Status `extern` stehen (Seed: `trainer`, `medien`) |
| Leitungsgruppe | Leitungs-Chatgruppe, Zugriffskreis der Trainer, Dienstbörse ohne Zielgruppenfilter (Seed: `vorstand`, `vorstand_beisitzer`, `sportliche_leitung`) |
| Chat-Sichtbarkeit als Default | Voreinstellung „im Chat sichtbar“ |
| zählt als Spieler | eigenes Trainingstagebuch, Anwesenheit, Zielgruppe „Spieler“ (Seed: `spieler`) |
| Systemfunktion | nicht archivierbar, Geltungsbereich und „zählt als Spieler“ fest (Seed: `spieler`, `trainer`) |

## Wer pflegt Funktionen (E6)

| Aktion | admin | vorstand |
|---|---|---|
| Funktion anlegen, umbenennen, beschreiben, archivieren | ja | ja, außer Funktionen, die er selbst innehat |
| nicht-sensible Blöcke setzen | ja | ja, außer bei eigenen Funktionen |
| sensible Blöcke (`finanzen`, `nutzer`, `mitglieder` ab S) | ja | nein |
| Eigenschaften | ja | nur Bezeichnung und Beschreibung |
| Funktion einem **anderen** Mitglied zuweisen, auch sensible | ja | ja |
| eigene Funktionen ändern, eigenes Konto mit einem Funktionsträger verknüpfen oder lösen | ja | nein (403) |

„Selbst innehaben“ entscheidet die Datenbank zum Zeitpunkt der Anfrage, nicht der Token. Das
Pflegerecht hängt fest am Schlüssel `vorstand` (`rights.MaintainerKey`) und ist bewusst kein Block —
sonst könnte sich eine Funktion das Pflegerecht selbst geben.

## Token und Aktualität

Login und Refresh schreiben die effektiven Stufen in den Access-Token (`perm`, `tperm`, `tkader`,
`fx`). Jede Änderung an Funktionen oder Zuweisungen sendet `permissions-changed` an die Betroffenen;
ihr Frontend holt sofort einen neuen Token. Ohne offene Sitzung gilt die Änderung spätestens nach
15 Minuten, der Laufzeit des Access-Tokens.

Das Frontend steuert Sichtbarkeit nur über die Capabilities und Navigationseinträge aus
`GET /api/me`. Seiten öffnen sich über `NavRoute`, also genau dann, wenn der Navigationseintrag
geliefert wird.

## Seed (Ausgangszustand)

| Block | spieler | trainer (M) | sportl. Leitung | vorstand | beisitzer | kassierer | medien |
|---|---|---|---|---|---|---|---|
| mitglieder | – | – | – | S | – | L | – |
| nutzer | – | – | – | S | – | – | – |
| finanzen | – | – | – | S | – | S | – |
| vereinsdaten | – | – | L | S | – | L | – |
| spielbetrieb | – | S | S | S | – | – | – |
| spielplan_import | – | – | – | S | – | – | – |
| kader | – | S | S | S | – | – | – |
| training | – | S | S | L | – | – | – |
| dienste | – | S | S | S | – | – | – |
| dienste_verwaltung | – | – | – | S | – | – | – |
| dienste_massenlauf | – | – | – | S | – | – | – |
| spielberichte | – | – | – | S | – | – | S |
| videos | – | S | S | S | – | – | – |
| dokumente | – | – | – | S | – | – | – |
| mitteilungen | – | S | S | S | – | – | – |
| chat_gruppen | – | – | S | S | – | – | – |
| termine_still | – | – | – | S | – | – | – |

(M) = mannschaftsgebunden. Die Mitgliederliste öffnet zusätzlich `kader: lesen` (Kaderpflege), die
Saisonliste zusätzlich `kader: lesen`.
