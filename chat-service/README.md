# Chat Service

## 1. Описание

Chat Service — микросервис обмена сообщениями в реальном времени на платформе Vela. Поддерживает создание чатов (личных и групповых), отправку и редактирование сообщений, историю переписки, вложения, индикаторы присутствия (online/typing), сквозное шифрование (E2EE) и уведомления о новых сообщениях. Сервис предоставляет три интерфейса доступа: HTTP API (REST), WebSocket (real-time) и gRPC (внутреннее взаимодействие).

**Зачем нужен:** Выделенный сервис чатов позволяет обрабатывать тысячи одновременных WebSocket-подключений, хранить большой объём сообщений (с использованием Cassandra для горизонтального масштабирования) и обеспечивать низкую задержку доставки сообщений без влияния на другие функции платформы.

## 2. Функциональные возможности

- **Управление чатами** — создание (личный/групповой), получение информации, добавление/удаление участников, удаление чата.
- **Отправка сообщений** — текст, вложения (изображения, файлы), редактирование, удаление, пагинированная история.
- **WebSocket real-time** — доставка сообщений в реальном времени, индикаторы печатания (typing), статусы присутствия (online/offline), уведомления о прочтении.
- **gRPC API** — внутреннее взаимодействие с другими микросервисами.
- **Сквозное шифрование (E2EE)** — обмен публичными ключами через X3DH, шифрование сообщений через Double Ratchet алгоритм. Ключи хранятся в Redis.
- **Presence (присутствие)** — отслеживание онлайн-статуса пользователей, подписка на изменения.
- **Уведомления** — отправка событий через RabbitMQ для notification-service.
- **Интеграция с Tinode** — возможность использования Tinode как альтернативного бэкенда чатов.

## 3. Технологии

| Компонент | Технология |
|-----------|-----------|
| Язык | Go 1.23 |
| HTTP-роутер | Gin v10 |
| Базы данных | PostgreSQL (pgx) + Cassandra/ScyllaDB (gocql) |
| Кэш / Presence | Redis (go-redis v9) |
| Брокер сообщений | RabbitMQ (amqp091-go) |
| WebSocket | github.com/gorilla/websocket |
| gRPC | google.golang.org/grpc + protobuf |
| Сквозное шифрование | X3DH + Double Ratchet (собственная реализация) |
| DI-контейнер | Google Wire |
| Тестирование | Стандартный testing + моки |
| Алгоритмы | atomic (uber-go) |

## 4. Архитектура

```
┌───────────────────────────────────────────────────────────────┐
│                      Инфраструктура                             │
│  PostgreSQL · Cassandra · Redis · RabbitMQ                     │
│  Tinode Adapter · Auth gRPC/HTTP Client · E2E Crypto          │
├───────────────────────────────────────────────────────────────┤
│                      Доставка (Delivery)                        │
│  HTTP Handlers (REST) · WebSocket Hub · gRPC Server            │
├───────────────────────────────────────────────────────────────┤
│                      Приложение (Application / Use Cases)       │
│  CreateChat · SendMessage · GetHistory · SetOnline · ...       │
│  Mappers · DTO · Validators                                    │
├───────────────────────────────────────────────────────────────┤
│                      Ядро (Core)                                │
│  Chat · Message · Attachment · User (entities)                 │
│  Chat/Member/Message/Presence (interfaces)                     │
│  ChatId · MessageId · UserId (Value Objects)                   │
└───────────────────────────────────────────────────────────────┘
```

### Структура проекта

```
internal/
├── core/                  # Доменный слой
│   ├── entities/          # Chat, Message, Attachment, User
│   ├── errors/            # Domain errors
│   ├── interfaces/        # ChatRepo, MessageRepo, PresenceRepo, EventBus, AuthService...
│   │   ├── repositories/  # ChatRepository, MessageRepository, PresenceRepository
│   │   ├── events/        # EventBus interface
│   │   └── service/       # AuthService, NotificationService
│   └── valueObjects/      # ChatId, MessageId, UserId
├── application/           # Use Cases
│   ├── usecases/          # chat/, message/, presence/ (по 4 use case в каждом)
│   ├── dto/               # AuthDTO, ChatDTO, MessageDTO
│   ├── mapper/            # MessageMapper (entity <-> DTO)
│   └── validators/        # Валидация входных данных
├── delivery/              # Адаптеры
│   ├── https/             # HTTP: handlers, middleware, router
│   ├── websocket/         # WebSocket: connection, hub, handler (gorilla/websocket)
│   └── grpc/              # gRPC: proto-файлы, server
└── infrastructure/        # Инфраструктура
    ├── persistence/       # postgres/, cassandra/, redis/ (реализации репозиториев)
    ├── broker/            # RabbitMQ consumer + publisher, logger
    ├── clients/           # auth_grpc/, auth_http/, tinode/ (адаптеры)
    ├── crypto/            # E2E: key_manager, mem_store, redis_store, e2e.go
    └── config/            # Конфигурация
```

## 5. Установка и развёртывание

### Требования
- Go 1.23+
- PostgreSQL 16+
- Cassandra 4.1+ (или ScyllaDB)
- Redis 7+
- RabbitMQ 3.12+
- Protocol Buffers (для gRPC)
- Google Wire (для генерации DI)

### Локальный запуск

