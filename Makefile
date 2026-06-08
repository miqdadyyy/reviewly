REPO = github.com/miqdadyyy

.PHONY: run cli build build-cli build-web wire lint coverage-clear coverage-total coverage-test cover mod migrate-up migrate-down migrate-status migrate-reset swag

# Run all services concurrently (HTTP + worker + cron)
run:
	GOPRIVATE=${REPO} go run ./cmd/cli/ start

cli:
	GOPRIVATE=${REPO} go run ./cmd/cli/

build: build-web build-cli

build-cli:
	GOPRIVATE=${REPO} go build -o ./bin/cli ./cmd/cli/

build-web:
	cd web && bun install && bun run build

wire:
	wire gen ./...

lint:
	golangci-lint run ./...

coverage-clear:
	rm -rf coverage.out coverage.log

coverage-total:
	go tool cover -func coverage.out | grep total | awk '{print "\nTotal coverage: ", $$3}'

coverage-test:
	go test -race `go list ./... | grep -v "cmd/" | grep -v "internal/usecase/example" | grep -v "pkg/" | grep -v "tools/" | grep -v "internal/constant" | grep -v "internal/entity" | grep -v "/mocks$$" | grep -v "/models$$"` -coverprofile=coverage.out

cover: coverage-clear coverage-test coverage-total

mod:
	go mod download

mock:
	mockery
