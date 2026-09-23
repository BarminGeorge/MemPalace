.PHONY: build vet test test-unit test-integration run up down

build:
	cd backend && go build ./...

vet:
	cd backend && go vet ./...

test: test-unit test-integration

test-unit:
	cd backend && go test ./tests/unit/...

test-integration:
	cd backend && go test ./tests/integration/...

run:
	cd backend && go run ./cmd/server

up:
	docker compose -f deploy/docker-compose.yml up --build

down:
	docker compose -f deploy/docker-compose.yml down
