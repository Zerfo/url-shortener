.PHONY: run deps build test vet fmt tidy check

run:
	go run ./cmd/app

deps:
	go mod download

build:
	go build -o bin/ ./cmd/app

test:
	go test ./...

vet:
	go vet ./...

fmt:
	go fmt ./...

tidy:
	go mod tidy

check: vet test
