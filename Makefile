# Memory Analyzer Makefile

# Переменные
BINARY_NAME=memory-analyzer
GO_FILES=$(shell find . -name '*.go')
INSTALL_PATH=/usr/local/bin

# Цвета для вывода
GREEN=\033[0;32m
NC=\033[0m # No Color

.PHONY: all build run clean install uninstall test fmt vet help

# По умолчанию - сборка
all: build

## build: Собрать проект
build:
	@echo "$(GREEN)Сборка $(BINARY_NAME)...$(NC)"
	@go build -o $(BINARY_NAME) .
	@echo "$(GREEN)Сборка завершена!$(NC)"

## run: Собрать и запустить приложение
run: build
	@echo "$(GREEN)Запуск $(BINARY_NAME)...$(NC)"
	@./$(BINARY_NAME)

## clean: Удалить собранные файлы
clean:
	@echo "$(GREEN)Очистка...$(NC)"
	@go clean
	@rm -f $(BINARY_NAME)
	@echo "$(GREEN)Очистка завершена!$(NC)"

## install: Установить бинарник в систему (требует sudo)
install: build
	@echo "$(GREEN)Установка $(BINARY_NAME) в $(INSTALL_PATH)...$(NC)"
	@sudo cp $(BINARY_NAME) $(INSTALL_PATH)/
	@echo "$(GREEN)Установка завершена!$(NC)"

## uninstall: Удалить бинарник из системы (требует sudo)
uninstall:
	@echo "$(GREEN)Удаление $(BINARY_NAME) из $(INSTALL_PATH)...$(NC)"
	@sudo rm -f $(INSTALL_PATH)/$(BINARY_NAME)
	@echo "$(GREEN)Удаление завершено!$(NC)"

## test: Запустить тесты
test:
	@echo "$(GREEN)Запуск тестов...$(NC)"
	@go test -v ./...

## fmt: Форматировать код
fmt:
	@echo "$(GREEN)Форматирование кода...$(NC)"
	@go fmt ./...
	@echo "$(GREEN)Форматирование завершено!$(NC)"

## vet: Проверить код на потенциальные ошибки
vet:
	@echo "$(GREEN)Проверка кода...$(NC)"
	@go vet ./...
	@echo "$(GREEN)Проверка завершена!$(NC)"

## deps: Загрузить зависимости
deps:
	@echo "$(GREEN)Загрузка зависимостей...$(NC)"
	@go mod download
	@go mod tidy
	@echo "$(GREEN)Зависимости обновлены!$(NC)"

## help: Показать эту справку
help:
	@echo "Доступные команды:"
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' | sed -e 's/^/ /'
