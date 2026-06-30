# Auth Service

## 1. Описание

Auth Service — центральный сервис аутентификации и авторизации платформы Vela. Отвечает за регистрацию пользователей, вход в систему, управление сессиями (JWT + refresh-токены), двухфакторную аутентификацию (TOTP), федеративный вход через OAuth2-провайдеров (Google, GitHub), управление ролями и базовые CRUD-операции над пользователями.

**Зачем нужен:** Обеспечивает единую систему идентификации для всех микросервисов платформы. Без него каждый сервис был бы вынужден самостоятельно реализовывать хранение учётных записей, проверку паролей и выпуск токенов, что привело бы к дублированию кода и дырам в безопасности.

## 2. Функциональные возможности

- **Регистрация** — создание учётной записи с email, паролем (bcrypt), username, displayName.
- **Вход** — аутентификация по email + пароль с rate limiting (Redis) для защиты от brute force (порог — 5 неудачных попыток).
- **JWT-токены** — выпуск access-токена (HS256, 15 мин) и refresh-токена (7 дней, с отзывом).
- **Refresh токенов** — ротация refresh-токенов с отзывом предыдущего (rotation + revoke).
- **Выход** — отзыв всех refresh-токенов пользователя.
- **Двухфакторная аутентификация (2FA)** — TOTP (RFC 6238, SHA1, 6 цифр), генерация backup-кодов, QR-код для Google Authenticator.
- **Федеративный вход** — OAuth2 через Google и GitHub.
- **Управление ролями** — назначение ролей (User, Admin, Moderator), привязка разрешений к ролям.
- **Управление профилем** — изменение displayName, пароля, получение данных текущего пользователя.
- **Доменные события** — генерация событий (UserRegistered, UserLoggedIn, PasswordChanged, AccountLocked, FederatedLinked/Unlinked) для интеграции с другими сервисами.
- **Валидация токенов** — эндпоинт для проверки access-токена (используется API Gateway и другими сервисами).

## 3. Технологии

| Компонент | Технология |
|-----------|-----------|
| Язык | Go 1.25 |
| HTTP-роутер | chi v5 |
| База данных | PostgreSQL 14+ (pgx v5) |
| Кэш | Redis 6+ (go-redis v9) |
| JWT | golang-jwt v5 |
| Хеширование паролей | bcrypt (golang.org/x/crypto) |
| TOTP | pquerna/otp v1.4 |
| Email | gomail v2 |
| Валидация | go-playground/validator v10 |
| Тестирование | Стандартный testing + моки |
| Документация | OpenAPI 3.0 (YAML + Swagger UI) |

## 4. Архитектура (Clean Architecture)

```
┌─────────────────────────────────────────────────────────────┐
│                      Инфраструктура                          │
│  JWT · TOTP · BCrypt · Google · GitHub                      │
│  PostgreSQL · Redis · Email                                  │
├─────────────────────────────────────────────────────────────┤
│                      Адаптеры                                 │
│  HTTP Handlers · Request DTO · Response DTO · Middleware     │
├─────────────────────────────────────────────────────────────┤
│                      Приложение (Use Cases)                   │
│  Register · Login · Refresh · Logout · 2FA · Federation     │
├─────────────────────────────────────────────────────────────┤
│                      Домен                                    │
│  Entities · Value Objects · Events · Interfaces · Errors    │
└─────────────────────────────────────────────────────────────┘
```

Зависимости направлены внутрь: внешние слои зависят от внутренних, но не наоборот.

### Структура проекта

```
internal/
├── domain/               # Доменный слой
│   ├── entities/         # Ядро: User, Role, RefreshToken, и т.д.
│   ├── valueobjects/     # Email, HashedPassword
│   ├── events/           # Доменные события (6 типов)
│   ├── errors/           # Иерархия ошибок (DomainError + 16 наследников)
│   ├── interfaces/       # Репозитории (UserRepository, RoleRepository и т.д.)
│   └── services/         # Интерфейсы сервисов (TokenService, PasswordHasher...)
├── infrastructure/       # Инфраструктура
│   ├── auth/             # JWTService, TOTPService, OAuth-провайдеры
│   ├── crypto/           # BcryptHasher
│   ├── cache/            # RedisCache
│   ├── config/           # Конфигурация из .env / переменных окружения
│   ├── db/               # PostgreSQL pool, Unit of Work, репозитории
│   └── email/            # EmailService (gomail / mock)
└── api/                  # Адаптеры
    ├── handlers/         # AuthHandler, FederationHandler, UserHandler, HealthHandler
    ├── middleware/        # AuthMiddleware, ErrorHandler
    ├── requests/         # RegisterRequest, LoginRequest, RefreshTokenRequest
    └── responses/        # AuthResponse, LoginResponse, UserProfileDTO
```

## 5. Установка и развёртывание

### Требования
- Go 1.25+
- PostgreSQL 14+
- Redis 6+
- SMTP-сервер (опционально, для email-уведомлений)

### Локальный запуск

```bash
# Клонирование и переход
cd auth-service

# Настройка окружения
cp .env.example .env
# Отредактируйте .env: DB_HOST, DB_USER, DB_PASSWORD, JWT_SECRET

# Установка зависимостей
go mod tidy

# Применение миграций
psql -h $DB_HOST -U $DB_USER -d $DB_NAME -f migrations/001_initial_schema.up.sql

# Запуск
go run ./cmd/server
```

### Запуск через Docker

