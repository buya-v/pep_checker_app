.PHONY: help setup build up down logs clean migrate

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

setup: ## Initial setup - create .env file
	@if [ ! -f backend/.env ]; then \
		cp backend/.env.example backend/.env; \
		echo "Created backend/.env file. Please edit it with your configuration."; \
	fi

build: ## Build Docker images
	docker-compose -f docker/docker-compose.yml build

up: ## Start all services
	docker-compose -f docker/docker-compose.yml up -d
	@echo "Services started. Frontend: http://localhost:3000, Backend: http://localhost:8080"

down: ## Stop all services
	docker-compose -f docker/docker-compose.yml down

logs: ## View logs from all services
	docker-compose -f docker/docker-compose.yml logs -f

clean: ## Remove containers and volumes
	docker-compose -f docker/docker-compose.yml down -v

migrate: ## Run database migrations
	@echo "Running migrations..."
	@docker-compose -f docker/docker-compose.yml exec backend migrate -path /app/migrations -database "postgres://postgres:postgres@postgres:5432/pep_checker?sslmode=disable" up

migrate-down: ## Rollback last migration
	@docker-compose -f docker/docker-compose.yml exec backend migrate -path /app/migrations -database "postgres://postgres:postgres@postgres:5432/pep_checker?sslmode=disable" down 1

backend-dev: ## Run backend in development mode (without Docker)
	cd backend && go run cmd/server/main.go

frontend-dev: ## Run frontend in development mode (without Docker)
	cd frontend && npm run dev

test-backend: ## Run backend tests
	cd backend && go test ./...

install-deps: ## Install all dependencies
	cd backend && go mod download
	cd frontend && npm install


