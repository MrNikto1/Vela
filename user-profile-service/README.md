# User Profile Service

## 1. Описание

User Profile Service — микросервис управления профилями пользователей, друзьями и настройками приватности платформы Vela. Хранит и предоставляет данные профиля (аватар, био, статус онлайн, тема оформления, язык, часовой пояс), управляет списком друзей (заявки, принятие, удаление, блокировка) и настройками приватности (видимость онлайн-статуса, отображение в поиске и т.д.).

**Зачем нужен:** Отделение функциональности профилей от auth-service позволяет независимо масштабировать операции чтения/записи данных профилей (которые происходят значительно чаще, чем аутентификация) и избежать блокировок на таблице пользователей в auth-service.

## 2. Функциональные возможности

- **Профиль пользователя** — получение, обновление (displayName, bio, language, timezone, theme, avatar), смена онлайн-статуса (online, offline, idle, dnd).
- **Поиск пользователей** — поиск по имени/username с пагинацией (limit/offset).
- **Друзья** — отправка заявки, принятие/отклонение, удаление из друзей, список друзей, список входящих заявок.
- **Приватность** — настройка видимости онлайн-статуса, времени последнего посещения, разрешение заявок в друзья, видимость в поиске.
- **Доменные события** — генерация событий `ProfileUpdated` (старый + новый профиль) и `StatusChanged` (старый + новый статус) для интеграции с другими сервисами.

## 3. Технологии

| Компонент | Технология |
|-----------|-----------|
| Язык | Go 1.25 |
| HTTP-роутер | chi v5 |
| База данных | PostgreSQL (pgx v5) |
| Кэш | Redis (go-redis v8) |
| Аутентификация | JWT (через auth-middleware) |
| Тестирование | Стандартный testing + моки |

## 4. Архитектура

```
┌─────────────────────────────────────────────┐
│               Инфраструктура                  │
│  PostgreSQL · Redis · Kэш профилей           │
├─────────────────────────────────────────────┤
│               Адаптеры                        │
│  ProfileHandler · FriendHandler              │
│  PrivacyHandler · Middleware · DTO           │
├─────────────────────────────────────────────┤
│               Приложение                       │
│  GetProfile · UpdateProfile · Search         │
│  AddFriend · AcceptFriend · RemoveFriend     │
│  UpdatePrivacy                               │
├─────────────────────────────────────────────┤
│               Домен                           │
│  UserProfile · Friend · PrivacySettings      │
│  ProfileUpdated · StatusChanged              │
└─────────────────────────────────────────────┘
```

### Структура проекта

```
internal/
├── domain/
│   ├── entities/           # UserProfile, Friend, PrivacySettings, DomainEvent
│   ├── errors/             # Доменные ошибки
│   ├── events/             # ProfileUpdated, StatusChanged
│   └── interfaces/         # UserProfileRepository, FriendRepository, PrivacySettingsRepository
├── infrastructure/
│   ├── cache/              # Redis Cache
│   ├── config/             # Конфигурация
│   └── db/                 # PostgreSQL pool, Unit of Work, репозитории
└── api/
    ├── handlers/           # ProfileHandler, FriendHandler, PrivacyHandler, HealthHandler
    ├── middleware/          # AuthMiddleware, ErrorHandler
    ├── requests/           # UpdateProfileRequest, FriendRequest, UpdatePrivacyRequest
    └── responses/          # ProfileDTO, FriendDTO, PrivacySettingsDTO
```

## 5. Установка и развёртывание

### Требования
- Go 1.25+
- PostgreSQL
- Redis (для кэширования профилей)

### Локальный запуск

```bash
# Зависимости
go mod tidy

# Запуск
go run ./cmd/server
```

### Переменные окружения

| Переменная | По умолчанию | Описание |
|-----------|-------------|---------|
| `SERVER_PORT` | `8080` | Порт HTTP-сервера |
| `DATABASE_URL` | `postgresql://user:pass@localhost:5432/profiles` | URL подключения к PostgreSQL |
| `REDIS_ADDRESS` | `localhost:6379` | Адрес Redis |
| `REDIS_PASSWORD` | — | Пароль Redis |
| `AUTH_SERVICE_URL` | `http://localhost:8080` | URL auth-service для верификации токенов |

## 6. API

### Профиль

| Метод | Путь | Описание | Аутентификация |
|-------|------|---------|---------------|
| GET | `/api/v1/users/me` | Получить свой профиль | Bearer |
| PATCH | `/api/v1/users/me` | Обновить свой профиль | Bearer |
| POST | `/api/v1/users/me/avatar` | Загрузить аватар | Bearer |
| POST | `/api/v1/users/me/status` | Сменить онлайн-статус | Bearer |
| PUT | `/api/v1/users/me/settings` | Обновить настройки профиля | Bearer |
| GET | `/api/v1/users/search` | Поиск пользователей (q, limit, offset) | Bearer |
| GET | `/api/v1/users/{id}` | Получить профиль пользователя по ID | Bearer |

### Друзья

| Метод | Путь | Описание | Аутентификация |
|-------|------|---------|---------------|
| GET | `/api/v1/users/friends` | Список друзей | Bearer |
| POST | `/api/v1/users/friends` | Отправить заявку в друзья | Bearer |
| GET | `/api/v1/users/friends/requests` | Входящие заявки | Bearer |
| PATCH | `/api/v1/users/friends/{friendId}` | Принять/отклонить заявку | Bearer |
| DELETE | `/api/v1/users/friends/{friendId}` | Удалить из друзей | Bearer |

### Приватность

| Метод | Путь | Описание | Аутентификация |
|-------|------|---------|---------------|
| GET | `/api/v1/users/privacy` | Получить настройки приватности | Bearer |
| PUT | `/api/v1/users/privacy` | Обновить настройки приватности | Bearer |

### Health

| Метод | Путь | Описание |
|-------|------|---------|
| GET | `/api/health` | Проверка работоспособности |

## 7. Тестирование

```bash
# Модульные тесты
go test -v -race -count=1 ./internal/domain/...

# Все тесты
go test -v -race -count=1 ./...

# Интеграционные тесты
go test -v -tags=integration ./tests/
```

## 8. Разработка

### Сущности домена

- **UserProfile** — идентификатор, username, displayName, bio, avatar, language, timezone, theme, onlineStatus, lastSeenAt.
- **Friend** — userID, friendID, status (pending/accepted/blocked), временные метки.
- **PrivacySettings** — userID, флаги: showOnlineStatus, showLastSeen, allowFriendRequests, showInSearch.

### Доменные события

| Событие | Триггер | Payload |
|---------|---------|---------|
| `ProfileUpdated` | Обновление профиля | userID, oldProfile, newProfile |
| `StatusChanged` | Смена онлайн-статуса | userID, oldStatus, newStatus |

### Статусы пользователя

- `online` — в сети
- `offline` — не в сети
- `idle` — отошёл (не активен)
- `dnd` — не беспокоить (Do Not Disturb)

### Статусы дружбы

- `pending` — заявка отправлена, ожидает подтверждения
- `accepted` — дружба подтверждена
- `blocked` — пользователь заблокирован
