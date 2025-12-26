.PHONY: help build run test clean dev migrate-up migrate-down docker-build docker-run

# Переменные
APP_NAME=queue-service
BUILD_DIR=bin
GO=go
GOFLAGS=-v
DOCKER_IMAGE=online-queue

help: ## Показать справку
	@echo "Доступные команды:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Собрать бинарный файл
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GO) build $(GOFLAGS) -o $(BUILD_DIR)/$(APP_NAME) ./cmd/queue-service

run: ## Запустить приложение
	@echo "Running $(APP_NAME)..."
	$(GO) run ./cmd/queue-service/main.go

dev: ## Запустить в режиме разработки (с hot reload, требует air)
	@if command -v air > /dev/null; then \
		air; \
	else \
		echo "air не установлен. Установите: go install github.com/cosmtrek/air@latest"; \
		echo "Запуск без hot reload..."; \
		$(MAKE) run; \
	fi

test: ## Запустить тесты
	@echo "Running tests..."
	$(GO) test -v ./...

test-coverage: ## Запустить тесты с покрытием
	@echo "Running tests with coverage..."
	$(GO) test -v -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

clean: ## Удалить собранные файлы
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out coverage.html

deps: ## Установить зависимости
	@echo "Installing dependencies..."
	$(GO) mod download
	$(GO) mod tidy

fmt: ## Форматировать код
	@echo "Formatting code..."
	$(GO) fmt ./...

lint: ## Запустить линтер (требует golangci-lint)
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run; \
	else \
		echo "golangci-lint не установлен. Установите: https://golangci-lint.run/usage/install/"; \
	fi

# Docker команды

docker-build: ## Собрать Docker образ
	@echo "Building Docker image..."
	docker build -t $(DOCKER_IMAGE):latest .

docker-run: ## Запустить в Docker
	@echo "Running in Docker..."
	docker-compose up -d

docker-stop: ## Остановить Docker контейнеры
	@echo "Stopping Docker containers..."
	docker-compose down

docker-logs: ## Показать логи Docker контейнеров
	docker-compose logs -f

# База данных

db-create: ## Создать базу данных PostgreSQL
	@echo "Creating database..."
	createdb -h localhost -U postgres online_queue

db-drop: ## Удалить базу данных
	@echo "Dropping database..."
	dropdb -h localhost -U postgres online_queue

db-reset: db-drop db-create ## Пересоздать базу данных
	@echo "Database reset complete"

# Прочее

setup: deps ## Первичная настройка проекта
	@echo "Setting up project..."
	@cp -n .env.example .env || true
	@echo "Setup complete! Don't forget to configure .env file"

install: build ## Установить бинарный файл
	@echo "Installing $(APP_NAME)..."
	@cp $(BUILD_DIR)/$(APP_NAME) $(GOPATH)/bin/

version: ## Показать версию Go и зависимостей
	@$(GO) version
	@$(GO) list -m all

