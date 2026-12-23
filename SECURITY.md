# Security

TeamWERK holds personal data of club members, many of them minors. We take security reports
seriously.

## Reporting a vulnerability

Please **do not open a public issue**. Use GitHub's **private vulnerability reporting**: tab
*Security* → *Report a vulnerability*. Only the maintainers can see it.

Tell us the affected version or commit, the steps to reproduce, and what happens. Do not include
real member data.

We usually confirm receipt within a week, agree on a date for disclosure with you, and credit you in
the release notes if you wish.

A vulnerability in one club's **instance** (configuration, server) should go to that club.

## Supported versions

Only the **latest release** receives security fixes. Migrations are additive, so updating to the
latest version is the intended path.

## Design assumptions

A report that disproves one of these is especially valuable:

- Bank details and SEPA mandates are encrypted in the browser. The server has no key.
- Routes check rights on the individual object. Tests in `internal/permissions` cover routes with an
  ID in the path.
- Uploads are identified by content, not by file extension or claimed type.
- Administrators work with standard rights until they take on the admin role with their password,
  for a limited time.
