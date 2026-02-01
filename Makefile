.PHONY: build run test lint sqlc swagger clean db-up db-down

# Build the application
build:
	go build -o bin/server ./cmd/server

# Run the application
run:
	go run ./cmd/server

# Run tests
test:
	go test -v ./...

# Run linter
lint:
	golangci-lint run ./...

# Generate SQLC code
sqlc:
	sqlc generate -f db/sqlc.yaml

# Generate Swagger docs
swagger:
	swag init -g cmd/server/main.go -o docs

# Clean build artifacts
clean:
	rm -rf bin/

# Start database
db-up:
	docker compose up -d

# Stop database
db-down:
	docker compose down

# Seed database
db-seed:
	docker compose exec -T db psql -U postgres -d postgres < seed_database.sql

# Download dependencies
deps:
	go mod download
	go mod tidy

# Install development tools
tools:
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
	go install github.com/swaggo/swag/cmd/swag@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# All-in-one setup
setup: tools deps sqlc swagger build
