## Context

Einzelner Server je Verein, PWA, Gruppen bis zu einigen hundert Personen, viele Mitglieder mit mehreren Geräten.

## Decisions

Q1–Q9 hat der Auftraggeber bestätigt. **D2–D6 sind Annahmen nach Empfehlung und noch zu bestätigen.**

- **D1 Protokoll (bestätigt am 28.12.2026):** Chat-Schlüssel mit Generationen statt MLS oder Signal. MLS bietet Forward Secrecy, aber die Wiederherstellung per Code hebt sie weitgehend auf, und die Post-Quantum-Suiten sind noch ein Entwurf. Folge: Ein gestohlener Konto-Schlüssel öffnet den Verlauf dieser Person.
- **D2 Verlauf:** Neue Mitglieder sehen Nachrichten ab ihrem Beitritt.
- **D3 Mitglieder ohne Schlüssel** blockieren die Gruppe nicht; ein anderes Gerät reicht den Chat-Schlüssel nach.
- **D4 Schlüsselwechsel:** Hinweis im Chat; bei geprüften Personen ist Senden bis zur Bestätigung gesperrt.
- **D5 Meldungen** gehen an den Block `kinderschutz`, nie an die gemeldete Person, und werden 12 Monate nach Abschluss gelöscht. Weitergegeben wird nur der Schlüssel der gemeldeten Nachrichten.
- **D6 Fremdskripte** sind bei `on` gesperrt. Chromecast in einem eigenen Dokument ist nicht umgesetzt, die Funktion entfällt dann.

## Risks

- Eigenes Protokoll aus Standardbausteinen, `@noble/post-quantum` ohne bekanntes externes Audit → externe Prüfung vor dem produktiven Einsatz. Durch das Hybridverfahren bleibt X25519 als zweite Sicherung.
- Der Server liefert den Code aus und meldet die Mitgliederliste. Ein bösartiger Server kann Code austauschen oder ein sichtbares Mitglied hinzufügen.
- Prüfmarkierungen (Sicherheitsnummern) gelten nur auf dem Gerät, auf dem sie gesetzt wurden.
- Bilder sind nicht Teil einer Meldung.
