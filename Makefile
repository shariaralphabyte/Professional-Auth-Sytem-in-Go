.PHONY: help build run test clean migrate-up migrate-down docker-up docker-down keys

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the application
	@echo "Building application..."
	@go build -o bin/server cmd/server/main.go

run: ## Run the application
	@echo "Running application..."
	@go run cmd/server/main.go

test: ## Run tests
	@echo "Running tests..."
	@go test -v -race -coverprofile=coverage.txt -covermode=atomic ./...

test-coverage: test ## Run tests with coverage report
	@go tool cover -html=coverage.txt -o coverage.html
	@echo "Coverage report generated: coverage.html"

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -f coverage.txt coverage.html

migrate-up: ## Run database migrations up
	@echo "Running migrations..."
	@psql $(DATABASE_URL) -f migrations/001_initial_schema.up.sql

migrate-down: ## Run database migrations down
	@echo "Rolling back migrations..."
	@psql $(DATABASE_URL) -f migrations/001_initial_schema.down.sql

docker-up: ## Start Docker containers
	@echo "Starting Docker containers..."
	@docker-compose up -d

docker-down: ## Stop Docker containers
	@echo "Stopping Docker containers..."
	@docker-compose down

docker-logs: ## View Docker logs
	@docker-compose logs -f

keys: ## Generate RSA key pair for JWT
	@echo "Generating RSA key pair..."
	@mkdir -p keys
	@openssl genrsa -out keys/private.pem 4096
	@openssl rsa -in keys/private.pem -pubout -out keys/public.pem
	@echo "Keys generated in keys/ directory"

lint: ## Run linters
	@echo "Running linters..."
	@golangci-lint run

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy

dev: docker-up keys ## Setup development environment
	@echo "Development environment ready!"
	@echo "Run 'make run' to start the server"
