# Voice Video Service

## 1. Описание

Voice Video Service — микросервис голосовых и видеозвонков на платформе Vela. Обеспечивает полный цикл управления звонками: создание и завершение звонков, управление участниками, WebRTC-сигнализация, TURN-сервер для NAT-траversаl, возможность записи звонков, сквозное шифрование (E2EE) медиа-потоков, режим фокуса (фокусировка на активном говорящем) и поднятие руки.

**Зачем нужен:** Голосовые и видео-коммуникации требуют специализированной инфраструктуры: WebRTC для передачи медиа, TURN/STUN для обхода NAT, сигнализация для установки соединения. Выделенный сервис изолирует эту сложность от остальной платформы и предоставляет унифицированное API для клиентов.

## 2. Функциональные возможности

- **Управление звонками** — создание звонка, присоединение, выход, завершение.
- **Управление участниками** — список участников, включение/выключение аудио и видео, демонстрация экрана.
- **WebRTC сигнализация** — обмен SDP-офферами и ICE-кандидатами для установки P2P-соединения.
- **TURN-сервер** — выдача TURN-учётных данных для обхода NAT (в т.ч. авторизация через auth-service).
- **Режим фокуса** — фокусировка на активном говорящем (определяется по уровню звука).
- **Поднятие руки** — функция поднятия руки для запроса слова.
- **Запись звонков** — API для начала/остановки записи и получения статуса.
- **Сквозное шифрование (E2EE)** — обмен публичными ключами, шифрование сигнальных сообщений.
- **Доменные события** — генерация событий звонков (CallStarted, CallEnded, ParticipantJoined и т.д.).
- **Graceful Shutdown** — корректное завершение активных звонков при остановке сервиса.

## 3. Технологии

| Компонент | Технология |
|-----------|-----------|
| Язык | Go 1.25 |
| HTTP-роутер | chi v5 |
| База данных | PostgreSQL (pgx v5) |
| Кэш / сигнализация | Redis (go-redis v9) |
| WebRTC | Pion / WebRTC (собственный signaling service) |
| TURN | Собственный TURN service (выдача credentials) |
| E2EE | X25519 + AES-GCM (собственная реализация) |
| Аутентификация | Auth client (HTTP) |
| Тестирование | Стандартный testing + моки |

## 4. Архитектура

```
┌──────────────────────────────────────────────────┐
│                  Инфраструктура                    │
│  PostgreSQL · Redis · Auth Client                 │
│  WebRTC Signaling · TURN Service · E2E Crypto     │
├──────────────────────────────────────────────────┤
│                  Адаптеры                          │
│  HTTP Handlers · Auth Middleware · DTO            │
├──────────────────────────────────────────────────┤
│                  Приложение                        │
│  CreateCall · JoinCall · EndCall                  │
│  ToggleAudio · ToggleVideo · ScreenShare          │
│  StartRecording · Signaling · E2E Key Exchange   │
├──────────────────────────────────────────────────┤
│                  Домен                             │
│  Call · CallParticipant · CallRecording           │
│  PeerConnection · TURNCredential                  │
│  CallStarted · CallEnded · ...                    │
└──────────────────────────────────────────────────┘
```

### Структура проекта

```
internal/
├── domain/
│   ├── entities/           # Call, CallParticipant, CallRecording, PeerConnection,
│   │                       # TURNCredential, DeviceEvent
│   ├── errors/             # Доменные ошибки звонков
│   ├── events/             # CallStarted, CallEnded, ParticipantJoined и др.
│   ├── interfaces/         # CallRepository, ParticipantRepository и др.
│   └── services/           # Сервисные интерфейсы
├── infrastructure/
│   ├── cache/              # Redis Cache
│   ├── clients/auth/       # Auth client (верификация токенов)
│   ├── config/             # Конфигурация
│   ├── crypto/             # E2E шифрование (X25519 + AES-GCM)
│   ├── db/                 # PostgreSQL pool, UoW, репозитории
│   └── webrtc/             # SignalingService, TURNCredentialService
└── api/
    ├── handlers/           # CallHandler, HealthHandler
    ├── middleware/          # AuthMiddleware, ErrorHandler
    ├── requests/           # Запросы
    └── responses/          # Ответы
```

