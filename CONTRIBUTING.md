# Contributing

Thank you for wanting to help! You can write issues and pull requests in English
or Swedish. The code and its comments are in Swedish, but you don't need to read
them to translate the game, draw new pictures or make a theme.

- [Translate the game](#translate-the-game)
- [Draw pictures](#draw-pictures)
- [Make a theme](#make-a-theme)
- [Change the code](#change-the-code)

You need [Go](https://go.dev/dl/) (the version in `go.mod` or newer) to try your
changes. Docker works too.

A server runs one language and one theme, chosen when it starts:

```sh
make build
AGENT_PASSWORD=dino123 HT_LANG=en ./bin/agentctl create fox
HT_LANG=en HT_THEME=marin ./bin/telegrafen     # http://localhost:8080
```

With Docker, set `HT_LANG` and `HT_THEME` in `.env`. Files in `lang/` and
`themes/` are built into the program, so run `make build` again after a change.

## Translate the game

Every language is a folder in `lang/`. This creates one for German:

```sh
go run ./cmd/sprak -ny de
```

| File | What it holds |
|------|---------------|
| `lang.json`  | The language's name, its own letters, month names and the first words in the word filter |
| `texts.json` | Every text in the game: Swedish on the left, your translation on the right |
| `words.json` | The words children practise on, level by level |
| `img/`       | Optional pictures, see [Draw pictures](#draw-pictures) |

If you don't read Swedish, keep `lang/en/texts.json` open next to yours. Both files
have the same texts in the same order.

Check your work at any time:

```sh
make sprak
```

It lists missing texts, texts that no longer exist, and mistakes. A half-finished
translation is welcome: a missing text is shown in Swedish until someone adds it. The
word lists do need to be complete, since a level without words can't be played.

### Texts

- Keep `{0}`, `{1}` and `%s`. The game puts names and numbers there. You may move
  them within the sentence. `%S` is `%s` with the capital letter kept, which German
  needs: `"Fält%s": "Feld-%S"`.
- Keep HTML tags such as `<strong>` exactly as they are.
- The readers are about eight years old. Prefer short, everyday words.
- Buttons are small. Look at the game on a phone-sized screen when you are done.
- "The alphabet backwards: A becomes Z and B becomes Y" must fit your alphabet. In
  Swedish, A becomes Ö. The name of level 8, "Digits", should mention your extra
  letters if you have any.

### Letters

The game teaches A–Z in the same order in every language. Letters beyond A–Z go in
`lang.json` with their Morse code. They are taught in level 8, together with the
digits, and are placed last in the alphabet:

```json
"letters": [
  { "char": "Ä", "code": ".-.-" },
  { "char": "Ö", "code": "---." },
  { "char": "Ü", "code": "..--" }
]
```

Only languages written with the Latin alphabet work today. Greek, Cyrillic and others
need changes in `internal/morse` first. Open an issue if you want to work on that.

### Words

Don't translate the Swedish words. Pick words that children know in your language. Each
level may only use the letters learned so far:

| Level | New letters | Content |
|-------|-------------|---------|
| 1 | E T | Short words. Real words are rare here, so `TET` is fine |
| 2 | I M | Short words |
| 3 | A N S O L | Words |
| 4 | R K D U | Words |
| 5 | B F G H J P V | Words |
| 6 | C Q W X Y Z | Words |
| 7 | none | Sentences of 2–6 words |
| 8 | digits and your extra letters | Numbers and words with the new letters |

Use capitals and no punctuation. A level needs at least 8 words, and 50 or more keeps
it fun. Every new letter must appear in at least one word.

`filter` in `lang.json` holds words that are stopped in telegrams. A dozen common
insults is enough, since every server can add its own. Leave out words that also have an
innocent meaning.

A server adds new words from `words.json` when it restarts. Words you remove stay in
databases that already have them.

### The README

Add your language to the table in `README.en.md`. If you like, also translate that file
as `README.<code>.md` and link to it at the top of the other READMEs.

## Draw pictures

A picture in `lang/<code>/img/` or `themes/<name>/img/` replaces the picture with the
same name in `web/static/img/`. If both have it, the theme's picture is used. Include
only the ones you change.

These pictures have Swedish text in them and need a version for each language:

| File in the game | Original in `images/` | Size of original | Text |
|------------------|-----------------------|------------------|------|
| `logo_big.png` | `logo_big.png` | 2048×2048 | The name of the game |
| `logo_banner.png` | `Logo_banner.png` | 2986×1280 | The name of the game |
| `agent-board-empty.webp` | `agent-board-empty.png` | 2688×1512 | The name of the game |
| `login-plaque.webp` | `login_screen.png` | 1728×2304 | Name, "Log in, agent", field labels and the button |
| `peg-efterlyst.webp` | `peg_efterlyst.jpeg` | 1728×2304 | A "Wanted" poster |

Logos without text are in `images/blank/`, ready for you to write the name in your
language. Save them as PNG with a transparent background; JPEG gives them a black box.
You only need to draw the logo once: if your folder has no `agent-board-empty.png`, the
script below puts your `logo_big.png` on the board for you, and in the same way on the
login plaque if there is no `login_screen.png`.

English has the logo everywhere, but the other texts on the login plaque are still in
Swedish. A new plaque is welcome. The poster stays in Swedish on purpose: children can
learn "Efterlyst" from it, the way Swedish children learn "R.I.P." from American cartoons.
You may of course translate it for your language.

Keep the size of the original and the position of everything in it. The game places
the login fields, the button and the gadgets on top of the picture.

Put your originals in a folder of their own, with the same names as in `images/`, and
let the script make the game's versions (needs Python with Pillow). For German, with the
originals in `images/de/`:

```sh
python3 scripts/bilder.py --fran images/de --till lang/de/img
```

Include the originals in your pull request if you can, so that others can keep working on
them.

## Make a theme

Copy `themes/marin` and give the folder a new name.

- `theme.json` holds the name and the colour of the phone's status bar and start screen.
- `theme.css` is loaded after the game's own CSS. Changing the colour variables is
  often enough. They are listed under `:root` in `web/tailwind/input.css`, written as
  `red green blue`.
- `img/` holds pictures that replace the originals. A theme can also replace other
  files in `web/static/`, with the same path.

Keep the text easy to read against the background, and check the home page, a training
mission, the radio and the secret radio. A theme must not load anything from other
websites. The browser blocks it, and the game promises not to.

Avoid text in theme pictures. A theme goes before the language, so text in it would
appear in every language.

## Change the code

```sh
make test     # all tests
make vet
make css      # after changing classes in templates, JavaScript or input.css (needs Node)
```

New texts are written in Swedish where they are used and wrapped so that they can be
translated: `{{t "Träna"}}` in templates (`{{th …}}` when the text contains HTML),
`t('Rätt!')` in JavaScript and `s.t("…")` in Go. Then update the English file and
fill in the new lines:

```sh
go run ./cmd/sprak -synk en
```

The tests fail if English is incomplete. Write to an issue if you don't know Swedish;
we are happy to help with the wording.

The browser tests in `scripts/*-smoke.js` look for Swedish texts, so run them against
a server without `HT_LANG`.

## Licence

The game has an [MIT licence](LICENSE), and what you contribute gets the same licence.
Only send pictures, sounds and texts that you made yourself or have the right to share
under those terms, and say in the pull request if a picture was made with an AI tool.
