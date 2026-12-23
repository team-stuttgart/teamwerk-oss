# Guide for the board and treasurer

Describes the default rights of *Vorstand* (board) and *Kassierer* (treasurer). A club can
change them; see [Roles and permissions](permissions.md). The associate board member
(*Beisitzer*) has no additional rights by default.

## First steps in a new instance

1. *Einstellungen → Verein*: create a **season** and activate it. Without an active season,
   fixtures and duties do not work.
2. Same page: age-group rules, parent clubs, venues, association names, privacy policy.
3. *Einstellungen → Dienste*: duty types with instructions, and templates.
4. *Einstellungen → Mitglieder*: the welcome email. Files in *Dokumente* marked as welcome
   attachment are sent with it.
5. *Verwaltung → Kader*: create the teams for the season.
6. *Verwaltung → Mitglieder*: create or import members, then invite accounts.
7. *Einstellungen → Finanzen*: set up the [vault](#vault), SEPA details and fee rates.

## Members

*Verwaltung → Mitglieder*:

- **Create, import, export:** *+ Neu*, and the arrow next to it. The CSV import shows a
  preview and can append, update or enrich. Member numbers are assigned automatically.
- **Family:** link parents on the *Familie* tab. A child without a login can get a proxy
  account, so that duties can be assigned to it.
- **Change requests:** filter for members with open requests, open the member, accept or
  reject. Unlock the vault first to see requested bank details.

| Status | Meaning |
|---|---|
| aktiv | regular member |
| anwaerter | on trial, not yet a full member |
| foerderkind | guest or talent child who trains with a group, pays no fee |
| verletzt / pausiert | temporarily inactive, remains a member |
| passiv | supporting member with its own fee rate |
| extern | helper or coach without membership |
| ausgetreten | has left; the leaving date is required |

## Accounts

*Verwaltung → Nutzerverwaltung*:

- **Invite** one person or import a CSV; approve or reject membership requests.
- **Activate** a child's account and set the parent's email address for it.
- **Close an account** when someone leaves. Choose a level: close only, *pseudonymise*
  (contact details, photo and chat content are deleted, the name becomes a placeholder) or
  *anonymise* (also removes the link to the member). Closing is **final**; someone who
  returns gets a new account. Backups still contain the removed data until they expire.

## Functions and rights

*Einstellungen → Funktionen und Rechte* defines club functions and what they may do. A
preview shows who gains or loses rights before you save. The board cannot change functions
its member holds, nor grant sensitive rights; an administrator does that.

## Duties across the club

*Einstellungen → Dienste* contains duty types, templates, duty targets, catering rotation,
home-day organisers and automatic invitations to help. After changing templates,
the bulk run regenerates duties for many matches at once and shows a preview first.

## Vault

Bank details and SEPA mandates are encrypted in the browser. The server stores only
encrypted data and cannot read it.

- **Set up** once in *Einstellungen → Finanzen → Tresor* with a shared passphrase of at
  least 12 characters.
- **Unlock** it before working with bank details. It locks after 30 minutes without
  activity, also if the computer was asleep, and when you sign out.
- **Change the passphrase** when someone who knows it leaves. Only an administrator can do
  this. Existing data stays readable with the new passphrase.

> **There is no recovery.** If everyone forgets the passphrase, all bank details are lost.
> At least two people should know it, and it should be stored safely.

Do not save a member's bank tab while the vault is locked: the fields appear empty even if
data exists.

## Membership fee run

1. Check in *Finanzen* that the club's SEPA details and fee rates are complete. A new rate
   gets a start date; old rates remain as history.
2. Unlock the vault.
3. *Verwaltung → Beitragslauf*: choose the season and review the preview. Excluded members
   show a reason, such as a missing mandate.
4. Set the collection date and download the XML file. It is created in your browser.
5. Submit the file to the bank.
6. **After** the bank has processed it, choose *Lauf bestätigen* and mark failed
   collections. This writes to the season log and cannot be undone.

## Safeguarding

*Verwaltung → Kinderschutz* tracks four records for people who work with children: code
of honour, voluntary commitment, extended certificate of good conduct and awareness
training.

- An administrator decides per club function whether records are required.
- Records show as valid, expiring soon (8 weeks before), expired or missing. Validity
  periods are configurable.
- Only the minimum is stored: "presented" or a month, never a copy of the certificate.
- Certificate details are deleted three months after the person stops needing them.

Check retention rules against the law that applies to your club; TeamWERK's defaults
follow the German Child and Youth Welfare Act.
