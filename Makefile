.PHONY: build test test-go test-python test-frontend up down migrate migrate-up migrate-down lint clean compose-up compose-down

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

migrate-up:
	@for f in $$(ls migrations/*.up.sql | sort); do \
		echo "Running $$f..."; \
		docker exec -i abacus-ai-postgres-1 psql -U abacus -d abacus < $$f || true; \
	done

migrate-down:
	@for f in $$(ls migrations/*.down.sql | sort -r); do \
		echo "Rolling back $$f..."; \
		docker exec -i abacus-ai-postgres-1 psql -U abacus -d abacus < $$f || true; \
	done

# Lint
lint:
	golangci-lint run ./go/...
	cd python && ruff check .
	cd frontend && npm run lint

# Clean
clean:
	rm -rf go/bin
	cd frontend && rm -rf node_modules build
