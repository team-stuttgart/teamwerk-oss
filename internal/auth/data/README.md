# common-passwords.txt.gz

Common passwords that `validateNewPassword` rejects.

**Source:** "100k most used passwords" by the UK National Cyber Security Centre (NCSC), derived from
Have I Been Pwned, obtained through SecLists
(`Passwords/Common-Credentials/100k-most-used-passwords-NCSC.txt`).
Contains public sector information licensed under the
[Open Government Licence v3.0](https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/).

**Processing:** lower case, printable ASCII only, at least 4 characters, sorted and deduplicated
(about 96,000 entries), then `gzip -9 -n`.
