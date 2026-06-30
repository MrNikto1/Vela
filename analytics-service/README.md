# Analytics Service

## 1. Описание

Analytics Service — микросервис сбора, хранения и предоставления аналитических данных платформы Vela. Обрабатывает события от других микросервисов через RabbitMQ, агрегирует метрики активности пользователей и каналов, предоставляет эндпоинты для панели администратора и дашбордов аналитики.

**Зачем нужен:** Централизованный сбор аналитики позволяет строить отчёты по активности платформы (DAU/MAU, активность в каналах, события) без нагрузки на сервисы, генерирующие эти данные. Асинхронная обработка через RabbitMQ гарантирует, что аналитика не влияет на производительность основных сервисов.

## 2. Функциональные возможности

- **Сбор событий** — приём аналитических событий через RabbitMQ (consumer) и HTTP API.
- **Метрики пользователей** — ежедневные метрики по пользователям (DAU, активность).
- **Метрики каналов** — ежедневная активность по каналам/чатам.
- **Платформенные метрики** — глобальные метрики платформы (регистрации, входы, сообщения).
- **Административные отчёты** — сгенерированные отчёты для панели администратора.
- **Кэширование** — кэширование часто запрашиваемых метрик в Redis.
- **Пагинация и фильтрация** — все списки метрик поддерживают пагинацию, фильтры по дате и типу.

## 3. Технологии

| Компонент | Технология |
|-----------|-----------|
| Язык | Go 1.25 |
| HTTP-роутер | chi v5 |
| База данных | PostgreSQL (pgx v5) |
| Кэш | Redis (go-redis v9) |
| Брокер сообщений | RabbitMQ (amqp091-go) |
| Аутентификация | API Key (middleware) |
| Миграции | golang-migrate |
| Тестирование | Стандартный testing + моки |

## 4. Архитектура

```
┌─────────────────────────────────────────────────┐
│                  Инфраструктура                    │
│  PostgreSQL · Redis · RabbitMQ Consumer           │
├─────────────────────────────────────────────────┤
│                  Адаптеры                          │
│  HTTP Handlers · API Key Middleware               │
├─────────────────────────────────────────────────┤
│                  Приложение                        │
│  AggregateMetrics · GenerateReports               │
│  HandleAnalyticsEvent                             │
├─────────────────────────────────────────────────┤
│                  Домен                             │
│  AnalyticsEvent · UserDailyMetric                 │
│  ChannelDailyActivity · PlatformDailyMetric       │
│  AdminReport                                      │
└─────────────────────────────────────────────────┘
```

### Структура проекта

```
internal/
├── domain/
│   ├── entities/           # AnalyticsEvent, UserActivity, UserDailyMetric
│   │                       # ChannelDailyActivity, PlatformDailyMetric, AdminReport
│   ├── errors/             # Доменные ошибки
│   └── interfaces/         # Репозитории для каждой сущности
├── infrastructure/
│   ├── postgres/           # Pool + реализации репозиториев
│   ├── rabbitmq/           # Consumer (подписка на события)
│   ├── redis/              # Кэш метрик
│   └── config/             # Конфигурация
└── api/
    ├── handlers/           # AnalyticsHandler, MetricsHandler, AdminHandler, HealthHandler
    └── middleware/          # API Key middleware
```

## 5. Установка и развёртывание

### Требования
- Go 1.25+
- PostgreSQL
- Redis
- RabbitMQ

### Локальный запуск

```bash
go mod tidy
make run
```

### Makefile

```bash
make build         # Сборка
make run           # Сборка + запуск
make test          # Все тесты
make lint          # Линтинг
make migrate-up    # Применение миграций
make deps          # Установка зависимостей
```

## 6. API

| Метод | Путь | Описание | Аутентификация |
|-------|------|---------|---------------|
| GET | `/api/health` | Проверка работоспособности | Нет |
| POST | `/api/v1/analytics/events` | Отправка аналитического события | API Key |
| GET | `/api/v1/analytics/events` | Список событий (с фильтрацией) | API Key |
| GET | `/api/v1/metrics/users/daily` | Ежедневные метрики пользователей | API Key |
| GET | `/api/v1/metrics/channels/daily` | Ежедневные метрики каналов | API Key |
| GET | `/api/v1/metrics/platform/daily` | Платформенные метрики | API Key |
| GET | `/api/v1/admin/reports` | Список административных отчётов | API Key |
| POST | `/api/v1/admin/reports/generate` | Генерация отчёта | API Key |

## 7. Тестирование

```bash
# Модульные тесты
make test

# Интеграционные тесты
go test -v -tags=integration ./tests/
```

## 8. Миграции

```
migrations/
└── 001_initial_schema.up.sql   # Таблицы для всех метрик и событий
```

Применение: `make migrate-up` (настроить URL БД в Makefile).
