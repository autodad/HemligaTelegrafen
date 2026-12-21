CSS := web/static/css/app.css
TW := npx -y tailwindcss@3.4.17

.PHONY: css build run seed test vet check clean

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

clean:
	rm -rf bin
