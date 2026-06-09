.PHONY: help docker-up docker-down migrate-auth-up migrate-team-up migrate-asset-up migrate-up run-gateway run-auth run-team run-asset run-worker test clean

help:
	@echo "Available commands:"
	@echo "  make docker-up          - Start all infrastructure services"
	@echo "  make docker-down        - Stop all infrastructure services"
	@echo "  make migrate-up         - Run all database migrations"
	@echo "  make run-gateway        - Run API Gateway"
	@echo "  make run-auth           - Run Auth Service"
	@echo "  make run-team           - Run Team Service"
	@echo "  make run-asset          - Run Asset Service"
	@echo "  make run-worker         - Run Worker Service"
	@echo "  make test               - Run all tests"
	@echo "  make clean              - Clean build artifacts"

# Docker commands
docker-up:
	docker-compose up -d
	@echo "Waiting for services to be healthy..."
	@timeout /t 10 /nobreak >nul
	@echo "Infrastructure services started!"

docker-down:
	docker-compose down

docker-clean:
	docker-compose down -v

# Migration commands
migrate-auth-up:
	@echo "Running Auth Service migrations..."
	@cd migrations\auth && for %%f in (*.sql) do psql -h localhost -p 5432 -U postgres -d users_db -f %%f

migrate-team-up:
	@echo "Running Team Service migrations..."
	@cd migrations\team && for %%f in (*.sql) do psql -h localhost -p 5433 -U postgres -d teams_db -f %%f

migrate-asset-up:
	@echo "Running Asset Service migrations..."
	@cd migrations\asset && for %%f in (*.sql) do psql -h localhost -p 5434 -U postgres -d assets_db -f %%f

migrate-up: migrate-auth-up migrate-team-up migrate-asset-up
	@echo "All migrations completed!"

# Run services
run-gateway:
	go run cmd\gateway\main.go

run-auth:
	go run cmd\auth-service\main.go

run-team:
	go run cmd\team-service\main.go

run-asset:
	go run cmd\asset-service\main.go

run-worker:
	go run cmd\worker-service\main.go

# Testing
test:
	go test -v -race ./...

test-coverage:
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Build
build-all:
	go build -o bin\gateway.exe cmd\gateway\main.go
	go build -o bin\auth-service.exe cmd\auth-service\main.go
	go build -o bin\team-service.exe cmd\team-service\main.go
	go build -o bin\asset-service.exe cmd\asset-service\main.go
	go build -o bin\worker-service.exe cmd\worker-service\main.go

# Clean
clean:
	if exist bin rmdir /s /q bin
	if exist coverage.out del coverage.out
	if exist coverage.html del coverage.html
