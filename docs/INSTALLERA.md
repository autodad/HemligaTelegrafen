# Starta en egen telegraf – guide för föräldrar

Du behöver en dator som är på när barnen spelar: en gammal laptop, en
Raspberry Pi (64-bitars system) eller en hemmaserver. Du behöver inte kunna
programmera, men du klistrar in några rader i en terminal.

Spelet är gjort för familj och vänner. Du skapar alla konton själv.

## 1. Installera Docker och Git

**Linux och Raspberry Pi:** följ Dockers guide för ditt system på
<https://docs.docker.com/engine/install/>. Compose-tillägget ska vara med.
Installera även `git`. Låt sedan din användare köra Docker utan `sudo`:

```sh
sudo usermod -aG docker "$USER"
```

Logga ut och in igen. (Den som är med i gruppen `docker` har i praktiken
administratörsrätt på datorn, så lägg bara till dig själv.)

**Mac:** installera [Docker Desktop](https://docs.docker.com/desktop/) och starta det.

**Windows:** installera Docker Desktop med WSL 2 och Ubuntu, och slå på Ubuntu
under *Settings → Resources → WSL integration*. Kör sedan **alla** kommandon i
Ubuntu-fönstret och ha spelet i Ubuntus hemmapp (`~`), inte under `/mnt/c`.
Där fungerar inte filrättigheterna som de ska.

Kontrollera att båda svarar med ett versionsnummer:

```sh
docker compose version
git --version
```

## 2. Hämta och starta spelet

Kör som din vanliga användare, **utan `sudo`**:

```sh
cd ~
git clone https://github.com/autodad/HemligaTelegrafen.git
cd HemligaTelegrafen
sh installera.sh
```

Första gången tar det några minuter. Skriptet

- skapar mappen `data` med dig som ägare, så att spelet får spara i den
- skapar filen `.env` med ett slumpat adminlösenord
- bygger och startar spelet, och väntar tills det svarar.

Till sist visas adresserna och adminlösenordet. Du kan köra skriptet igen när
som helst. Det skriver aldrig över lösenordet eller barnens data.

## 3. Skapa barnens agenter

1. Öppna <http://localhost:8080/admin> och logga in med adminlösenordet.
2. Skapa en agent per barn. Välj ett påhittat namn, inte barnets fullständiga namn.
3. Prova att logga in på <http://localhost:8080>.

För att sända telegram behövs minst två agenter.

## 4. Spela från telefon och surfplatta

Ta reda på datorns adress i hemmanätet:

| System | Så här |
|---|---|
| Linux | `hostname -I` (den första adressen) |
| Mac | `ipconfig getifaddr en0` |
| Windows | `ipconfig` i PowerShell, raden *IPv4* för wifi eller nätverk |

Öppna `http://ADRESSEN:8080` i telefonen, till exempel
`http://192.168.1.20:8080`. Telefonen måste vara på samma wifi. Ge gärna datorn
en fast adress i routern, så slipper du leta upp den igen.

### Kompisar utanför hemmet

Öppna **inte** port 8080 i routern. Då går lösenorden okrypterade över internet.
Välj i stället något av detta:

- **Tailscale (enklast):** ett privat nät mellan utvalda enheter. Installera det
  på datorn och på kompisarnas enheter. Se <https://tailscale.com/kb>.
- **Egen domän med https:** för dig som redan har en proxy, till exempel Caddy.
  Sätt de här raderna i `.env` och kör `sh installera.sh` igen:

  ```sh
  HT_PORT=127.0.0.1:8080
  HT_SECURE_COOKIES=1
  ```

  Proxyn ska skicka trafiken till `127.0.0.1:8080`. Därefter går det bara att
  logga in via https-adressen. Adminsidan nås också via den, så behåll ett långt
  lösenord.

Offline-läget i telefonen kräver https. Allt annat fungerar över vanlig http hemma.

## 5. Säkerhetskopiera

Allt barnen har gjort ligger i mappen `data`. Stoppa spelet först, så att
kopian blir hel:

```sh
cd ~/HemligaTelegrafen
docker compose stop
cp -a data "data-backup-$(date +%F-%H%M)"
docker compose start
```

Spara gärna en kopia på en annan disk. Den innehåller barnens telegram, så dela
den inte. `.env` innehåller adminlösenordet och ska inte heller delas.

**Återställa en kopia** (byt till namnet på din kopia):

```sh
docker compose down
mv data data-gammal
cp -a data-backup-2026-01-31-1800 data
sh installera.sh
```

**Byta dator:** gör steg 1 och `git clone` på den nya datorn, kopiera dit `data`
och `.env`, ta bort raderna `HT_UID` och `HT_GID` ur `.env` och kör
`sh installera.sh`.

## 6. Uppdatera

```sh
cd ~/HemligaTelegrafen
docker compose stop
cp -a data "data-backup-$(date +%F-%H%M)"
git pull
sh installera.sh
```

Databasen uppdateras av sig själv. Ändra inställningar i `.env` och inte i
`docker-compose.yml`, annars kan `git pull` säga stopp.

## Felsökning

Börja alltid med att läsa loggen:

```sh
docker compose logs --tail 30 telegrafen
```

### "kan inte skriva i datamappen", "permission denied" eller "out of memory (14)"

Mappen `data` ägs av fel användare. Det händer om Docker startades innan mappen
fanns, eller om något kördes med `sudo`. Datan är kvar. Rätta ägaren:

```sh
cd ~/HemligaTelegrafen
docker compose down
sudo chown -R "$(id -u):$(id -g)" data
sudo chmod -R u+rwX data
sh installera.sh
```

Klagar skriptet fortfarande? Jämför `HT_UID` och `HT_GID` i `.env` med svaren på
`id -u` och `id -g`. De ska vara lika.

Använd inte `chmod 777`. Då kan alla på datorn läsa barnens telegram.

### "permission denied" om docker.sock

Din användare får inte köra Docker än. Gör `usermod`-raden i steg 1 och logga ut
och in. Kör inte spelet med `sudo` i stället.

### Permission denied på .env eller i git pull

Projektet hämtades eller ändrades med `sudo`. Ta tillbaka mappen:

```sh
sudo chown -R "$(id -u):$(id -g)" ~/HemligaTelegrafen
```

### "port is already allocated"

Något annat använder port 8080. Lägg till `HT_PORT=8090` i `.env`, kör
`sh installera.sh` och surfa till port 8090.

### Telefonen når inte spelet

Kontrollera att telefonen är på samma wifi, inte på gästnätet, och att adressen
börjar med `http://`. Prova sedan datorns brandvägg.

### Inloggningen hoppar tillbaka

`HT_SECURE_COOKIES=1` är satt men du surfar med http. Använd https eller ta bort
raden, och kör `sh installera.sh`.

### Glömt lösenord

- **Ett barns:** byt det i `/admin`.
- **Adminlösenordet:** det står i `.env`. Byter du det där, kör `sh installera.sh`.
  Minst 12 tecken, och undvik `$`.

### Stänga av eller ta bort

`docker compose down` stänger av spelet men behåller all data. Datan försvinner
först om du själv raderar mappen `data`.
