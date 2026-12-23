# SEPA XSD schemas

DK-TVS (Technical Validation Subset) for pain.008.001.08 (SEPA direct debit).
`sepaXml.xsd.test.ts` checks every change to `sepaXml.ts` against this real bank schema with
`xmllint`.

## File

**`pain.008.001.08_GBIC_5.xsd`**: DK-TVS for SEPA core direct debits, based on pain.008.001.08.

- **Source:** ebics.de → *Datenformate* → *Ergänzende Dokumente*,
  `DK-TVS_SEPA_GBIC_5zzglISO_Originale.zip`
- **Publisher:** Die Deutsche Kreditwirtschaft (DK), 1 April 2025
- **Valid from:** 5 October 2025 (*Anlage 3* V3.9)
- **Verified:** validates the official DK example `pain.008.001.08.xml` from
  `XML-Beispiele_SEPA.zip`

## Updating to a new DK-TVS version (GBIC_6 or later)

1. Look for the new version of *Anlage 3* at https://www.ebics.de/de/datenformate and download the
   matching schema bundle, usually `DK-TVS_SEPA_GBIC_<n>zzglISO_Originale.zip`.
2. Extract `pain.008.001.XX_GBIC_<n>.xsd` and replace the file here, including its name.
3. Validate the official example file against the new XSD. It must report `validates`:

   ```bash
   xmllint --noout --schema pain.008.001.XX_GBIC_<n>.xsd pain.008.001.XX.xml
   ```
4. Adapt the path in `web/src/lib/sepaXml.xsd.test.ts` (`const XSD = …`).
5. If the ISO version changes (such as to `pain.008.001.10`), also change the constant `PAIN_NS` in
   `web/src/lib/sepaXml.ts` and the requirement *Unterstützte SEPA-XML-Schema-Version* in
   `openspec/specs/sepa-beitragslauf/spec.md`.
6. Run `pnpm -C web exec vitest run src/lib/sepaXml`. All tests must pass.

## Requirement

`xmllint` (part of libxml2). Preinstalled on macOS; on Linux, install `libxml2-utils`. If it is
missing, the test is skipped with a visible notice; in CI it fails.
