.PHONY: help build run test lint docker-build docker-up docker-down clean

help: ## Display this help message
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-15s %s\n", $$1, $$2}'

build: ## Build the application
	go build -o ml-prediction-api ./cmd/main.go

run: ## Run the application locally
	go run ./cmd/main.go

test: ## Run tests with coverage
	go test -v -race -coverprofile=coverage.txt -covermode=atomic ./...
	go tool cover -html=coverage.txt -o coverage.html

lint: ## Run linter
	golangci-lint run

fmt: ## Format code
	go fmt ./...
	goimports -w .

tidy: ## Tidy go modules
	go mod tidy

docker-build: ## Build Docker image
	docker build -t ml-prediction-api:latest .

docker-up: ## Start all services with Docker Compose
	docker-compose up -d

docker-down: ## Stop all services
	docker-compose down

docker-logs: ## View logs from all services
	docker-compose logs -f

clean: ## Clean build artifacts
	rm -f ml-prediction-api
	rm -f coverage.txt coverage.html
	go clean

benchmark: ## Run benchmarks
	go test -bench=. -benchmem ./...

all: fmt lint test build ## Run all checks and build

