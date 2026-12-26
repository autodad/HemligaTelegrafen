#!/bin/sh
# Lägger ut gästläget på GitHub Pages: skriver ut den fristående sidan och
# pushar den till grenen gh-pages. Koden på den nuvarande grenen rörs inte.
#
#   sh scripts/publicera-gast.sh
#   SPRAK="sv en" sh scripts/publicera-gast.sh    svenska, och engelska på /en/
#   TEMA=marin sh scripts/publicera-gast.sh       med ett tema
#
# Första gången: slå på sidan på GitHub under Settings > Pages, med
# "Deploy from a branch", grenen gh-pages och mappen / (root).
set -eu
cd "$(dirname "$0")/.."

BASE=${BASE:-/HemligaTelegrafen}   # sidans adress = namnet på projektet på GitHub
REMOTE=${REMOTE:-origin}
OUT=dist/gast
SPRAK=${SPRAK:-sv}                 # det första hamnar på BASE, resten på BASE/<kod>
TEMA=${TEMA:-}

rm -rf "$OUT"
FIRST=1
for KOD in $SPRAK; do
  if [ "$FIRST" ]; then SUB=; FIRST=; else SUB=/$KOD; fi
  go run ./cmd/gast -base "$BASE$SUB" -out "$OUT$SUB" -lang "$KOD" -theme "$TEMA"
done

# En commit byggs direkt av mappen, utan att byta gren.
GIT_INDEX_FILE=$(mktemp -u)
export GIT_INDEX_FILE
trap 'rm -f "$GIT_INDEX_FILE"' EXIT
git --work-tree="$OUT" add -A -f .
TREE=$(git write-tree)

PARENT=
if git fetch -q "$REMOTE" gh-pages 2>/dev/null; then
  PARENT=$(git rev-parse FETCH_HEAD)
  if [ "$(git rev-parse "$PARENT^{tree}")" = "$TREE" ]; then
    echo "Inget nytt att lägga ut."
    exit 0
  fi
fi
COMMIT=$(git commit-tree "$TREE" ${PARENT:+-p "$PARENT"} -m "Gästläget från $(git rev-parse --short HEAD)")
git push "$REMOTE" "$COMMIT:refs/heads/gh-pages"
