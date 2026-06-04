.PHONY: build test test-go test-python test-frontend up down migrate migrate-up migrate-down migrate-status migrate-reset test-integration lint clean compose-up compose-down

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
		docker exec -i $${DB_HOST:-postgres} psql -U abacus -d abacus < $$f || true; \
	done

migrate-down:
	@for f in $$(ls migrations/*.down.sql | sort -r); do \
		echo "Rolling back $$f..."; \
		docker exec -i $${DB_HOST:-postgres} psql -U abacus -d abacus < $$f || true; \
	done

migrate-status:
	@echo "Migration files:"; \
	echo "  Up migrations:"; \
	ls -1 migrations/*.up.sql 2>/dev/null | sed 's|.*/||' || echo "    (none)"; \
	echo "  Down migrations:"; \
	ls -1 migrations/*.down.sql 2>/dev/null | sed 's|.*/||' || echo "    (none)"

migrate-reset: migrate-down migrate-up

test-integration:
	cd go && go test ./integration/... -v

# Lint
lint:
	golangci-lint run ./go/...
	cd python && ruff check .
	cd frontend && npm run lint

# Clean
clean:
	rm -rf go/bin
	cd frontend && rm -rf node_modules build
