REPO = github.com/miqdadyyy

http:
	GOPRIVATE=${REPO} go run ./cmd/http/

worker:
	GOPRIVATE=${REPO} go run ./cmd/worker/

cli:
	GOPRIVATE=${REPO} go run ./cmd/cli/

cron:
	GOPRIVATE=${REPO} go run ./cmd/cron/

grpc:
	GOPRIVATE=${REPO} go run ./cmd/grpc/

build-http:
	GOPRIVATE=${REPO} go build -o ./bin/http ./cmd/http/

build-nsq:
	GOPRIVATE=${REPO} go build -o ./bin/nsq ./cmd/nsq/

build-cli:
	GOPRIVATE=${REPO} go build -o ./bin/cli ./cmd/cli/

build-cron:
	GOPRIVATE=${REPO} go build -o ./bin/cron ./cmd/cron/

wire:
	wire gen ./...

proto-gen:
	protoc --proto_path=api/grpc --go_out=api/grpc --go_opt=paths=source_relative --go-grpc_out=api/grpc --go-grpc_opt=paths=source_relative ./api/grpc/*.proto

lint:
	golangci-lint run ./...

coverage-clear:
	rm -rf coverage.out coverage.log

coverage-total:
	go tool cover -func coverage.out | grep total | awk '{print "\nTotal coverage: ", $$3}'

coverage-test:
	go test -race `go list ./... | grep -v "cmd/" | grep -v "pkg/" | grep -v "tools/" | grep -v "internal/constant" | grep -v "internal/entity"` -coverprofile=coverage.out

cover: coverage-clear coverage-test coverage-total

mod:
	go mod download

GOOSE_DRIVER ?= postgres
GOOSE_DBSTRING ?= "host=127.0.0.1 user=miqdad password=anone dbname=database_project port=5432 sslmode=disable"
GOOSE_MIGRATION_DIR ?= tools/migrations

migrate-up:
	goose -dir $(GOOSE_MIGRATION_DIR) $(GOOSE_DRIVER) $(GOOSE_DBSTRING) up

migrate-down:
	goose -dir $(GOOSE_MIGRATION_DIR) $(GOOSE_DRIVER) $(GOOSE_DBSTRING) down

migrate-status:
	goose -dir $(GOOSE_MIGRATION_DIR) $(GOOSE_DRIVER) $(GOOSE_DBSTRING) status

migrate-reset:
	goose -dir $(GOOSE_MIGRATION_DIR) $(GOOSE_DRIVER) $(GOOSE_DBSTRING) reset

swag:
	swag init -g cmd/http/main.go -o docs/http --parseDependency