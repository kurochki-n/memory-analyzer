# Memory Analyzer

Кроссплатформенный инструмент для мониторинга использования памяти системой и процессами в реальном времени.

![Go Version](https://img.shields.io/badge/Go-1.25.6-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/license-MIT-green)
![Platform](https://img.shields.io/badge/platform-Linux%20%7C%20macOS-lightgrey)

## Описание

Memory Analyzer - это легковесный инструмент командной строки для мониторинга использования памяти в Unix-подобных системах. Утилита предоставляет информацию о:

- **Системной памяти**: общая, используемая, доступная память и swap
- **Процессах**: топ-10 процессов по использованию памяти с отображением PID, имени и объема используемой памяти
- **Обновление в реальном времени**: автоматическое обновление данных каждые 3 секунды

### Основные возможности

- Кроссплатформенность (Linux и macOS)
- Минимальное использование ресурсов
- Интуитивный интерфейс командной строки
- Форматирование размеров памяти (B, KB, MB, GB)
- Процентное отображение использования памяти и swap
- Graceful shutdown при нажатии Ctrl+C

## Демонстрация

```
=== Memory Analyzer ===

System Memory:
Total:          16.00 GB
Used:           12.34 GB (77.1%)
Available:       3.66 GB
Swap Used:     512.00 MB (25.0%)

Top Memory Processes:
PID      NAME            MEMORY
-----------------------------------
1234     Chrome          2.34 GB
5678     code            1.12 GB
9012     firefox         987.45 MB
3456     docker          654.32 MB
...

Updated: 2026-02-08 15:30:45
Press Ctrl+C to exit
```

## Требования к системе

- **Операционная система**: Linux или macOS
- **Go версия**: 1.25.6 или выше
- **Права доступа**: базовые права для чтения `/proc` (Linux) или выполнения системных команд (macOS)

### Зависимости

Проект не использует внешние зависимости и полностью основан на стандартной библиотеке Go.

## Установка

### Способ 1: Сборка из исходников

```bash
# Клонируйте репозиторий
git clone https://github.com/yourusername/memory-analyzer.git
cd memory-analyzer

# Соберите проект
go build -o memory-analyzer

# Запустите
./memory-analyzer
```

### Способ 2: Использование Makefile

```bash
# Сборка
make build

# Запуск
make run

# Установка в систему
make install
```

### Способ 3: Прямой запуск

```bash
go run main.go
```

## Примеры использования

### Базовый запуск

```bash
./memory-analyzer
```

### Программное использование (как библиотека)

```go
package main

import (
    "fmt"
    "runtime"
)

func main() {
    var reader MemoryReader

    switch runtime.GOOS {
    case "darwin":
        reader = &DarwinMemoryReader{}
    case "linux":
        reader = &LinuxMemoryReader{}
    }

    // Получить информацию о системной памяти
    sysInfo, err := reader.ReadSystemMemory()
    if err != nil {
        panic(err)
    }

    fmt.Printf("Общая память: %s\n", FormatMemorySize(sysInfo.TotalMemory))
    fmt.Printf("Доступная память: %s\n", FormatMemorySize(sysInfo.AvailableMemory))

    // Получить список процессов
    pids, err := reader.GetProcessList()
    if err != nil {
        panic(err)
    }

    // Получить использование памяти конкретным процессом
    for _, pid := range pids[:5] {
        mem, err := reader.ReadProcessMemory(pid)
        if err == nil {
            fmt.Printf("PID %d: %s\n", pid, FormatMemorySize(mem))
        }
    }
}
```

## Структура проекта

```
memory-analyzer/
├── main.go           # Основной файл приложения
├── go.mod            # Файл зависимостей Go
├── Makefile          # Автоматизация сборки
├── README.md         # Документация
├── .gitignore        # Игнорируемые файлы
└── LICENSE           # Лицензия проекта
```

### Архитектура

Проект построен на основе интерфейса `MemoryReader`, который предоставляет единое API для работы с разными операционными системами:

- **`MemoryReader`** - интерфейс для чтения информации о памяти
  - `ReadSystemMemory()` - получение информации о системной памяти
  - `GetProcessList()` - получение списка всех процессов
  - `ReadProcessMemory(pid)` - получение использования памяти процессом

- **`LinuxMemoryReader`** - реализация для Linux (использует `/proc`)
- **`DarwinMemoryReader`** - реализация для macOS (использует `sysctl`, `vm_stat`, `ps`)

### Основные типы данных

- **`SystemMemoryInfo`** - информация о системной памяти
- **`ProcessInfo`** - информация о процессе
- **`DisplayConfig`** - конфигурация отображения

## Планы по развитию

- [ ] Поддержка Windows
- [ ] Экспорт данных в JSON/CSV формат
- [ ] Веб-интерфейс для удаленного мониторинга
- [ ] История использования памяти с графиками
- [ ] Настраиваемые алерты при превышении порогов
- [ ] Фильтрация процессов по имени/пользователю
- [ ] Поддержка мониторинга удаленных хостов
- [ ] Docker-образ для контейнеризации
- [ ] Конфигурационный файл для кастомизации

## Лицензия

Этот проект распространяется под лицензией MIT. Подробности в файле [LICENSE](LICENSE).