## 5. Установка и развёртывание

### Требования
- Go 1.25+
- PostgreSQL
- Redis
- TURN-сервер (например, coturn, для продакшна)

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
| `AUTH_SERVICE_URL` | `http://auth-service:8080` | URL auth-service |
| `TURN_SECRET` | — | Секрет для TURN credentials |
| `TURN_SERVERS` | — | Список TURN-серверов |
| `MAX_PARTICIPANTS` | `50` | Максимум участников звонка |

## 6. API

| Метод | Путь | Описание | Аутентификация |
|-------|------|---------|---------------|
| GET | `/api/health` | Проверка работоспособности | Нет |
| GET | `/api/v1/voice/active` | Активный звонок пользователя | Bearer |
| POST | `/api/v1/voice/call` | Создать звонок | Bearer |
| POST | `/api/v1/voice/call/{id}/join` | Присоединиться к звонку | Bearer |
| POST | `/api/v1/voice/call/{id}/leave` | Покинуть звонок | Bearer |
| POST | `/api/v1/voice/call/{id}/end` | Завершить звонок | Bearer |
| POST | `/api/v1/voice/call/{id}/audio/toggle` | Вкл/выкл микрофон | Bearer |
| POST | `/api/v1/voice/call/{id}/video/toggle` | Вкл/выкл камеру | Bearer |
| POST | `/api/v1/voice/call/{id}/screen/toggle` | Вкл/выкл демонстрацию экрана | Bearer |
| POST | `/api/v1/voice/call/{id}/focus/enable` | Включить режим фокуса | Bearer |
| POST | `/api/v1/voice/call/{id}/focus/disable` | Выключить режим фокуса | Bearer |
| POST | `/api/v1/voice/call/{id}/hand/raise` | Поднять руку | Bearer |
| POST | `/api/v1/voice/call/{id}/hand/lower` | Опустить руку | Bearer |
| GET | `/api/v1/voice/turn/credentials` | Получить TURN credentials | Bearer |
| POST | `/api/v1/voice/call/{id}/recording/start` | Начать запись | Bearer |
| POST | `/api/v1/voice/call/{id}/recording/stop` | Остановить запись | Bearer |
| POST | `/api/v1/voice/signal` | WebRTC сигнализация | Bearer |
| POST | `/api/v1/voice/e2e/keys/exchange` | Обмен E2E-ключами | Bearer |
| GET | `/api/v1/voice/e2e/keys/public/{userId}` | Получить публичный ключ | Bearer |
| POST | `/api/v1/voice/e2e/signal/encrypted` | Отправить зашифрованный сигнал | Bearer |

## 7. Тестирование

```bash
# Все тесты
go test -v -count=1 ./...

# Интеграционные тесты
go test -v -tags=integration ./tests/
```

## 8. Разработка

### Модель звонка

```go
type Call struct {
    ID              string
    RoomID          string
    InitiatorID     string
    Status          CallStatus       // active, ended, recording
    FocusMode       bool
    MaxParticipants int
    CreatedAt       time.Time
    EndedAt         *time.Time
    RecordingURL    *string
}
```

### Статусы звонка

- `active` — звонок активен
- `ended` — звонок завершён
- `recording` — идёт запись

### WebRTC Signaling Flow

1. Клиент A создаёт звонок (POST `/call`)
2. Клиент B присоединяется (POST `/call/{id}/join`)
3. Клиент A отправляет SDP offer (POST `/signal`)
4. Сервер ретранслирует offer клиенту B
5. Клиент B отвечает SDP answer
6. Сервер ретранслирует answer клиенту A
7. ICE candidates обмениваются аналогично
8. P2P-соединение установлено

### E2E Encryption

- **Обмен ключами:** X25519 Diffie-Hellman
- **Шифрование сигналов:** AES-GCM
- **Ключи:** Хранятся в Redis, TTL 24 часа
- **Ротация:** При каждом новом звонке генерируется новая пара ключей

### TURN-credentials

Credentials генерируются на основе HMAC-SHA1 с временной меткой (ttl). Это позволяет клиентам подключаться к TURN-серверу без хранения постоянных паролей. Используется механизм временных учётных записей (timestamp-based TURN credentials).
