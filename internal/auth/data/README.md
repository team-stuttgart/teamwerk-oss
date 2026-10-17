# common-passwords.txt.gz

Liste häufig verwendeter Passwörter, gegen die `validateNewPassword` neue Passwörter
prüft (Passwort-Rotation, Mindeststandard „kein gängiges Passwort“).

**Quelle:** „100k most used passwords“ des UK National Cyber Security Centre (NCSC),
abgeleitet aus Have I Been Pwned, bezogen über SecLists
(`Passwords/Common-Credentials/100k-most-used-passwords-NCSC.txt`).
Veröffentlicht unter der Open Government Licence v3.0
(<https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/>).
Contains public sector information licensed under the Open Government Licence v3.0.

**Aufbereitung:** in Kleinbuchstaben, nur druckbares ASCII, mindestens 4 Zeichen,
sortiert und dedupliziert (≈ 96 000 Einträge), dann `gzip -9 -n`.
