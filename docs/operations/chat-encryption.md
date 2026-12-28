# Chat encryption

`CHAT_E2EE` switches on end-to-end encryption for direct and group chats. It is off by default.

**Not yet externally audited.** The protocol combines standard building blocks but is our own
design, and the post-quantum library has no known external audit. Have both reviewed before
relying on it in production.

## Introducing it

1. Set `CHAT_E2EE=prepare` and restart. Members are asked to set up a key and write down their
   recovery code. Messages are still stored as plain text.
2. Tell the people responsible for safeguarding. They need a key of their own, otherwise nobody
   can receive reports. Nobody can look into chats in the database any more.
3. Set `CHAT_E2EE=on` and restart. The server now rejects plain-text messages.

Switching back to off is possible. Encrypted messages stay encrypted and readable on the
members' devices, and every app warns before it sends plain text again.

## What the server still sees

- who writes to whom and when, group names and members, read receipts, reactions
- the number of poll options and all votes, but not the question or the option texts
- number and size of images; who reported whom, but not the content of the report
- **announcements** and all messages from before the switch: they stay plain text, and old
  backups contain them until they rotate out

## What changes for members

- Push messages show only the sender and "Verschlüsselte Nachricht".
- New group members see only messages from the time they joined.
- Search in encrypted chats runs on the device and covers the latest 2000 messages. Searching old
  plain-text messages and announcements is opt-in, because the server then sees the search term.
- A member who still has a working device can create a new recovery code there (lock icon in a
  chat). The old code then no longer opens the current backup, but it still opens the one in
  older database backups. If someone else may know the code, replace the key instead.
- Losing all devices **and** the recovery code means losing the encrypted history. Neither the
  club nor the operator can restore it.
- Analytics and Chromecast are off while `CHAT_E2EE=on`, because third-party scripts could read
  decrypted chats.

## Limits

- The server delivers the app. A compromised server could deliver a manipulated one that leaks
  keys. This is true for every web app and is not changed by post-quantum cryptography.
- Keys are trusted on first contact. Only comparing safety numbers (scan the QR code behind the
  lock icon, or read out the digits) proves that the server did not
  substitute a key the first time. Afterwards the app reports changed keys and new readers.
- A malicious server can add a member to a group. The app names everybody who newly receives the
  key, but does not block sending in groups (it does in direct chats).
- There is no forward secrecy: whoever obtains a member's key can read what that member could
  read, including older messages, until the member replaces the key.
- Signatures are classical (Ed25519). Only confidentiality is protected against future quantum
  computers, not authenticity.
- The key stays on a device after signing out. Do not set it up on shared devices.
