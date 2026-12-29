# Chat encryption

`CHAT_E2EE` switches on end-to-end encryption for direct and group chats. It is off by default.

It uses the **Signal protocol** through Signal's own library `libsignal`, compiled for the browser
(`tools/signal-wasm`): PQXDH and the Triple Ratchet for messages between devices, Sender Keys for
groups. Members do not set up or confirm anything.

**Not externally audited.** The cryptographic library is Signal's. How TeamWERK uses it (device
lists, delivery, history transfer, reports) is our own work and has not been reviewed by a third
party. Signal does not support use of the library outside its own apps.

## Introducing it

1. **Web server first:** the content security policy must allow WebAssembly
   (`script-src 'self' 'wasm-unsafe-eval'`). Render the nginx configuration again from the template
   and reload nginx. With the old policy the browser blocks the library, and members cannot send.
2. Optional: set `CHAT_E2EE=prepare` and restart. Every device registers as soon as its member opens
   the app; messages are still stored as plain text. This avoids late deliveries after the switch.
3. Tell the people responsible for safeguarding. Nobody can look into chats in the database any
   more, only reported messages reach them. They must have opened the app once.
4. Set `CHAT_E2EE=on` and restart. The server now rejects plain-text messages.

Switching back to off is possible. Encrypted messages stay encrypted and readable on the
members' devices, and every app warns before it sends plain text again.

Migration `106` removes the tables of the earlier test version with recovery codes. Messages
encrypted with that version can no longer be opened. A binary that only knows migrations up to
`105` does not start its migration step on the new database.

## What the server still sees

- who writes to whom and when, group names and members, read receipts, reactions
- which devices a member uses (browser and system, last use)
- the number of poll options and all votes, but not the question or the option texts
- number and size of images; who reported whom, but not the content of the report
- **announcements** and all messages from before the switch: they stay plain text, and old
  backups contain them until they rotate out

## What changes for members

- Push messages show only the sender and "Verschlüsselte Nachricht".
- **Messages live on the devices.** A new device shows everything from then on. Older messages are
  copied from another device of the same member by scanning a QR code.
- **Losing the only device means losing the encrypted history.** The same happens when browser data
  is deleted. Neither the club nor the operator can restore it.
- A member who opens the app for the first time gets earlier messages as soon as the sender's
  device is online.
- New group members see only messages from the time they joined.
- Search in encrypted chats runs on the device.
- A device that was not used for 90 days is signed off. It registers again by itself; messages sent
  in between are delivered later when the sender's device is online.
- Each member can have 10 devices; the one unused for the longest time makes room.
- Analytics and Chromecast are off while `CHAT_E2EE=on`, because third-party scripts could read
  decrypted chats.

## Limits

- The server delivers the app. A compromised server could deliver a manipulated one that leaks
  messages. This is true for every web app, not for Signal or WhatsApp, which come from an app store.
- A malicious server can add a device to a member. The app reports new devices, to the member
  ("Warst du das?") and to chat partners, but does not block sending. This is the price for not
  asking members to confirm each other. Whoever needs certainty compares the code (lock icon,
  "Person prüfen"); that is optional.
- A malicious server can add a member to a group. The app names new readers. In direct chats it
  refuses to send.
- Messages are stored unencrypted in the browser's database. Whoever can use the unlocked device can
  read them, as with any messenger. Do not use encrypted chats on shared devices.
- Messages from closed accounts are redacted on the server. Copies on other members' devices
  disappear when the chat is next loaded there.
- Confidentiality is protected against future quantum computers, authenticity is not.
