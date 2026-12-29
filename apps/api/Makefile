.PHONY: dev build run lint migrate migrate-down migrate-status clean tools openapi generate

# Development with hot reload (requires air: go install github.com/air-verse/air@latest)
dev:
	air

# Build production binary
build:
	go build -o build/server ./cmd/server

# Run production binary
run: build
	./build/server

# Same gate CI runs: vet plus errcheck (a discarded gorm error is a silent
# no-op write, which vet does not see). Exclusions live in .errcheck-exclude.
lint:
	go vet ./...
	go run github.com/kisielk/errcheck@v1.9.0 -exclude .errcheck-exclude ./...

openapi:
	go run ./cmd/openapi

# Regenerate the sqlc packages after changing a query or a migration, and the
# OpenAPI document after changing an operation
generate:
	go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.32.0 generate
	go run ./cmd/openapi

# Run all pending up migrations
migrate:
	go run ./cmd/migrate up

# Roll back one migration
migrate-down:
	go run ./cmd/migrate down

# List the migrations and when each was applied
migrate-status:
	go run ./cmd/migrate status

# Clean build artifacts
clean:
	rm -rf build/ tmp/

# Install development tools
tools:
	go install github.com/air-verse/air@latest
