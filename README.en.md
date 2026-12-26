# The Secret Telegraph 📻

[Svenska](README.md) · **English**

A Morse code game and a "secret radio" for children around eight, with the feel of old
military radios and secret agents. The Swedish name is *Hemliga Telegrafen*. There is
**no registration, no personal data and no calls to other services.**

**[▶ Play in the browser](https://autodad.github.io/HemligaTelegrafen/en/)** – train Morse code
as a guest and send secret telegrams, without an account.

## What's in it

- **Training:** eight levels, from E and T to whole sentences and digits. Children key
  the letters with a telegraph key, or listen and decode with the help of a tree that
  lights up. They earn stars, badges, ranks and gadgets.
- **Radio:** agents on the same server send each other telegrams in Morse code.
- **Secret telegrams:** messages hidden with old ciphers such as Caesar, the scytale and
  Vigenère. Guests can send them as a link, a QR code or on paper.
- **For grown-ups:** you create the accounts at `/admin`. There is a word filter, and at
  `/mod` you can review telegrams, remove them and mute senders.
- **Offline:** training works without internet after the first visit.

## Run your own server in English

You need Git and Docker with Compose. Run this as a normal user, without `sudo`:

```sh
git clone https://github.com/autodad/HemligaTelegrafen.git
cd HemligaTelegrafen
sh installera.sh                 # creates .env with an admin password and starts the game
echo 'HT_LANG=en' >> .env        # switch to English
docker compose up -d
```

Open `http://localhost:8080/admin`, log in with `HT_ADMIN_PASSWORD` from `.env` and
create the agents. They log in at `http://localhost:8080`.

Add `HT_THEME=marin` to `.env` for a blue theme. The other settings are described in
[.env.example](.env.example) and the [Swedish README](README.md), both in Swedish.

The login plaque still has some Swedish text.

## Translate it, draw for it or give it a new look

**[CONTRIBUTING.md](CONTRIBUTING.md)** explains step by step how to:

- [translate the game](CONTRIBUTING.md#translate-the-game) – you only edit text files
- [draw pictures](CONTRIBUTING.md#draw-pictures) for a language or a theme
- [make a theme](CONTRIBUTING.md#make-a-theme) with your own colours

You don't need to know Swedish. The English translation is there to work from.

| Language | Code | Texts and words | Pictures |
|----------|------|-----------------|----------|
| Swedish  | `sv` | ✓ | ✓ |
| English  | `en` | ✓ | login plaque wanted |

## Licence

[MIT](LICENSE) © 2026 Erik Littorin.
