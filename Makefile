CSS := web/static/css/app.css
TW := npx -y tailwindcss@3.4.17

.PHONY: css build run seed test vet check clean gast sprak

css:
	$(TW) -c web/tailwind/tailwind.config.js -i web/tailwind/input.css -o $(CSS) --minify

build: css
	go build -o bin/telegrafen ./cmd/server
	go build -o bin/agentctl ./cmd/agentctl

run: css
	go run ./cmd/server

seed: build
	./bin/agentctl seed-demo

test:
	go test ./...

vet:
	go vet ./...

check: vet test

# Hur långt översättningarna har kommit (se CONTRIBUTING.md).
sprak:
	go run ./cmd/sprak

# Gästläget som fristående webbsida i dist/gast (se scripts/publicera-gast.sh).
# Till exempel: make gast BASE=/spel SPRAK=en TEMA=marin
gast: css
	rm -rf dist/gast
	go run ./cmd/gast -base "$(BASE)" -out dist/gast -lang "$(or $(SPRAK),sv)" -theme "$(TEMA)"

clean:
	rm -rf bin dist
