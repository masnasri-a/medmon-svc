SHELL := /bin/bash

.PHONY: help
help: ## Display this help screen
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

.PHONY: run
run: ## Run the application
	go run cmd/main.go

.PHONY: build
build: ## Build the application
	go build -o bin/medmon-api cmd/main.go

.PHONY: test
test: ## Run tests
	go test -v ./...

.PHONY: test-coverage
test-coverage: ## Run tests with coverage
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

.PHONY: lint
lint: ## Run linter
	golangci-lint run

.PHONY: fmt
fmt: ## Format code
	go fmt ./...

.PHONY: tidy
tidy: ## Tidy dependencies
	go mod tidy

.PHONY: docker-build
docker-build: ## Build docker image
	docker build -t medmon-backend:latest .

.PHONY: docker-up
docker-up: ## Start docker compose
	docker-compose up -d

.PHONY: docker-down
docker-down: ## Stop docker compose
	docker-compose down

.PHONY: docker-logs
docker-logs: ## View docker logs
	docker-compose logs -f backend

.PHONY: migrate
migrate: ## Run database migrations
	@echo "Auto migration runs on app startup"

.PHONY: clean
clean: ## Clean build files
	rm -rf bin/
	rm -f coverage.out

.PHONY: db-migrate
db-migrate: ## Run database migrations
	./database/migrate.sh migrate

.PHONY: db-seed
db-seed: ## Seed database with dummy data
	./database/migrate.sh seed

.PHONY: db-reset
db-reset: ## Reset database (migrate + seed)
	./database/migrate.sh reset

.PHONY: db-fresh
db-fresh: ## Fresh database (drop, create, migrate, seed)
	./database/migrate.sh fresh

.PHONY: db-status
db-status: ## Check database status
	./database/migrate.sh status

.PHONY: gen-hash
gen-hash: ## Generate bcrypt hash for password (usage: make gen-hash PASS=yourpassword)
	@go run database/generate_hash.go $(PASS)