```bash
cd chat-service

# Установка зависимостей
make deps

# Генерация protobuf и wire
make generate

# Запуск с hot-reload (использует air или go run)
make dev

# Сборка
make build

# Запуск продакшн-сборки
make run
```

### Docker Compose

```bash
docker-compose up -d
```

Поднимает: `chat-service`, `postgres` (16-alpine), `cassandra` (4.1), `redis` (7-alpine), `rabbitmq` (3.12-management). Все сервисы объединены сетью `vela-net`.

### Docker

```bash
docker build -f deployments/docker/Dockerfile -t vela/chat-service .
```

### Kubernetes

```bash
kubectl apply -f deployments/k8s/
```

### Конфигурация

Файл `configs/config.yaml`:

```yaml
server:
  http_port: 8080
  ws_port: 8081
  grpc_port: 9090

postgres:
  url: "postgresql://user:pass@localhost:5432/chat"

cassandra:
  hosts: ["localhost:9042"]
  keyspace: vela_chat

redis:
  address: "localhost:6379"

rabbitmq:
  url: "amqp://guest:guest@localhost:5672"

auth:
  grpc_url: "localhost:50051"
  http_url: "http://auth-service:8080"

encryption:
  enabled: true
  key_ttl: 24h
```

## 6. API

### REST (HTTP)

| Метод | Путь | Описание |
|-------|------|---------|
| GET | `/api/v1/health` | Проверка работоспособности |
| POST | `/api/v1/chats` | Создать чат |
| GET | `/api/v1/chats/{id}` | Информация о чате |
| DELETE | `/api/v1/chats/{id}` | Удалить чат |
| POST | `/api/v1/chats/{id}/members` | Добавить участника |
| DELETE | `/api/v1/chats/{id}/members/{userId}` | Удалить участника |
| POST | `/api/v1/chats/{id}/messages` | Отправить сообщение |
| GET | `/api/v1/chats/{id}/messages` | История сообщений (пагинация) |
| PATCH | `/api/v1/chats/{id}/messages/{msgId}` | Редактировать сообщение |
| DELETE | `/api/v1/chats/{id}/messages/{msgId}` | Удалить сообщение |

### WebSocket

| Путь | Описание |
|------|---------|
| `/ws` | WebSocket-соединение (query: `token=`) |

События WebSocket:
- `message.new` — новое сообщение
- `message.edited` — сообщение отредактировано
- `message.deleted` — сообщение удалено
- `typing.start` / `typing.stop` — пользователь печатает
- `presence.online` / `presence.offline` — смена статуса
- `presence.typing` — индикатор печатания

### gRPC

| Метод | Описание |
|-------|---------|
| `SendMessage` | Отправка сообщения |
| `GetHistory` | Получение истории |
| `CreateChat` | Создание чата |
| `GetPresence` | Получение статуса пользователя |

## 7. Тестирование

```bash
# Быстрые тесты (юниты)
make short-test

# Все тесты с race detector
make test

# Покрытие
make test-coverage

# Линтеры
make lint
make check   # lint + vet + staticcheck

# Интеграционные тесты
go test -v -tags=integration ./tests/
```

## 8. Миграции базы данных

```
deployments/sql/migrations/
├── 001_create_chats.sql
├── 002_create_messages.sql
├── 003_create_media.sql
└── 004_create_presence.sql

deployments/cassandra/schema.cql   # Cassandra-схема для сообщений
```

Применение миграций:
```bash
make migrate
```

## 9. Разработка

### Makefile

```bash
make help             # Список всех команд
make dev              # Запуск dev-режима
make build            # Сборка
make test             # Тестирование
make lint             # Линтинг
make generate         # Генерация protobuf + wire
make proto            # Только protobuf
make migrate          # Применение миграций
make docker-build     # Сборка Docker-образа
```

### Use Cases (паттерн)

Архитектура use cases следует принципу один файл — один сценарий:

```
usecases/chat/
├── create_chat.go      # CreateChatUseCase
├── get_chat_info.go    # GetChatInfoUseCase
├── add_member.go       # AddMemberUseCase
└── delete_chat.go      # DeleteChatUseCase

usecases/message/
├── send_message.go     # SendMessageUseCase
├── get_history.go      # GetHistoryUseCase
├── edit_message.go     # EditMessageUseCase
└── delete_message.go   # DeleteMessageUseCase

usecases/presence/
├── set_online.go       # SetOnlineUseCase
├── set_offline.go      # SetOfflineUseCase
├── get_presence.go     # GetPresenceUseCase
└── handle_typing.go    # HandleTypingUseCase
```

### DI-контейнер

Для внедрения зависимостей используется Google Wire. Файлы `wire.go` и `wire_gen.go` находятся в `cmd/api/`. Для перегенерации:

```bash
make generate
```

### Сквозное шифрование

- **Ключи:** X3DH (Extended Triple Diffie-Hellman) для первоначального обмена ключами.
- **Шифрование сообщений:** Double Ratchet алгоритм (собственная реализация).
- **Хранилище ключей:** Redis (основное) + in-memory (резервное).
- **Управление ключами:** KeyManager в `internal/infrastructure/crypto/`.

### Интеграция с Tinode

Сервис поддерживает адаптер для Tinode — готового чат-сервера с открытым исходным кодом. Адаптер (`internal/infrastructure/clients/tinode/`) транслирует вызовы Vela API в Tinode API.
