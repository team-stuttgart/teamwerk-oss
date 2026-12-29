## Context

Die Verschlüsselung soll ohne Zutun der Mitglieder laufen. TeamWERK ist eine Web-App: Der Code kommt vom Server, und der Browser kann Daten löschen. Signals Bibliothek gibt es fertig für Node, Android und iOS, nicht für Browser. Sie steht wie TeamWERK unter AGPL-3.0.

## Goals / Non-Goals

**Goals:** keine Einrichtung; Vorwärtsgeheimnis; mehrere Geräte; Server liest nichts mit; das Protokoll nicht selbst erfinden.

**Non-Goals:** Schutz vor einem Server, der manipulierten App-Code ausliefert; Verbergen von Metadaten; automatische Sicherung des Verlaufs.

## Decisions

- **D1 Signals eigene Bibliothek, als WebAssembly gebaut.** Alternative: eine Nachimplementierung in TypeScript. Verworfen, weil dann ungeprüfter Kryptocode entstünde. Preis: eine kleine Rust-Hülle, die bei Updates neu gebaut wird.
- **D2 Jeder Browser ein Gerät, automatisch angemeldet.** Alternative: ein Konto-Schlüssel mit Code wie bisher. Verworfen, weil genau das die Hürde war.
- **D3 Verlauf nur per QR-Code zwischen eigenen Geräten.** Alternative: Sicherung auf dem Server mit Passwort. Verworfen: Der Server kennt das Anmeldepasswort beim Login, eine zweite PIN wäre wieder eine Hürde. **Folge: Wer sein einziges Gerät verliert, verliert den verschlüsselten Verlauf.**
- **D4 Neue Geräte melden statt sperren.** Kontakte und die Person selbst sehen einen Hinweis; gesendet wird trotzdem, auch bei geprüften Personen. Ein bösartiger Server könnte so ein Gerät unterschieben, aber nicht unbemerkt.
- **D5 Der Client nennt alle Empfängergeräte, der Server prüft den Stand** (409 `devices_stale`). So geht keine Nachricht an eine veraltete Liste.
- **D6 Gruppen mit Sender Keys**, Schlüsselwechsel bei jedem wegfallenden Gerät und nach 14 Tagen.
- **D7 Nachlieferung durch das sendende Gerät.** Wer die App noch nie geöffnet hat, bekommt frühere Nachrichten, sobald dieses Gerät online ist. Es liefert nur an Personen, die beim Senden Empfänger waren.
- **D8 Lokale Daten liegen unverschlüsselt in IndexedDB.** Ein Schlüssel daneben brächte nichts; den Schutz leistet die Gerätesperre.
- **D9 Meldungen mit Prüfwert.** Die sendende Person legt sich beim Server auf einen Hash fest; damit belegt eine Meldung die Echtheit, ohne dass der Server den Text kennt.

## Risks / Trade-offs

- Signal sichert Dritten keine stabile Schnittstelle zu → Version fest, Tests gegen die echte Bibliothek, Anleitung in `tools/signal-wasm`.
- iOS kann Browserdaten löschen → dauerhafter Speicher wird angefragt; als Home-Bildschirm-App ist das Risiko kleiner. Auf echten Geräten zu prüfen.
- Geräte ohne Nutzung seit 90 Tagen werden abgemeldet; Nachlieferung danach nur, solange das sendende Gerät noch existiert.
- Zwei CSP-Header wirken gemeinsam → nginx muss vor dem Update neu gerendert werden.

## Migration Plan

nginx neu rendern, dann ausrollen. Migration 106 löscht die Schlüsseltabellen der Testfassung. Zurück geht es nur mit `migrate down`; die Testfassung startet mit einer Datenbank auf Stand 106 nicht.

## Open Questions

- Ist D3 (Verlust des Verlaufs beim einzigen Gerät) so gewollt?
