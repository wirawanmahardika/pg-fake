.PHONY: css templ build test vet run clean

css:
	npx @tailwindcss/cli -i ./assets/css/input.css -o ./assets/css/app.css --minify

templ:
	$(shell go env GOPATH)/bin/templ generate

build: css templ
	CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/pg-fake ./cmd/server

vet:
	go vet ./...

test: templ
	go test -v ./...

run: css templ
	go run ./cmd/server

seed:
	go run ./cmd/server --seed

clean:
	rm -rf bin/ assets/css/app.css
