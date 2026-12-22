.PHONY: run deps build test test-cover vet fmt tidy check generate migrate-status migrate-up migrate-down migrate-validate migrate-create

MIGRATE_ENV := -env .env.migrations

run:
	go run ./cmd/app

deps:
	go mod download

build:
	go build -o bin/ ./cmd/app

test:
	go test -count=1 ./...

test-cover:
	go test -count=1 -cover ./...

vet:
	go vet ./...

fmt:
	go fmt ./...

tidy:
	go mod tidy

check: vet test

generate:
	protoc -I api \
		--go_out=. \
		--go_opt=module=url-shortener \
		--go-grpc_out=. \
		--go-grpc_opt=module=url-shortener \
		api/url_shortener.proto

migrate-status:
	goose $(MIGRATE_ENV) status

migrate-up:
	goose $(MIGRATE_ENV) up

migrate-down:
	goose $(MIGRATE_ENV) down

migrate-validate:
	goose $(MIGRATE_ENV) validate

migrate-create:
	@$(if $(strip $(name)),,$(error "name is required: make migrate-create name=<migration_name>"))
	goose $(MIGRATE_ENV) -s create $(name) sql