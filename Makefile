# Agrowater Makefile
# Usage: make <target>

.PHONY: help
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# === Docker ===
up: ## Start all services (docker compose up -d)
	docker compose -f docker/docker-compose.yml up -d

down: ## Stop all services
	docker compose -f docker/docker-compose.yml down

restart: down up ## Restart all services

logs: ## Tail API logs
	docker compose -f docker/docker-compose.yml logs -f api

logs-backend: ## Tail backend logs (local, not container)
	cd backend && go run cmd/server/main.go

# === Development ===
dev-backend: ## Run backend locally (requires postgres + redis via docker)
	cd backend && go mod download && go run cmd/server/main.go

dev-frontend: ## Run frontend dev server
	cd frontend && npm run dev

# === Testing ===
test: ## Run all tests
	cd backend && go test ./...
	cd frontend && npm run test:run

test-backend: ## Run backend tests
	cd backend && go test ./...

test-frontend: ## Run frontend tests
	cd frontend && npm run test:run

# === Build ===
build: ## Build all Docker images
	docker compose -f docker/docker-compose.yml build

build-backend: ## Build backend Docker image
	docker compose -f docker/docker-compose.yml build api

build-frontend: ## Build frontend Docker image
	docker compose -f docker/docker-compose.yml build frontend

# === Database ===
migrate: ## Run database migrations
	docker compose -f docker/docker-compose.yml exec api /bin/sh -c "cd /app && ./agrowater migrate"

seed: ## Re-seed database (forces re-insert)
	docker compose -f docker/docker-compose.yml exec api /bin/sh -c "cd /app && ./agrowater seed"

backup: ## Run database backup
	./scripts/backup.sh

restore: ## Restore database from backup (prompts for file)
	./scripts/restore.sh

# === Code Quality ===
lint: ## Run linters
	cd backend && go fmt ./... && go vet ./...
	cd frontend && npm run lint 2>/dev/null || true

typecheck: ## Run type checks
	cd backend && go build ./...
	cd frontend && npm run typecheck

# === Clean ===
clean: ## Remove containers, volumes, and build artifacts
	docker compose -f docker/docker-compose.yml down -v --remove-orphans
	rm -rf frontend/dist frontend/node_modules/.vite

# === Production ===
prod-check: ## Validate production configuration
	@echo "Checking production environment..."
	@grep -q "change-me-in-production" .env.production && echo "ERROR: .env.production contains insecure defaults!" || echo "OK"
	docker compose -f docker/docker-compose.yml config --quiet && echo "Docker Compose: OK"