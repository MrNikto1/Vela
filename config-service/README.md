# Config Service

## 1. Описание

Config Service — микросервис управления конфигурацией платформы Vela. Позволяет централизованно хранить и управлять конфигурациями инстансов, сервис-меша, сетевых политик, хранилищ данных, мониторинга и топологии. Использует in-memory хранилище с возможностью seed-данных из YAML-файла при старте.

**Зачем нужен:** В микросервисной архитектуре каждый сервис имеет свою конфигурацию (переменные окружения, YAML-файлы). Config Service предоставляет единое API для управления инфраструктурными настройками всей платформы, что упрощает оркестрацию и исключает рассогласование конфигураций между сервисами.

## 2. Функциональные возможности

- **Управление инстансами** — регистрация, обновление, удаление и получение списка экземпляров микросервисов.
- **Service Mesh** — управление конфигурацией сервис-меша (правила маршрутизации, таймауты, ретраи).
- **Сетевые политики** — управление правилами сетевого взаимодействия между сервисами.
- **Хранилища данных** — конфигурация подключений к БД, Redis, RabbitMQ и другим хранилищам.
- **Мониторинг** — настройки систем мониторинга (Prometheus, Grafana).
- **Топология** — получение полной карты сервисов и их зависимостей.
- **Трафик** — управление правилами маршрутизации трафика (canary, blue-green).
- **Seed-данные** — автоинициализация начальной конфигурации из YAML-файла.

## 3. Технологии

| Компонент | Технология |
|-----------|-----------|
| Язык | Go 1.23 |
| HTTP-роутер | chi v5 |
| Хранилище | In-memory (thread-safe map) |
| Seed-данные | YAML-файл |
| Аутентификация | Auth middleware (JWT) |
| Тестирование | Стандартный testing |
| Docker | Многоступенчатая сборка (alpine) |

## 4. Архитектура

```
┌──────────────────────────────────────────┐
│              Инфраструктура               │
│  In-memory Store · YAML Seed             │
├──────────────────────────────────────────┤
│              Адаптеры                     │
│  HTTP Handlers · Auth Middleware · DTO   │
├──────────────────────────────────────────┤
│              Приложение                   │
│  ManageInstances · ManageMesh            │
│  ManagePolicies · ManageDatastores       │
├──────────────────────────────────────────┤
│              Домен                        │
│  Instance · Mesh · NetworkPolicy         │
│  Datastore · Monitor · Traffic           │
└──────────────────────────────────────────┘
```

### Структура проекта

```
internal/
├── domain/
│   ├── entities/           # Instance, Mesh, NetworkPolicy, Datastore, Monitor, Traffic
│   ├── errors/             # Доменные ошибки
│   └── interfaces/         # ConfigRepository
├── infrastructure/
│   ├── config/             # Конфигурация сервиса
│   └── store/              # In-memory хранилище (thread-safe)
├── bootstrap/              # Seed-данные (загрузка из YAML)
└── api/
    ├── handlers/           # ConfigHandler, HealthHandler
    ├── requests/           # Request DTO
    └── responses/          # Response DTO
```

## 5. Установка и развёртывание

### Требования
- Go 1.23+
- Docker (опционально)

### Локальный запуск

```bash
go mod tidy
go run ./cmd/server
```

### Docker

```bash
docker build -t vela/config-service .
docker run -p 8090:8090 vela/config-service
```

### Docker Compose

```bash
docker-compose up -d
```

### Переменные окружения

| Переменная | По умолчанию | Описание |
|-----------|-------------|---------|
| `CONFIG_SERVER_HOST` | `0.0.0.0` | Хост сервера |
| `CONFIG_SERVER_PORT` | `8090` | Порт сервера |
| `CONFIG_STORE_TYPE` | `memory` | Тип хранилища |
| `AUTH_SERVICE_URL` | `http://auth-service:8080` | URL сервиса аутентификации |
| `AUTH_ENABLED` | `true` | Включить проверку аутентификации |

## 6. API

### Инстансы

| Метод | Путь | Описание |
|-------|------|---------|
| GET | `/api/v1/config/instances` | Список всех инстансов |
| POST | `/api/v1/config/instances` | Создать инстанс |
| GET | `/api/v1/config/instances/{id}` | Получить инстанс по ID |
| PUT | `/api/v1/config/instances/{id}` | Обновить инстанс |
| DELETE | `/api/v1/config/instances/{id}` | Удалить инстанс |

### Service Mesh

| Метод | Путь | Описание |
|-------|------|---------|
| GET | `/api/v1/config/service-mesh` | Конфигурация service mesh |
| PUT | `/api/v1/config/service-mesh` | Обновить service mesh |

### Сетевые политики

| Метод | Путь | Описание |
|-------|------|---------|
| GET | `/api/v1/config/network-policies` | Список политик |
| POST | `/api/v1/config/network-policies` | Создать политику |
| DELETE | `/api/v1/config/network-policies/{id}` | Удалить политику |

### Хранилища данных

| Метод | Путь | Описание |
|-------|------|---------|
| GET | `/api/v1/config/datastores` | Список хранилищ |
| POST | `/api/v1/config/datastores` | Создать хранилище |

### Мониторинг и топология

| Метод | Путь | Описание |
|-------|------|---------|
| GET | `/api/v1/config/monitoring` | Настройки мониторинга |
| PUT | `/api/v1/config/monitoring` | Обновить настройки |
| GET | `/api/v1/config/topology` | Топология сервисов |

### Трафик

| Метод | Путь | Описание |
|-------|------|---------|
| GET | `/api/v1/config/traffic` | Правила трафика |
| PUT | `/api/v1/config/traffic` | Обновить правила |

### Health

| Метод | Путь | Описание |
|-------|------|---------|
| GET | `/api/health` | Проверка работоспособности |

## 7. Тестирование

```bash
# Все тесты
go test -v -count=1 ./...
```

## 8. Seed-данные

При старте сервис загружает начальную конфигурацию из файла `bootstrap/config.yaml`:

```yaml
instances:
  - id: "auth-service-1"
    name: "auth-service"
    version: "1.0.0"
    host: "auth-service:8080"
    status: "active"

service_mesh:
  enabled: true
  mtls: true

network_policies:
  - id: "allow-auth-to-users"
    source: "auth-service"
    destination: "user-profile-service"
    ports: ["8080"]
    protocol: "HTTP"
```
