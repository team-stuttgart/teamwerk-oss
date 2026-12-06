# Proposal: Entwicklungskurven je Kompetenz und Trainer

## Why

Trainer sehen die Einzelbewertungen ihrer Kollegen heute nur innerhalb einer Runde
(Bewertungsmatrix). Über die Zeit zeigt die Spielerakte nur den Gesamtdurchschnitt
je Runde und je Bewertendem Anzahl und Durchschnitt. Ob sich ein Spieler in einer
Kompetenz entwickelt und ob die Trainer ihn gleich einschätzen, lässt sich so nicht
ablesen. Das Trainerteam will genau das im Gespräch nutzen: wo gehen die
Einschätzungen auseinander, wo entwickelt sich der Spieler.

Vorschlag mit Mockups (Desktop, Detail, Handy) und realitätsnahen Beispieldaten:
vboard „TeamWERK – Spielerentwicklung: Verlauf je Kompetenz und Trainer (Vorschlag)“.

## What Changes

- **Kompetenzverlauf in der API:** `GET /api/members/{id}/development` liefert
  zusätzlich `competency_series`: je Kompetenz und Runde die Werte je Bewertendem
  und den Durchschnitt über die abgegebenen Werte, sowie `rater_series`: je
  Bewertendem und Runde dessen Gesamtdurchschnitt (Mittel seiner
  Kompetenzwerte). Keine neue Route, keine neuen Rechte: wer den Verlauf lesen
  darf, sieht alle Bewertenden mit Namen, wie heute in der Runde.
- **Spielerakte › Entwicklung, „Kompetenzen im Verlauf“:** je Kompetenz ein
  kleines Diagramm mit einer dünnen Linie je Trainer und dem Schnitt als dicke
  Linie; Veränderung seit der ersten Runde; Hinweis „Abweichung n Pkt.“, wenn die
  Werte der Trainer in der jüngsten Runde mindestens 2 Punkte auseinanderliegen.
- **„Durchschnitt im Verlauf“** zeigt zusätzlich je Trainer dessen
  Gesamtdurchschnitt als dünne Linie. Die Auswahl „Alle Bewertenden“ wird durch
  eine Legende ersetzt, die zugleich Trainer ein- und ausblendet (gilt für alle
  Diagramme der Seite).
- **Detail je Kompetenz:** Klick öffnet ein Sheet mit großem Diagramm, Tabelle
  Trainer × Runde (nicht bewertet = „–“) und den Notizen, die dieser Kompetenz
  zugeordnet sind. Aus der Bewertungsmatrix einer Runde führt der Kompetenzname
  ebenfalls dorthin.
- Darstellung wie im bestehenden Verlaufsdiagramm: offene Runde grau hinterlegt,
  Schnitt dort als hohler Punkt (vorläufig); fehlender Wert = Lücke, nie 0.

## Impact

- Backend: `internal/development/member.go` (Antwort erweitern, Berechnung aus den
  schon geladenen Bewertungen, keine weitere Abfrage je Runde). Kein Schema.
- Frontend: `MemberDevelopmentView`, `DevelopmentChart` (mehrere Linien),
  neu `CompetencyTrends`, `CompetencySheet`; `lib/playerDevelopment.ts` (Typen).
  Farben nur über `brand-*`-Tokens, ab dem dritten Trainer zusätzlich gestrichelt.
- Rechte, Routen, Matrizen: unverändert.
- Doku: `docs/agent/domains/spielerentwicklung.md`, Benutzerhandbuch.

## Test-Anforderungen

| Route / Fläche | Test | Erwartet |
|---|---|---|
| `GET /api/members/{id}/development` | `TestMemberDevelopment_KompetenzverlaufJeBewertendem` | 200; je Kompetenz und Runde Werte je Bewertendem, Durchschnitt nur über abgegebene Werte |
| dto. | `TestMemberDevelopment_KompetenzverlaufLueckeStattNull` | Bewertender ohne Wert in einer Runde fehlt dort (kein 0), Schnitt unverändert |
| dto. | `TestMemberDevelopment_RaterSeriesGleichFilter` | `rater_series` eines Bewertenden = `series` mit `?rater=` desselben |
| dto. | `TestMemberDevelopment_ZurueckgezogeneBewertungFehlt` | zurückgezogene Bewertung erscheint in keiner Reihe |
| dto. | `TestMemberDevelopment_KompetenzverlaufFremdSpielerEltern` | 404 für Trainer eines fremden Kaders, Spieler und Eltern |
| Vitest `CompetencyTrends` | Diagramme je Kompetenz, Legende blendet Trainer aus, Hinweis Abweichung ab 2 Pkt. | — |
| Vitest `CompetencySheet` | Tabelle mit „–“ für fehlende Werte, nur Notizen der Kompetenz | — |

**Invariante:** Der Durchschnitt einer Kompetenz in einer Runde ist in Matrix,
Kompetenzprofil und Kompetenzverlauf derselbe Wert; Spieler und Eltern erhalten
weiterhin 404.
