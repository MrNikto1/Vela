# Notification Service

## 1. Описание

Notification Service — микросервис управления уведомлениями на платформе Vela. Отвечает за создание, хранение и доставку уведомлений пользователям через три канала: in-app (внутри приложения), email и push-уведомления. Пользователь может настраивать предпочтения: какие типы уведомлений получать и по каким каналам.

**Зачем нужен:** Уведомления — кросс-сервисная функциональность. Любой микросервис (чат, профиль, аналитика) может инициировать уведомление. Выделенный сервис централизует логику доставки, шаблонизацию, дедупликацию и соблюдение пользовательских предпочтений.

## 2. Функциональные возможности

- **In-app уведомления** — сохранение в БД, получение списка с пагинацией, отметка о прочтении (одно/all).
- **Email-уведомления** — отправка через SMTP/SendGrid с использованием HTML-шаблонов.
- **Push-уведомления** — отправка на мобильные устройства (iOS/Android).
- **Предпочтения уведомлений** — включение/отключение каналов (email/push/in-app) по типам событий.
- **Доменные события** — генерация события `NotificationSent` при успешной отправке.
- **Кэширование шаблонов** — загрузка и кэширование HTML-шаблонов в Redis.

## 3. Технологии

| Компонент | Технология |
|-----------|-----------|
| Язык | Go 1.25 |
| HTTP-роутер | chi v5 |
| База данных | PostgreSQL (pgx v5) |
| Кэш | Redis (go-redis v9) |
| Email | SMTP / SendGrid |
| Push | Firebase Cloud Messaging (планируется) |
| Аутентификация | JWT (middleware) |
| Тестирование | Стандартный testing + моки |

## 4. Архитектура

```
┌──────────────────────────────────────────────┐
│               Инфраструктура                   │
│  PostgreSQL · Redis · Email · Push · SMTP     │
├──────────────────────────────────────────────┤
│               Адаптеры                         │
│  HTTP Handlers · Auth Middleware · DTO        │
├──────────────────────────────────────────────┤
│               Приложение                       │
│  ListNotifications · MarkRead                 │
│  UpdatePreferences · SendNotification         │
├──────────────────────────────────────────────┤
│               Домен                            │
│  Notification · NotificationPreference        │
│  NotificationTemplate                         │
└──────────────────────────────────────────────┘
```

### Структура проекта

```
internal/
├── domain/
│   ├── entities/            # Notification, NotificationPreference, NotificationTemplate
│   ├── errors/              # Доменные ошибки
│   ├── events/              # NotificationSent
│   ├── interfaces/          # NotificationRepository, UnitOfWork
│   └── services/            # Интерфейсы провайдеров доставки
├── infrastructure/
│   ├── cache/               # Redis Cache
│   ├── config/              # Конфигурация
│   ├── db/                  # PostgreSQL pool, UoW, репозитории
│   └── providers/           # EmailService, InAppService, PushService
└── api/
    ├── handlers/            # NotificationHandler, HealthHandler
    ├── middleware/           # AuthMiddleware, ErrorHandler
    ├── requests/            # Запросы
    └── responses/           # Ответы
```

## 5. Установка и развёртывание

### Требования
- Go 1.25+
- PostgreSQL
- Redis (опционально, для кэша шаблонов)
- SMTP-сервер (для email)

### Локальный запуск

```bash
go mod tidy
go run ./cmd/server
```

### Переменные окружения

| Переменная | По умолчанию | Описание |
|-----------|-------------|---------|
| `SERVER_PORT` | `8080` | Порт HTTP-сервера |
| `DATABASE_URL` | — | URL PostgreSQL |
| `REDIS_ADDRESS` | `localhost:6379` | Адрес Redis |
| `EMAIL_SMTP_HOST` | — | SMTP-хост |
| `EMAIL_SMTP_PORT` | `587` | SMTP-порт |
| `EMAIL_USERNAME` | — | Имя пользователя SMTP |
| `EMAIL_PASSWORD` | — | Пароль SMTP |
| `EMAIL_FROM` | `noreply@vela.com` | Адрес отправителя |

## 6. API

| Метод | Путь | Описание | Аутентификация |
|-------|------|---------|---------------|
| GET | `/api/health` | Проверка работоспособности | Нет |
| GET | `/api/v1/notifications` | Список уведомлений (пагинация) | Bearer |
| POST | `/api/v1/notifications/{id}/read` | Отметить как прочитанное | Bearer |
| POST | `/api/v1/notifications/read-all` | Отметить все как прочитанные | Bearer |
| GET | `/api/v1/notifications/preferences` | Получить предпочтения | Bearer |
| PUT | `/api/v1/notifications/preferences` | Обновить предпочтения | Bearer |

## 7. Тестирование

```bash
# Все тесты
go test -v -count=1 ./...

# Интеграционные тесты
go test -v -tags=integration ./tests/
```

## 8. Разработка

### Модель уведомления

```go
type Notification struct {
    ID        string
    UserID    string
    Type      NotificationType   // friend_request, message, system, etc.
    Title     string
    Body      string
    Data      map[string]interface{} // произвольные данные
    Channel   NotificationChannel    // in_app, email, push
    IsRead    bool
    CreatedAt time.Time
}
```

### Провайдеры доставки

- **InAppService** — сохраняет уведомление в БД, доступное через API.
- **EmailService** — отправляет email через SMTP/SendGrid с использованием шаблонов.
- **PushService** — отправка push-уведомлений на мобильные устройства.
