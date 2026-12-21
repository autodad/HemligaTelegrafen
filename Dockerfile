# syntax=docker/dockerfile:1
# Hemliga Telegrafen – statisk Go-bygge, ren Alpine-runtime.
#
# Bygg:  docker build -t hemligatelegrafen .
# Kör:   docker compose up -d        (se docker-compose.yml)
#
# Binären är CGO-fri (modernc.org/sqlite är ren Go) och inbäddar alla
# webbtillgångar (mallar, CSS, JS, bilder) – containern behöver bara
# en skrivbar katalog för SQLite-databasen.

# CSS-steg: Tailwind körs alltid här, så imagen innehåller stilar byggda
# från web/tailwind/input.css (i stället för att lita på den incheckade
# web/static/css/app.css).
FROM node:22-alpine AS css
WORKDIR /src
COPY web/tailwind/tailwind.config.js web/tailwind/input.css web/tailwind/
COPY web/templates web/templates
COPY web/static/js web/static/js
# Gadget-slottarnas Tailwind-klasser (left-[..]/w-[..]) står bokstavligt i
# denna Go-fil (se tailwind.config.js content-glob) – utan den purgas de.
COPY internal/web/gadgetboard.go internal/web/gadgetboard.go
RUN --mount=type=cache,target=/root/.npm \
    npx -y tailwindcss@3.4.17 -c web/tailwind/tailwind.config.js -i web/tailwind/input.css -o /out/app.css --minify

FROM golang:1.26.12-alpine3.25 AS build
WORKDIR /src
# Ren Go-bygge, ingen verktygshämtning mitt i bygget.
ENV CGO_ENABLED=0 GOTOOLCHAIN=local

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .
# Färsk CSS från css-steget inbäddas i binären.
COPY --from=css /out/app.css web/static/css/app.css
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -o /out/telegrafen ./cmd/server \
 && go build -trimpath -ldflags="-s -w" -o /out/agentctl ./cmd/agentctl

FROM alpine:3.25
# wget (busybox) används av healthchecken.
RUN addgroup -S ht && adduser -S -G ht -h /data -s /sbin/nologin ht \
 && mkdir -p /data && chown ht:ht /data

COPY --from=build /out/telegrafen /usr/local/bin/telegrafen
COPY --from=build /out/agentctl /usr/local/bin/agentctl

USER ht
ENV HT_DB=/data/telegrafen.db HT_ADDR=:8080
VOLUME /data
EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/telegrafen"]

# /login svarar utan inloggning och fungerar alltså som hälsokoll.
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -q -O /dev/null "http://127.0.0.1:8080/login" || exit 1
