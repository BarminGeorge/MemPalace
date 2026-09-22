.PHONY: build vet test test-unit test-integration run up down

build:
	go build ./...

vet:
	go vet ./...

test: test-unit test-integration

test-unit:
	go test ./tests/unit/...

test-integration:
	go test ./tests/integration/...

run:
	go run ./cmd/server

up:
	docker compose up --build

down:
	docker compose down
