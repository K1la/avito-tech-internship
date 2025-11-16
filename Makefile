.PHONY: all build run test tidy lint up down logs restart restart-db status migrate clean

# Основные переменные
SERVICE_NAME := prservice
DOCKER_COMPOSE := docker-compose

# Собрать бинарник (если нужно)
build:
	go build -o bin/$(SERVICE_NAME) ./cmd/$(SERVICE_NAME)/

# Запустить проект (docker-compose up --build -d)
up:
	$(DOCKER_COMPOSE) up --build -d

# Остановить проект (docker-compose down)
down:
	$(DOCKER_COMPOSE) down

# Перезапуск всего compose
restart:
	$(DOCKER_COMPOSE) down
	$(DOCKER_COMPOSE) up --build -d

# Перезапуск только базы
restart-db:
	$(DOCKER_COMPOSE) stop db
	$(DOCKER_COMPOSE) up -d db

# Посмотреть логи всех сервисов
logs:
	$(DOCKER_COMPOSE) logs -f

# Статус контейнеров
status:
	$(DOCKER_COMPOSE) ps

# Миграции (пример под goose)
migrate:
	go run ./migrations/migrate.go

# Запустить только app (без докера)
run:
	go run ./cmd/$(SERVICE_NAME)/

# Запустить тесты
test:
	go test ./...

# Go мод tidy
tidy:
	go mod tidy

# Lint
lint:
	golangci-lint run --timeout 2m

# Очистка docker и локальных артефактов
clean:
	rm -rf bin/
	$(DOCKER_COMPOSE) down -v --remove-orphans
	docker system prune -f

# Запустить интеграционные тесты
integration-test-win:
	@echo "Starting integration test environment..."
	$(DOCKER_COMPOSE) -f docker-compose.integration.yml down -v
	$(DOCKER_COMPOSE) -f docker-compose.integration.yml up --build -d
	@echo "Waiting 5s for backend_test service (http://localhost:8081) to be ready..."
	timeout /t 5 /nobreak > nul
	cmd /C "set HTTP_ADDRESS=:8081 && go test -v ./integration_test"
	@echo "Stopping integration test environment..."
	$(DOCKER_COMPOSE) -f docker-compose.integration.yml down -v

integration-test:
	@echo "Starting integration test environment..."
	$(DOCKER_COMPOSE) -f docker-compose.integration.yml down -v
	$(DOCKER_COMPOSE) -f docker-compose.integration.yml up --build -d
	@echo "Waiting 5s for backend_test service (http://localhost:8081) to be ready..."
	sleep 5
	HTTP_ADDRESS=:8081 go test -v ./integration_test
	@echo "Stopping integration test environment..."
	$(DOCKER_COMPOSE) -f docker-compose.integration.yml down -v