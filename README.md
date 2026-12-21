# Hemliga Telegrafen 📻

Ett morsekod-spel och en asynkron "hemlig radio"-chatt för barn (ca 8 år),
med retro-känsla av militärradio och hemliga agenter. Helt självhostat:
**ingen registrering, inga personuppgifter, inga externa anrop.**

## Funktioner

- **Telegrafnyckeln** – en stor taktil knapp (mus, touch eller mellanslag).
  Kort tryck = prick `·`, långt tryck = streck `–`. En krympande ring visar
  när bokstaven låses (generösa pauser anpassade för barn).
- **Avkodningsträdet** – animerat binärträd (prick = vänster, streck = höger)
  som tänder gren för gren i takt med ljudet. Tre hjälpnivåer:
  *Hela trädet*, *Sista noden*, *Proffs* (gömt).
- **Kodboken** – rutnät med bokstav + morse som pulserar som guidning och
  spelar upp bokstäverns mönster vid klick.
- **Träningsuppdrag** – 7 nivåer som introducerar bokstäver stegvis
  (E/T → I/M → A,N,S,O,L → R,K,D,U → B,F,G,H,J,P,V → C,Q,W,X,Y,Z → korta meningar), först *skicka* (guidat) sedan
  *lyssna & avkoda*, med Farnsworth-timing och ökande tempo.
  Stjärnor (0–3), agentgrader (*Rekryt → Spanare → Kodknäckare →
  Mästertelegrafist*) och märken sparas i SQLite.
- **Hemlig radio** – sänd telegram till en annan agent. Mottagaren får
  blinkande "Nytt Telegram"-lampa, kan spela upp i tre hastigheter med
  ljud, lampa och träd, gissa innehållet (minispel) och sedan visa
  *Facit / Dekryptera*.
- **Ljud** – Web Audio API: 680 Hz sinus med mjuk attack/release,
  radioknaster (valbart), fanfar + konfetti vid framgång, oscilloskop/VU,
  och en tydlig *Ljud av*-knapp.

## Kom igång

```sh
# 1. Bygg (kräver Go 1.22+; CSS byggs en gång med node/npx)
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

## Kör i Docker (Alpine 3.25 + Go 1.26.12)

```sh
# 1. Starta stacken (bygger imagen första gången)
docker compose up -d --build

# 2. Skapa konton via agentctl-tjänsten
docker compose run --rm agentctl create agent1
docker compose run --rm agentctl create agent2
#   lösenorden skrivs ut en gång – sista ordet på sista raden
#   (andra kommandon: list, passwd agent1, delete agent1, seed-demo)

# 3. Spela
#   http://localhost:8080
```

Databasen ligger i mappen **`./data` i projektet** – utanför containern.
Den följer alltså med när du bygger om eller uppdaterar containern; bara
`containern` byts, `data/` består. Containern körs som värddatorns
användare (uid/gid 1000 i default, ställ in `HT_UID`/`HT_GID` i `.env` om
mappen ägs av någon annan) och mounten är märkt med `:z` för SELinux
(Fedora/RHEL). Backup och återställning är bara att kopiera mappen:

```sh
docker compose stop            # tryggest vid backup
cp -a data data-backup-$(date +%F)
docker compose start
```

Inställningar görs i `docker-compose.yml` (`HT_SECURE_COOKIES=1` bakom
HTTPS-reverse-proxy, `HT_EXTRA_LETTERS` för Å/Ä/Ö, annars se tabellen
under *Miljövariabler*). Byt port genom att ändra `"8080:8080"` i
`ports:`. Vill du se databasen som en vanlig mapp i stället för volym,
byt volymraden mot `- ./data:/data` och se till att mappen är skrivbar
av containeranvändaren (uid 100, se Dockerfile).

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

## Agentcentralen (/admin) och telegraf-tillsyn (/mod)

För den vuxna radioperatören: på `http://<värd>:8080/admin` skapas agenter,
byter namn, och deras slumpade lösenord byts mot sådana åttaåringar kommer
ihåg (t.ex. `dino123`). Dörren låses av miljövariabeln `HT_ADMIN_PASSWORD`
(minst **12 tecken**); är den tom – eller för kort – är hela `/admin`
avstängd. I Docker sätts variabeln i `.env` (kopiera `.env.example`).

**Barnskydd:** i centralen kan en agent göras till **moderator** och
**ordfiltret** redigeras (tillägg/ta bort; 12 startord ingår). Telegram
med ett filterord stoppas innan det sparas – barnet får en vänlig
uppmaning att skriva om, och försöket loggas. På `http://<värd>:8080/mod`
(**telegraf-tillsynen**, syns för admin och utsedda moderatorer, alla
andra får 404) granskas de senaste telegrammen med text och morse; elaka
telegram tas bort (mottagaren ser notisen
`[Meddelandet borttaget av radiooperatören]`) och elaka avsändare kan
tystas i 24 timmar. Databasen migreras automatiskt vid start
(`schema_migrations`, transaktion per steg) så uppdateringar av en
befintlig `telegrafen.db` är säkra och bevarar all data.

| Variabel            | Default               | Beskrivning |
|---------------------|-----------------------|-------------|
| `HT_ADDR`           | `:8080`               | Lyssningsadress |
| `HT_DB`             | `data/telegrafen.db`  | SQLite-fil |
| `HT_SECURE_COOKIES` | `0`                   | `1` bakom HTTPS-reverse-proxy |
| `HT_EXTRA_LETTERS`  | (tom)                 | T.ex. `ÅÄÖ` för svenska bokstäver |
| `HT_ADMIN_PASSWORD` | (tom)                 | Låser `/admin`; minst 12 tecken |

## Ordlistor

Träningens ord och meningar ligger i tabellen `wordlists` (`language`,
`level`, `text`, `kind`, `enabled`). Svenska (`sv`) läggs in av migrering 006 och 007.
Nya ord eller språk läggs till i en **ny** numrerad migrering i
`internal/db/migrations/`; `go test ./internal/db` kontrollerar att varje
svenskt ord bara använder nivåns bokstäver. Ett enskilt ord stängs av med
`UPDATE wordlists SET enabled = 0 WHERE text = '...'`. Språket är tills vidare
fast (`DefaultLanguage` i `internal/db/wordlists.go`).

## Arkitektur

```
cmd/server        HTTP-server (Go stdlib, html/template, embed)
cmd/agentctl      CLI för kontohantering
internal/morse    Gemensam sanningskälla: alfabet, binärträd, timing, nivåer
internal/db       SQLite (modernc.org/sqlite, ren Go) + migreringar
internal/auth     bcrypt, sessionstokens (SHA-256 i DB), CSRF
internal/web      Routes, middleware, hanterare, httptest-täckning
web/templates     Server-renderade sidor
web/static        Vanilla JS-moduler + genererad Tailwind-CSS
scripts/          Automatiserat webbläsar-röktest (playwright-core)
```

## Integritet & säkerhet (GDPR)

- Endast `username` + bcrypt-lösenordshash lagras. Ingen e-post, inga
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
