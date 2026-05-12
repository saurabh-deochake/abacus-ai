.PHONY: build test test-go test-python test-frontend up down migrate lint clean compose-up compose-down

# Build
build:
	cd go && go build -o bin/server ./cmd/server/

# Test
test: test-go test-python test-frontend

test-go:
	cd go && go test ./... -v

test-python:
	cd python && pytest tests/ -v

test-frontend:
	cd frontend && npm test -- --watchAll=false

# Docker Compose
up:
	docker-compose up -d

down:
	docker-compose down

compose-up:
	docker-compose up -d --build

compose-down:
	docker-compose down -v

# Migration
migrate:
	./scripts/migrate.sh

# Lint
lint:
	golangci-lint run ./go/...
	cd python && ruff check .
	cd frontend && npm run lint

# Clean
clean:
	rm -rf go/bin
	cd frontend && rm -rf node_modules build
