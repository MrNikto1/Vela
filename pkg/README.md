# Pkg (Shared Packages)

## 1. Описание

`pkg` — общая библиотека Go-пакетов, используемая всеми микросервисами платформы Vela. Содержит HTTP-клиент с circuit breaker и retry, клиенты для взаимодействия с API других сервисов (auth, chat, user-profile), а также универсальный модуль конфигурации (загрузка из файлов YAML/JSON, переменных окружения и in-memory map).

**Зачем нужен:** Без общей библиотеки каждый микросервис дублировал бы код для HTTP-вызовов, обработки ошибок, конфигурации и клиентов к другим сервисам. `pkg` централизует эти cross-cutting concerns, обеспечивая единообразие и снижая дублирование.

## 2. Состав пакетов

### `pkg/client` — HTTP-клиент

Универсальный HTTP-клиент для межсервисного взаимодействия с поддержкой:

- **Circuit Breaker** — защита от каскадных отказов (реализация на основе счётчика ошибок с порогом и timeout для восстановления).
- **Retry** — автоматические повторные попытки при временных ошибках (с экспоненциальной задержкой).
- **Timeout** — настраиваемый таймаут запроса.
- **Max retries** — ограничение количества повторных попыток.

**ServiceClient** — основной тип для создания HTTP-клиента:

```go
client := client.NewServiceClient(
    "http://auth-service:8080",
    client.WithTimeout(5*time.Second),
    client.WithMaxRetries(3),
)
```

### `pkg/api` — Клиенты микросервисов

Готовые клиенты для взаимодействия с основными сервисами платформы:

| Пакет | Клиент | Методы |
|-------|--------|--------|
| `api/auth` | `AuthServiceClient` | `Register`, `Login`, `RefreshToken`, `VerifyToken`, `ChangePassword` |
| `api/chat` | `ChatServiceClient` | `CreateChat`, `SendMessage`, `GetHistory`, `GetChatInfo` |
| `api/userprofile` | `UserProfileClient` | `GetProfile`, `UpdateProfile`, `GetUserByID`, `GetUserByEmail` |

### `pkg/config` — Конфигурация

Модуль для загрузки и хранения конфигурации приложения:

- **Provider** — интерфейс источника конфигурации:
  - `MapProvider` — in-memory map
  - `FileProvider` — YAML/JSON файл
  - `EnvProvider` — переменные окружения
- **Store** — thread-safe in-memory хранилище конфигурации с поддержкой:
  - Подписки на изменения (`Watch`)
  - Блокировки на чтение/запись (`sync.RWMutex`)
- **Decode** — декодирование YAML/JSON в Go-структуры через reflection с поддержкой тегов и вложенных структур.

## 3. Технологии

| Компонент | Технология |
|-----------|-----------|
| Язык | Go 1.23 |
| Парсинг YAML | gopkg.in/yaml.v3 |
| Тестирование | Стандартный testing + stress test |

## 4. Установка

```bash
# Подключение через go.mod (в каждом сервисе)
require github.com/vela-platform/pkg v0.0.0
replace github.com/vela-platform/pkg => ../pkg
```

## 5. Использование

### HTTP-клиент

```go
import "github.com/vela-platform/pkg/client"

svc := client.NewServiceClient(
    "http://auth-service:8080",
    client.WithTimeout(10*time.Second),
    client.WithMaxRetries(3),
)

resp, err := svc.Get(ctx, "/api/v1/auth/verify", nil)
```

### Circuit Breaker

```go
// Встроен в ServiceClient
// Автоматически размыкает цепь после 5 последовательных ошибок
// Закрывает цепь через 30 секунд (настраивается)
```

### Auth Client

```go
import "github.com/vela-platform/pkg/api/auth"

authClient := auth.NewAuthServiceClient(client)
tokens, err := authClient.Login(ctx, "email@example.com", "password")
```

### Config

```go
import "github.com/vela-platform/pkg/config"

// Загрузка из YAML файла
provider := config.NewFileProvider("config.yaml")
store := config.NewStore(provider)
var cfg MyConfig
store.Get("key", &cfg)

// Переменные окружения
envProvider := config.NewEnvProvider()
envProvider.Bind("SERVER_PORT", &port)
```

## 6. Структура

```
pkg/
├── api/
│   ├── auth/client.go           # AuthServiceClient
│   ├── chat/client.go           # ChatServiceClient
│   └── userprofile/client.go    # UserProfileClient
├── client/
│   ├── client.go                # ServiceClient (основной тип)
│   ├── circuit_breaker.go       # Circuit Breaker
│   ├── retry.go                 # Exponential backoff retry
│   └── circuit_breaker_test.go  # Тесты
└── config/
    ├── provider.go              # Provider + Map/File/Env providers
    ├── store.go                 # Thread-safe config store
    ├── decode.go                # YAML/JSON decoding
    ├── config_test.go           # Тесты
    └── stress_test.go           # Нагрузочные тесты
```

## 7. Тестирование

```bash
# Все тесты
go test -v -count=1 ./...

# Нагрузочные тесты (config store)
go test -v -run TestStress ./config/
```
