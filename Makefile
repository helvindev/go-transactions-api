.PHONY: help build run test clean deps

help: ## Display this help screen
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

build: ## Build the project
	go build -o bin/go-transactions-api main.go

run: ## Run the project
	go run main.go

test: ## Run all tests
	go test -v ./...

test-unit: ## Run unit tests only
	go test -v ./tests/handlers_test.go ./tests/services_test.go ./tests/repositories_test.go ./tests/utils_test.go ./tests/middleware_test.go

test-integration: ## Run integration tests only
	go test -v ./tests/integration_test.go

test-coverage: ## Run tests with coverage
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

test-race: ## Run tests with race detection
	go test -v -race ./...

test-bench: ## Run benchmarks
	go test -bench=. -benchmem ./...

test-verbose: ## Run tests with verbose output
	go test -v -race -cover ./...

clean: ## Clean build artifacts
	rm -rf bin/
	rm -rf tmp/
	go clean

deps: ## Download dependencies
	go mod download
	go mod tidy

fmt: ## Format code
	go fmt ./...

vet: ## Run go vet
	go vet ./...

lint: fmt vet ## Run all linters

dev: ## Run with hot reload (requires air)
	air

migrate: ## Run database migrations
	go run main.go

docker-build: ## Build Docker image
	docker build -t go-transactions-api:latest .

docker-run: ## Run Docker container
	docker run -p 8080:8080 --env-file .env go-transactions-api:latest
