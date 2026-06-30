# API Gateway

## 1. Описание

API Gateway — это единая точка входа для всех клиентских запросов в платформе Vela. Сервис принимает входящие HTTP-запросы, выполняет проверку подлинности (верификацию JWT-токена), применяет ограничения скорости (rate limiting) и маршрутизирует запросы к соответствующим внутренним микросервисам.

**Зачем нужен:** Без единого шлюза каждый клиент должен знать адреса и порты всех внутренних сервисов, что усложняет разработку клиентов, создаёт проблемы с безопасностью и затрудняет управление трафиком. Gateway централизует сквозную аутентификацию, мониторинг, логирование и балансировку.

## 2. Функциональные возможности

- **Маршрутизация запросов** — проксирование HTTP-запросов к сервисам: `auth-service`, `user-profile-service`, `chat-service`, `voice-video-service`, `notification-service`, `analytics-service`, `config-service`.
- **Верификация JWT** — проверка access-токена для защищённых маршрутов. Поддерживается кэширование верифицированных токенов в памяти для снижения нагрузки на auth-service.
- **Rate Limiting** — ограничение количества запросов от одного клиента.
- **Service Discovery** — статическое описание адресов внутренних сервисов с возможностью расширения.
- **CORS** — настройка кросс-доменных запросов.
- **Graceful Shutdown** — корректное завершение работы при получении сигнала SIGTERM/SIGINT.

## 3. Технологии

| Компонент | Технология |
|-----------|-----------|
| Язык | Go 1.25 |
| HTTP-роутер | chi v5 |
| Авторизация | golang-jwt v5 |
| Service Discovery | Встроенный in-memory реестр |
| Кэш токенов | In-memory (sync.Map) |
| Rate limiter | In-memory (скользящее окно) |
| Тестирование | Стандартный testing + httptest |

## 4. Архитектура

```
Клиент → API Gateway
                ├── /api/v1/auth/*     → auth-service
                ├── /api/v1/users/*    → user-profile-service
                ├── /api/v1/chat/*     → chat-service
                ├── /api/v1/voice/*    → voice-video-service
                ├── /api/v1/notifications/* → notification-service
                ├── /api/v1/analytics/* → analytics-service
                └── /api/v1/config/*   → config-service
```

**Middleware пайплайн:**
1. Rate Limiter — отклоняет запросы при превышении лимита
2. Auth Middleware — верифицирует JWT, извлекает userID в контекст
3. Proxy — перенаправляет запрос в целевой сервис

## 5. Установка и развёртывание

### Требования
- Go 1.25+
- Доступ к внутренним сервисам (запущены и доступны по сети)

### Локальный запуск

```bash
# Установка зависимостей
go mod download

# Запуск
go run ./cmd/server

# Сборка бинарного файла
go build -o bin/gateway ./cmd/server
./bin/gateway
```

### Переменные окружения

| Переменная | По умолчанию | Описание |
|-----------|-------------|---------|
| `GATEWAY_PORT` | `8080` | Порт HTTP-сервера |
| `AUTH_SERVICE_URL` | `http://localhost:8081` | Адрес auth-service |
| `USER_PROFILE_SERVICE_URL` | `http://localhost:8082` | Адрес user-profile-service |
| `CHAT_SERVICE_URL` | `http://localhost:8083` | Адрес chat-service |
| `VOICE_SERVICE_URL` | `http://localhost:8084` | Адрес voice-video-service |
| `NOTIFICATION_SERVICE_URL` | `http://localhost:8085` | Адрес notification-service |
| `ANALYTICS_SERVICE_URL` | `http://localhost:8086` | Адрес analytics-service |
| `CONFIG_SERVICE_URL` | `http://localhost:8087` | Адрес config-service |

## 6. Конфигурация

Путь к файлу конфигурации указывается через переменную `CONFIG_PATH`. Формат — YAML:

```yaml
server:
  port: 8080
  read_timeout: 10s
  write_timeout: 10s

services:
  auth:
    url: http://auth-service:8080
    timeout: 5s
  user_profile:
    url: http://user-profile-service:8080
    timeout: 5s

auth:
  jwt_secret: "your-secret-key"
  cache_ttl: 5m

rate_limiter:
  requests_per_second: 100
  burst: 200
```

## 7. Тестирование

```bash
# Запуск всех тестов
go test -v -race -count=1 ./...

# Запуск интеграционных тестов
go test -v -tags=integration ./tests/

# Запуск нагрузочного тестирования
go test -v -run TestLoad ./tests/
```

## 8. API (маршруты)

Gateway не предоставляет собственных эндпоинтов, кроме health-check:

| Метод | Путь | Описание |
|-------|------|---------|
| GET | `/api/health` | Проверка работоспособности шлюза |

Все остальные пути проксируются к соответствующим внутренним сервисам согласно префиксам маршрутов.

## 9. Разработка

### Структура проекта

```
internal/
├── auth/            # Верификация JWT-токенов (локальная + удалённая)
│   ├── verifier.go  # Verifier с кэшированием
│   └── cache.go     # In-memory кэш верифицированных токенов
├── config/          # Загрузка и хранение конфигурации
├── discovery/       # Service discovery (реестр сервисов)
├── gateway/         # HTTP-прокси (перенаправление запросов)
├── handler/         # Health-check handler
└── middleware/      # Auth, rate-limiter, прочие middleware
```

### Правила разработки

- Все новые сервисы регистрируются в `internal/discovery/discovery.go`
- Для нового middleware — создать файл в `internal/middleware/` и добавить в пайплайн `main.go`
- Rate limiter использует алгоритм Token Bucket; при необходимости заменить на Redis-based для горизонтального масштабирования
