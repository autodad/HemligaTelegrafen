# Hemliga Telegrafen 📻

**Svenska** · [English](README.en.md) · [Translate the game](CONTRIBUTING.md#translate-the-game)

Ett morsekod-spel och en asynkron "hemlig radio"-chatt för barn (ca 8 år),
med retro-känsla av militärradio och hemliga agenter. Helt självhostat:
**ingen registrering, inga personuppgifter, inga externa anrop.**

**[▶ Spela direkt i webbläsaren](https://autodad.github.io/HemligaTelegrafen/)** –
träna morse som gäst och skicka hemliga telegram som länk, QR-kod eller på papper,
utan konto och utan egen server. Finns även [på engelska](https://autodad.github.io/HemligaTelegrafen/en/). Stjärnor och märken sparas bara i din webbläsare,
och efter första besöket fungerar spelet även offline.

Med [en egen server](#kör-en-egen-server) får agenterna också konton, radio och
inkorg, och en vuxen kan hålla ett öga på det som skickas.

## Så ser det ut

<table>
  <tr>
    <td align="center" width="33%"><img src="docs/screenshots/hem.webp" alt="Startsidan med utrustningstavlan, avatar, grad och uppdragsstapel" width="240"><br><sub><b>Hem</b> – tavlan fylls med prylar</sub></td>
    <td align="center" width="33%"><img src="docs/screenshots/uppdrag.webp" alt="Listan med träningsuppdrag och stjärnor" width="240"><br><sub><b>Träna</b> – åtta nivåer med stjärnor</sub></td>
    <td align="center" width="33%"><img src="docs/screenshots/skicka.webp" alt="Ett ord nycklas med telegrafnyckeln" width="240"><br><sub><b>Skicka</b> – nyckla ordet</sub></td>
  </tr>
  <tr>
    <td align="center" width="33%"><img src="docs/screenshots/lyssna.webp" alt="Avkodningsträdet tänds medan en bokstav spelas upp" width="240"><br><sub><b>Lyssna</b> – följ koden i trädet</sub></td>
    <td align="center" width="33%"><img src="docs/screenshots/radio.webp" alt="Ett telegram skrivs till en annan agent" width="240"><br><sub><b>Hemlig radio</b> – sänd telegram</sub></td>
    <td align="center" width="33%"><img src="docs/screenshots/telegram.webp" alt="Ett mottaget telegram avkodas bokstav för bokstav" width="240"><br><sub><b>Telegram</b> – avkoda en bokstav i taget</sub></td>
  </tr>
</table>

Agenterna på bilderna är påhittade.

## Funktioner

- **Telegrafnyckeln** – en stor taktil knapp (mus, touch eller mellanslag).
  Kort tryck = prick `·`, långt tryck = streck `–`. En krympande ring visar
  när bokstaven låses (generösa pauser anpassade för barn).
- **Avkodningsträdet** – animerat binärträd (prick = vänster, streck = höger)
  som tänder gren för gren i takt med ljudet. Tre hjälpnivåer:
  *Hela trädet*, *Sista noden*, *Proffs* (gömt).
- **Kodboken** – rutnät med bokstav + morse som pulserar som guidning och
  spelar upp bokstäverns mönster vid klick.
- **Träningsuppdrag** – 8 nivåer som introducerar bokstäver stegvis
  (E/T → I/M → A,N,S,O,L → R,K,D,U → B,F,G,H,J,P,V → C,Q,W,X,Y,Z → korta meningar
  → siffror och Å, Ä, Ö), först *skicka* (guidat) sedan
  *lyssna & avkoda*, med Farnsworth-timing och ökande tempo.
  Stjärnor (0–3), märken och en gradstege från *Nybörjare* via bland annat
  *Rekryt* och *Mästertelegrafist* till *Hemlig agent*, *detektiv*,
  *spökjägare* eller *spion*, beroende på avatar.
  I träningen finns siffrorna bara i nivå 8, som har ett eget träd och en egen
  kodbok, så att det inte blir för mycket för nybörjare.
- **En i taget** – i Lyssna och i telegrammen kan en bokstav spelas och
  besvaras innan nästa kommer.
- **Lek på startsidan** – logotypen är en morsenyckel (ton och röd stjärna), och
  med förstoringsglaset under tavlan kan man titta på sina prylar och sin avatar på nära håll.
  Fler märken ger fler saker: peruker och förklädnad på tavlan, karta och
  efterlysning på väggen och en medalj i ramen för varje svårighetsgrad där alla
  uppdrag är klara.
- **Hemlig radio** – sänd telegram till en annan agent. Mottagaren får
  blinkande "Nytt Telegram"-lampa, kan spela upp i tre hastigheter med
  ljud, lampa och träd, gissa innehållet (minispel) och sedan visa
  *Facit / Dekryptera*. Kodboken har A–Ö, och knappen *0–9* tar fram siffrorna.
- **Ljud** – Web Audio API: 680 Hz sinus med mjuk attack/release,
  radioknaster (valbart), fanfar + konfetti vid framgång, oscilloskop/VU,
  och en tydlig *Ljud av*-knapp.

## Kör en egen server

Du behöver Docker med Compose och Git. Kör som vanlig användare, utan `sudo`:

```sh
git clone https://github.com/autodad/HemligaTelegrafen.git
cd HemligaTelegrafen
sh installera.sh
```

Skriptet skapar `data` med rätt ägare, skapar `.env` med ett adminlösenord och
startar spelet på `http://localhost:8080`. Agenterna skapar du sedan i `/admin`.

**[Guide för föräldrar, steg för steg](docs/INSTALLERA.md)** – installation på
Linux, Mac och Windows, telefoner, säkerhetskopior, uppdatering och felsökning av
filrättigheter.

All speldata ligger i `./data`, utanför containern. Inställningar görs i `.env`
(se `.env.example`). Konton kan också hanteras i terminalen:
`docker compose run --rm agentctl list` (eller `create`, `passwd`, `delete` och
ett agentnamn).

## Kör utan Docker (för utvecklare)

```sh
# 1. Bygg (kräver Go 1.24+; CSS byggs en gång med node/npx)
make css      # genererar web/static/css/app.css (Tailwind, lokalt)
make build    # bin/telegrafen + bin/agentctl

# 2. Skapa konton (endast admin – ingen självregistrering)
./bin/agentctl seed-demo                 # skapar agent1 + agent2 med slumpade lösenord
#   eller: AGENT_PASSWORD=hemlig123 ./bin/agentctl create min-agent
./bin/agentctl list                      # visa konton
./bin/agentctl passwd agent1             # byt lösenord
./bin/agentctl delete agent1             # ta bort konto

# 3. Starta
./bin/telegrafen                         # lyssnar på http://localhost:8080
```

Logga in som `agent1` i en flik och `agent2` i en annan för att sända
telegram mellan agenter.

## Installera som app i telefonen

Sidan är en installerbar webbapp (manifest + ikoner + webbapp-taggar).

- **iPhone/iPad (Safari):** öppna sidan → *Dela* → **Lägg till på
  hemskärmen**. Appen startar utan webbläsarens ram och får
  Telegrafen-ikonen.
- **Android (Chrome):** menyn (⋮) → **Installera app**/**Lägg till på
  startskärmen**.
- Notera: Androids installationsdialog kräver **HTTPS** (t.ex. via
  Tailscale HTTPS eller en reverse-proxy) — över vanlig http fungerar
  fortfarande "Lägg till på startskärmen" som genväg.
- Databasen (`./data`) och cookies är oberoende av installationen —
  samma agent kan spela i både webbläsare och installerad app.

### Offline-läge

Träna morse funkar **offline** (tjänstearbetaren `sw.js` cachar appen,
konfigurationen och besökta sidor). Resultat från uppdrag offline köas i
webbläsaren och **synkas automatiskt** när radiorummet är uppkopplat igen.
Radio, inkorg och telegram kräver uppkoppling — sidorna visar det tydligt
offline, och meddelanden skickas inte. Adminsidorna cachas aldrig av
tjänstearbetaren.

### Den hemliga radion

På radion sitter en släckt lampa som glöder till ibland. Bakom den finns den
hemliga radion, där
ett meddelande kodas med ett gammalt chiffer innan det nycklas in: Caesar,
stavrullen (skytale), spegeln (Atbash), staketet eller kodordet (Vigenère).
Mottagaren avkodar först morsen och öppnar sedan kodknäckaren för att lista ut
chiffret. Nybörjare får veta vilket chiffer det är, och alla kan be om ledtrådar.

Ordfiltret läser meddelandet innan det kodas, och på `/mod` syns både klartexten
och den kodade texten.

### Gästläget

På inloggningssidan finns *Fortsätt som gäst* (`/gast/`): träningen, prylarna och
medaljerna utan konto. Allt sparas i webbläsaren, inget på servern. Radio och
inkorg kräver ett konto.

Gäster kan också skriva **hemliga telegram** (`/gast/hemlig/`) med samma chiffer som
i den hemliga radion. När koden är nycklad blir telegrammet en länk och en QR-kod
att klistra in i en chatt, mejla eller skriva ut. Mottagaren öppnar länken, avkodar
morsen och knäcker chiffret.

- Hela telegrammet ligger i länken efter `#`. Den delen skickar webbläsaren aldrig
  till servern, så inget sparas och ingen annan behöver lagra det.
- Det är en lek och ingen kryptering: den som har länken kan läsa telegrammet.
- Ordfiltret och `/mod` gäller inte här, eftersom inget passerar servern.
- Länken pekar på adressen där spelet körs. Från en server hemma går den bara att
  öppna för den som når servern.

Gästläget kan också läggas ut som en vanlig webbsida, helt utan server:

```sh
make gast BASE=/HemligaTelegrafen   # skriver sidan till dist/gast
sh scripts/publicera-gast.sh        # lägger ut den på GitHub Pages

# svenska på startadressen och engelska på /en/
SPRAK="sv en" sh scripts/publicera-gast.sh
```

Kör publiceringen igen när spelet har ändrats, annars ligger den gamla versionen kvar.

## Agentcentralen (/admin) och telegraf-tillsyn (/mod)

För den vuxna radioperatören: på `http://<värd>:8080/admin` skapas agenter,
får visningsnamn, byter namn, och deras slumpade lösenord byts mot sådana åttaåringar kommer
ihåg (t.ex. `dino123`). Dörren låses av miljövariabeln `HT_ADMIN_PASSWORD`
(minst **12 tecken**); är den tom – eller för kort – är hela `/admin`
avstängd. I Docker sätts variabeln i `.env`, som `installera.sh` skapar.

**Barnskydd:** i centralen kan en agent göras till **moderator**. Admin och
moderatorer redigerar **ordfiltret** (lägg till/ta bort; 12 startord ingår). Telegram
med ett filterord stoppas innan det sparas – barnet får en vänlig
uppmaning att skriva om, och försöket loggas. Siffror som ersätter bokstäver
(`1D1OT`) stoppas också. På `http://<värd>:8080/mod`
(**telegraf-tillsynen**, syns för admin och utsedda moderatorer, alla
andra får 404) granskas de senaste telegrammen med text och morse; elaka
telegram tas bort (de försvinner helt hos mottagaren), telegram som hamnat fel
kan få en ny mottagare, och elaka avsändare kan tystas i 24 timmar. Databasen migreras automatiskt vid start
(`schema_migrations`, transaktion per steg) så uppdateringar av en
befintlig `telegrafen.db` är säkra och bevarar all data.

| Variabel            | Default               | Beskrivning |
|---------------------|-----------------------|-------------|
| `HT_PORT`           | `8080`                | Bara i Docker: porten utåt |
| `HT_ADDR`           | `:8080`               | Lyssningsadress |
| `HT_DB`             | `data/telegrafen.db`  | SQLite-fil |
| `HT_SECURE_COOKIES` | `0`                   | `1` bakom HTTPS-reverse-proxy |
| `HT_EXTRA_LETTERS`  | (tom)                 | T.ex. `Å,Ä,Ö` för svenska bokstäver i det vanliga trädet och kodboken (radion har dem alltid) |
| `HT_LANG`           | `sv`                  | Språk, en mapp i `lang/`: `sv` eller `en` |
| `HT_THEME`          | (tom)                 | Tema, en mapp i `themes/`, t.ex. `marin` |
| `HT_ADMIN_PASSWORD` | (tom)                 | Låser `/admin`; minst 12 tecken |

## Språk och teman

En server har ett språk och ett tema, som väljs med `HT_LANG` och `HT_THEME`. Med
engelska ändras texterna, alfabetet, orden i träningen och startorden i ordfiltret.
Logotypen finns på engelska, men de andra texterna på inloggningsskylten är
fortfarande på svenska. Det är efterlysningen också, med flit. Logotyper utan text finns i `images/blank/`.

Översättningarna ligger i `lang/`, teman i `themes/`. **[CONTRIBUTING.md](CONTRIBUTING.md)**
(på engelska) beskriver hur man lägger till ett språk, ritar bilder eller gör ett tema.
`make sprak` visar hur långt översättningarna har kommit.

## Ordlistor

Träningens ord och meningar ligger i tabellen `wordlists` (`language`,
`level`, `text`, `kind`, `enabled`). Svenska (`sv`) läggs in av migrering 006, 007, 010 och 011.
Nya svenska ord läggs till i en **ny** numrerad migrering i
`internal/db/migrations/`; `go test ./internal/db` kontrollerar att varje
svenskt ord bara använder nivåns bokstäver. Andra språks ord ligger i
`lang/<kod>/words.json` och läggs in när servern startar. Ett enskilt ord stängs av med
`UPDATE wordlists SET enabled = 0 WHERE text = '...'`.
## Arkitektur

```
cmd/server        HTTP-server (Go stdlib, html/template, embed)
cmd/agentctl      CLI för kontohantering
internal/morse    Gemensam sanningskälla: alfabet, binärträd, timing, nivåer
internal/db       SQLite (modernc.org/sqlite, ren Go) + migreringar
internal/auth     bcrypt, sessionstokens (SHA-256 i DB), CSRF
internal/web      Routes, middleware, hanterare, httptest-täckning
cmd/sprak         Visar vad som saknas i översättningarna, lägger upp nya språk
lang/             Språken: texter, ord, bokstäver och bilder
themes/           Teman: färger och bilder
web/templates     Server-renderade sidor
web/static        Vanilla JS-moduler + genererad Tailwind-CSS
scripts/          Automatiserat webbläsar-röktest (playwright-core)
```

## Integritet & säkerhet (GDPR)

- Om agenten lagras bara `username`, ett valfritt visningsnamn, bcrypt-hash av
  lösenordet, spelinställningar och framsteg. Ingen e-post, inga
  riktiga namn, inga IP-loggar (loggningen skriver bara metod/sökväg/status/tid).
- Sessioner: slumpad token i HttpOnly/SameSite-cookie, endast SHA-256
  hash lagras; CSRF-token per session (header) + dubbel-submit vid inloggning.
- Strikt CSP (`default-src 'self'`), inga inline-script, inga externa
  fonter/CDN:er/spårning – allt serveras lokalt och bäddas in i binären.
- Telegram sparas som rå morsesekvens + text; klartext lämnas bara till
  mottagaren efter rätt gissning eller "Facit".

## Grafik (bakgrund & nyckel)

Originalbilderna ligger i `images/` (stora källfiler, ingår inte i binären).
Vid serverstart används optimerade kopior i `web/static/img/`:

```sh
# Nyckelknapp (transparent PNG, visas som telegrafknappen)
magick images/nyckel.png -resize 512x512 -strip -define png:compression-level=9 web/static/img/nyckel.png
# Bakgrund (träskrivbord, läggs under panelerna med mörk overlay)
magick images/bakgrund.jpeg -resize 1080x -strip -quality 82 web/static/img/bakgrund.jpeg
```

Tavlan, prylarna, extrasakerna (`peg_*`), inloggningsskylten, logotypen, förstoringsglaset,
menyns skylt och knappar (`button_*`) och avatarerna (små, och stora i `avatar/stor/` för förstoringsglaset) görs ur
originalen i `images/`. Behåll storlek och placering när du ändrar i dem:

```sh
python3 scripts/bilder.py      # kräver Pillow
```

Bilder till ett språk eller ett tema görs med `--fran` och `--till`, se
[CONTRIBUTING.md](CONTRIBUTING.md#draw-pictures).

Efter bildändringar: kör `make build` igen (bilderna bäddas in i binären).

## Utveckling

```sh
make test      # go test ./...
make vet       # go vet ./...
make css       # bygga om CSS vid template-/JS-ändringar
node --check web/static/js/*.js   # snabb syntaxkontroll
```

Automatiserat webbläsartest (kräver `npm i playwright-core` i `scripts/`
eller en global installation, samt chromium):

```sh
HT_DB=/tmp/smoke.db ./bin/agentctl seed-demo
HT_DB=/tmp/smoke.db HT_ADDR=:18082 ./bin/telegrafen &
# läs lösenorden från agentctl-utskriften, sedan:
PW1=... PW2=... BASE=http://127.0.0.1:18082 node scripts/browser-smoke.js
```

## Licens

[MIT](LICENSE) © 2026 Erik Littorin. Du får använda, ändra och sprida spelet
fritt, så länge licenstexten följer med.
