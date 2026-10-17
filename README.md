# TeamWERK

Interne Verwaltungsplattform für Handballvereine: Mitglieder, Mannschaften und
Kader, Spiele und Trainings, Dienste (Kuchen, Kasse, Zeitnehmer …),
Mitfahrgelegenheiten, Chat, Dokumente, Spielberichte, Videos und der jährliche
SEPA-Beitragslauf. Läuft im Browser und als installierbare App (PWA) mit
Push-Benachrichtigungen.

Jeder Verein betreibt **seine eigene Instanz**: eine Go-Binary mit eingebettetem
Frontend und einer SQLite-Datei, ausgelegt für einen kleinen VPS (1 GB RAM).
Vereinsname, Logo, Farben, Datenschutzerklärung und Begrüßungsmail kommen aus der
Konfiguration bzw. werden in der App gepflegt — nichts davon steht im Code.

## Funktionen (Auswahl)

- **Mitglieder & Rollen:** System-Rolle (admin/standard) plus Vereinsfunktionen
  (Trainer, Vorstand, Kassierer, Medien …), Eltern-Kind-Verknüpfungen
- **Termine:** Spiele, Trainings, Rückmeldungen, Anwesenheiten, iCal-Feed,
  Spielplan-Import aus Handball4All
- **Dienste:** Dienstbörse, Vorlagen je Spieltag, faire Verteilung, Erinnerungen
- **Kommunikation:** Chat mit Gruppen und Umfragen, Push und E-Mail
- **Finanzen:** SEPA-Beitragslauf; Bankdaten **Ende-zu-Ende verschlüsselt** —
  der Server sieht nie Klartext
- **Verband:** Tabellen, Spielpläne und Statistiken aus den öffentlichen
  BWHV-/Handball4All-Daten
- **Videos:** Spielvideos per Desktop-Encoder hochladen, HLS-Wiedergabe,
  AirPlay/Chromecast

## Technik

Go 1.26 (Chi, `database/sql`, SQLite ohne CGo) · React 19 + Tailwind v4 (Vite) ·
JWT-Auth · Spezifikationsgetrieben mit [OpenSpec](https://github.com/Fission-AI/OpenSpec)
(`openspec/specs`).

## Loslegen

```bash
cp .env.example .env            # JWT_SECRET setzen (openssl rand -base64 48)
make init                       # Abhängigkeiten, Git-Hooks
go run ./cmd/teamwerk           # Backend auf :8080
cd web && pnpm dev              # Frontend auf :5173 (proxyt /api)
make test                       # Go- und Frontend-Tests
```

Lokal auf einem Rechner betreiben (`make local-setup && make local-run`):
[`docs/LOKAL.md`](docs/LOKAL.md). Eigene Instanz betreiben: [`docs/SELF_HOSTING.md`](docs/SELF_HOSTING.md).
Mitmachen: [`CONTRIBUTING.md`](CONTRIBUTING.md). Sicherheitslücken bitte
**nicht** als Issue, sondern wie in [`SECURITY.md`](SECURITY.md) beschrieben melden.

## Lizenz

TeamWERK steht unter der [GNU Affero General Public License v3.0](LICENSE)
(AGPL-3.0-only). Wer TeamWERK verändert und anderen über ein Netzwerk zur
Nutzung anbietet, muss ihnen den Quellcode der geänderten Fassung zugänglich
machen; die App verlinkt dafür in der Fußzeile auf `SOURCE_URL`.

Die mitgelieferte Schrift Hanken Grotesk steht unter der SIL Open Font License
([`web/public/fonts/OFL.txt`](web/public/fonts/OFL.txt)).

**Name:** „TeamWERK“ bezeichnet dieses Projekt. Wer auf Basis des Codes eine
eigene, öffentlich angebotene Anwendung baut, gibt ihr bitte einen eigenen Namen.
