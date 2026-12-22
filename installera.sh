#!/bin/sh
# Installerar Hemliga Telegrafen med Docker. Kör i projektmappen:
#   sh installera.sh
# Går bra att köra flera gånger: .env och speldata skrivs aldrig över.
set -eu
cd "$(dirname "$0")"

fel() { printf '\nSTOPP: %s\n' "$1" >&2; exit 1; }
las() { sed -n "s/^$1=//p" .env | tail -n 1 | tr -d "\"'\r"; }

# 1. Docker
command -v docker >/dev/null 2>&1 || fel "Docker saknas. Se docs/INSTALLERA.md, steg 1."
docker compose version >/dev/null 2>&1 || fel "Docker Compose saknas. Se docs/INSTALLERA.md, steg 1."
if ! info=$(docker info --format '{{.SecurityOptions}}' 2>&1); then
  printf '%s\n' "$info" >&2
  fel "Kommer inte åt Docker. Är Docker igång? Står det 'permission denied', se docs/INSTALLERA.md under Felsökning."
fi

# 2. Vem ska äga speldatan? Den som kör skriptet, även via sudo.
uid=${SUDO_UID:-$(id -u)}
gid=${SUDO_GID:-$(id -g)}
case "$info" in
  *rootless*) uid=0; gid=0 ;; # i rootless Docker motsvarar 0 din egen användare
  *) if [ "$uid" = 0 ]; then uid=1000; gid=1000; fi ;; # kör aldrig spelet som root
esac

# 3. Inställningar i .env (läsbar bara för dig)
umask 077
[ -f .env ] || printf '# Inställningar för Hemliga Telegrafen, se .env.example\n' > .env
[ -z "$(tail -c 1 .env)" ] || echo >> .env
[ -n "$(las HT_UID)" ] || printf 'HT_UID=%s\n' "$uid" >> .env
[ -n "$(las HT_GID)" ] || printf 'HT_GID=%s\n' "$gid" >> .env
if [ -z "$(las HT_ADMIN_PASSWORD)" ]; then
  printf 'HT_ADMIN_PASSWORD=%s\n' "$(LC_ALL=C tr -dc 'a-hj-km-np-z2-9' < /dev/urandom | head -c 20)" >> .env
fi
[ "$(las HT_ADMIN_PASSWORD | wc -m)" -gt 12 ] || fel "HT_ADMIN_PASSWORD i .env måste vara minst 12 tecken."
uid=$(las HT_UID)
gid=$(las HT_GID)
if [ "$(id -u)" = 0 ] && [ -n "${SUDO_UID:-}" ]; then chown "$SUDO_UID:${SUDO_GID:-$SUDO_UID}" .env; fi

# 4. Datamappen måste finnas FÖRE Docker, annars skapar Docker den som root.
mkdir -p data
agare=$uid
case "$info" in *rootless*) [ "$uid" != 0 ] || agare=$(id -u) ;; esac
if [ -n "$(find data ! -user "$agare" 2>/dev/null | head -n 1)" ] || { [ "$(id -u)" = "$agare" ] && [ ! -w data ]; }; then
  if [ "$(id -u)" = 0 ]; then
    chown -R "$agare:$gid" data
  else
    fel "Mappen data ägs av fel användare. Kör det här och sedan skriptet igen:
  sudo chown -R $agare:$gid \"$(pwd)/data\"
  sudo chmod -R u+rwX \"$(pwd)/data\""
  fi
fi

# 5. Bygg och starta
echo "Bygger och startar. Första gången kan det ta flera minuter."
if ! docker compose up -d --build --wait; then
  docker compose logs --tail 20 telegrafen || true
  fel "Spelet startade inte. Läs raderna ovanför och docs/INSTALLERA.md under Felsökning."
fi

port=$(las HT_PORT); port=${port:-8080}; port=${port##*:}
cat <<SLUT

Klart! Hemliga Telegrafen är igång.
  Spelet:         http://localhost:$port
  Vuxen-ingången: http://localhost:$port/admin
  Adminlösenord:  $(las HT_ADMIN_PASSWORD)   (står i filen .env)

Skapa barnens agenter i vuxen-ingången. Från en telefon på samma wifi
byter du localhost mot datorns adress, till exempel 192.168.1.20.
SLUT