```bash
docker-compose up -d
```

Поднимает три контейнера: `auth` (сам сервис на :8080), `db` (PostgreSQL), `redis` (Redis), `maildev` (тестовый SMTP на :1025, UI на :8025).

### Сборка

```bash
make build
# Бинарный файл: bin/auth-service

make run
# Сборка + запуск
```

## 6. Конфигурация

Переменные окружения (файл `.env`):

| Переменная | По умолчанию | Описание |
|-----------|-------------|---------|
| `SERVER_PORT` | `8080` | Порт HTTP-сервера |
| `DB_HOST` | `localhost` | Хост PostgreSQL |
| `DB_PORT` | `5432` | Порт PostgreSQL |
| `DB_USER` | `danil_admin` | Пользователь БД |
| `DB_PASSWORD` | — | Пароль БД |
| `DB_NAME` | `AuthServiceDb` | Имя БД |
| `JWT_SECRET` | — | Секрет для подписи JWT |
| `JWT_ACCESS_EXPIRATION_MIN` | `15` | Время жизни access-токена (мин) |
| `JWT_REFRESH_EXPIRATION_DAYS` | `7` | Время жизни refresh-токена (дней) |
| `REDIS_ADDRESS` | `localhost:6379` | Адрес Redis |
| `EMAIL_USE_MOCK` | `true` | Использовать mock-отправку email |
| `EMAIL_FROM` | `noreply@vela.com` | Адрес отправителя |

## 7. API

### Аутентификация

| Метод | Путь | Описание | Аутентификация |
|-------|------|---------|---------------|
| POST | `/api/v1/auth/register` | Регистрация нового пользователя | Нет |
| POST | `/api/v1/auth/login` | Вход в систему | Нет |
| POST | `/api/v1/auth/refresh` | Обновление пары токенов | Нет |
| POST | `/api/v1/auth/logout` | Выход (отзыв всех refresh-токенов) | Bearer |
| POST | `/api/v1/auth/2fa/enable` | Включение 2FA | Bearer |
| POST | `/api/v1/auth/2fa/verify` | Проверка 2FA-кода | Bearer |
| POST | `/api/v1/auth/verify` | Валидация access-токена | Нет |
| GET | `/api/v1/auth/federated/{provider}/auth` | Перенаправление на OAuth-провайдера | Нет |
| GET | `/api/v1/auth/federated/{provider}/callback` | Callback от OAuth-провайдера | Нет |

### Пользователи

| Метод | Путь | Описание | Аутентификация |
|-------|------|---------|---------------|
| GET | `/api/v1/users/me` | Получить профиль | Bearer |
| PATCH | `/api/v1/users/me` | Обновить профиль | Bearer |
| POST | `/api/v1/users/me/change-password` | Сменить пароль | Bearer |

### Health

| Метод | Путь | Описание |
|-------|------|---------|
| GET | `/api/health` | Проверка работоспособности |

### Документация

| Путь | Описание |
|------|---------|
| `/swagger` | Swagger UI |
| `/api/docs/openapi.yaml` | OpenAPI 3.0 спецификация |

## 8. Тестирование

```bash
# Модульные тесты
go test -v -race -count=1 ./internal/domain/...
go test -v -race -count=1 ./internal/infrastructure/crypto/...

# Все тесты
make test

# Интеграционные тесты (требуют PostgreSQL и Redis)
go test -v -tags=integration ./tests/

# Нагрузочное тестирование
go test -v -run TestLoad ./tests/
```

## 9. Миграции базы данных

```
migrations/
├── 001_initial_schema.up.sql     # Users, roles, permissions, refresh_tokens, login_attempts
└── 002_federated_identities.sql  # Federated identities
```

Применение вручную:
```bash
make migrate-up   # psql -f migrations/001_initial_schema.up.sql
```

## 10. Разработка

### Makefile

```bash
make build       # Сборка бинарного файла
make run         # Запуск сервиса
make test        # Запуск тестов
make tidy        # go mod tidy
make vet         # go vet
make fmt         # go fmt
make lint        # полная проверка кода
make migrate-up  # применение миграций
```

### Доменные события

Сервис генерирует 6 типов доменных событий, которые могут быть опубликованы в брокер сообщений для асинхронной обработки другими сервисами:

| Событие | Триггер | Payload |
|---------|---------|---------|
| `UserRegistered` | Успешная регистрация | userID, email, occurredAt |
| `UserLoggedIn` | Успешный вход | userID, ipAddress, occurredAt |
| `PasswordChanged` | Смена пароля | userID, occurredAt |
| `AccountLocked` | 5+ неудачных попыток входа | userID, email, reason, occurredAt |
| `FederatedAccountLinked` | Привязка OAuth-аккаунта | userID, provider, providerID, email, occurredAt |
| `FederatedAccountUnlinked` | Отвязка OAuth-аккаунта | userID, provider, occurredAt |

### Обработка ошибок

Все доменные ошибки наследуются от базового `DomainError` (16 типов): `UserAlreadyExistsError`, `InvalidCredentialsError`, `AccountLockedError`, `TokenExpiredError`, `TokenRevokedError`, `Invalid2FACodeError`, `OAuthStateMismatchError` и другие. Каждая ошибка имеет код и сообщение.

### Rate Limiting

Алгоритм на основе Redis: при неудачном входе увеличивается счётчик для email. При достижении 5 неудачных попыток в течение 15 минут — блокировка с генерацией события `AccountLockedEvent`.
