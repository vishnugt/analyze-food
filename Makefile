.PHONY: help install run build test clean docker-build docker-up docker-down docker-logs dev fmt lint stop restart

# Variables
BINARY_NAME=nutritheous-core
BACKEND_DIR=backend
DOCKER_COMPOSE=docker-compose

# Default target
help: ## Show this help message
	@echo "Nutritheous - Food Nutrition Analyzer"
	@echo ""
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

install: ## Install Go dependencies
	@echo "📦 Installing dependencies..."
	cd $(BACKEND_DIR) && go mod download
	@echo "✅ Dependencies installed"

run: ## Run the application locally
	@echo "🚀 Starting server..."
	cd $(BACKEND_DIR) && go run .

dev: ## Run in development mode (same as run)
	@echo "🔧 Starting development server..."
	cd $(BACKEND_DIR) && go run .

stop: ## Stop the running application
	@echo "🛑 Stopping server..."
	@pkill -f "go run" || true
	@lsof -ti:8080 | xargs kill -9 2>/dev/null || true
	@echo "✅ Server stopped"

restart: stop run ## Stop and restart the application

build: ## Build the binary
	@echo "🔨 Building binary..."
	cd $(BACKEND_DIR) && go build -o ../$(BINARY_NAME) .
	@echo "✅ Build complete: ./$(BINARY_NAME)"

test: ## Run tests
	@echo "🧪 Running tests..."
	cd $(BACKEND_DIR) && go test -v ./...

fmt: ## Format Go code
	@echo "🎨 Formatting code..."
	cd $(BACKEND_DIR) && go fmt ./...
	@echo "✅ Code formatted"

lint: ## Lint Go code (requires golangci-lint)
	@echo "🔍 Linting code..."
	cd $(BACKEND_DIR) && golangci-lint run || echo "⚠️  golangci-lint not installed. Install with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"

clean: ## Clean build artifacts
	@echo "🧹 Cleaning..."
	rm -f $(BINARY_NAME)
	cd $(BACKEND_DIR) && go clean
	@echo "✅ Cleaned"

docker-build: ## Build Docker image
	@echo "🐳 Building Docker image..."
	$(DOCKER_COMPOSE) build
	@echo "✅ Docker image built"

docker-up: ## Start Docker containers
	@echo "🐳 Starting Docker containers..."
	$(DOCKER_COMPOSE) up -d
	@echo "✅ Containers started"
	@echo "📍 App running at http://localhost:8080"

docker-down: ## Stop Docker containers
	@echo "🐳 Stopping Docker containers..."
	$(DOCKER_COMPOSE) down
	@echo "✅ Containers stopped"

docker-logs: ## View Docker logs
	@echo "📋 Showing Docker logs (Ctrl+C to exit)..."
	$(DOCKER_COMPOSE) logs -f

docker-restart: docker-down docker-up ## Restart Docker containers

check-env: ## Check if .env file exists
	@if [ ! -f .env ]; then \
		echo "⚠️  .env file not found!"; \
		echo "📝 Creating from .env.example..."; \
		cp .env.example .env; \
		echo "✅ Created .env - Please add your OPENAI_API_KEY"; \
		exit 1; \
	else \
		echo "✅ .env file exists"; \
	fi

setup: check-env install ## Initial setup (check env + install dependencies)
	@echo ""
	@echo "✅ Setup complete!"
	@echo "Next steps:"
	@echo "  1. Add your OPENAI_API_KEY to .env"
	@echo "  2. Run 'make run' to start the server"
	@echo "  3. Open http://localhost:8080 in your browser"

status: ## Check if server is running
	@echo "🔍 Checking server status..."
	@curl -s http://localhost:8080/ping && echo "\n✅ Server is running" || echo "❌ Server is not running"
