# Vela

Микросервисная система на Go, разработанная как дипломный проект. Включает сервис аутентификации с JWT, сервис коммуникации (чаты) на WebSocket, сервис голосовой/видеосвязи и ряд вспомогательных сервисов. Код построен на **Clean Architecture**: бизнес-логика полностью отделена от базы данных. Проект полностью упакован в Docker.

## Технологический стек

- **Язык**: Go (93.7%), TypeScript (веб-клиент аутентификации), Shell, Makefile, Dockerfile
- **Базы данных**: PostgreSQL (отдельная база на каждый сервис)
- **Кэш**: Redis
- **Очередь сообщений**: RabbitMQ
- **API Gateway**: собственный реверс-прокси с маршрутизацией, JWT-проверкой, rate limiting и CORS
- **Мониторинг**: Prometheus + Grafana + Node Exporter
- **Контейнеризация**: Docker / Docker Compose
- **Лицензия**: GPL-3.0

## Архитектура

Система состоит из независимых сервисов, каждый со своей базой данных и собственным Dockerfile. Внутри каждого сервиса применяется Clean Architecture (домен → приложение → инфраструктура → представление), что позволяет тестировать бизнес-логику в изоляции от PostgreSQL/Redis/HTTP-слоя.

| Сервис | Назначение | Порт (host) |
|---|---|---|
| `api-gateway` | Единая точка входа: маршрутизация к сервисам, JWT-проверка, rate limiting, CORS | `8080` |
| `auth-service` | Регистрация, вход, JWT access/refresh токены, email-уведомления | `8081` |
| `chat-service` | Чаты и обмен сообщениями в реальном времени (HTTP + WebSocket) | `8082` (HTTP), `8083` (WS) |
| `user-profile-service` | Профили пользователей | `8020` |
| `voice-video-service` | Голосовая и видеосвязь (TURN-сервер) | `8030` |
| `notification-service` | Уведомления пользователей | `8040` |
| `analytics-service` | Сбор и обработка аналитики | `8050` |
| `config-service` | Централизованная конфигурация сервисов | `8090` |
| `auth-web` | Веб-клиент для аутентификации (TypeScript) | — |

Инфраструктурные компоненты:

| Компонент | Назначение | Порт (host) |
|---|---|---|
| `postgres` | Реляционное хранилище (отдельные БД на сервис) | `5432` |
| `redis` | Кэш, сессии, rate limiting | `6379` |
| `prometheus` | Сбор метрик | `9090` |
| `grafana` | Дашборды и визуализация метрик | `3030` |
| `node-exporter` | Системные метрики хоста | `9100` |

Все сервисы, кроме `auth-service` и `analytics-service`, зависят от `auth-service` для проверки JWT-токенов. `api-gateway` является единственной точкой входа для внешних клиентов и маршрутизирует запросы к внутренним сервисам по их адресам в Docker-сети.

## Структура репозитория

```
Vela/
├── analytics-service/        # Сервис аналитики
├── api-gateway/               # API Gateway
├── auth-service/               # Сервис аутентификации (JWT)
├── auth-web/                   # Веб-клиент аутентификации (TypeScript)
├── chat-service/                # Сервис чатов (HTTP + WebSocket)
├── config-service/              # Сервис конфигурации
├── notification-service/        # Сервис уведомлений
├── user-profile-service/        # Сервис профилей пользователей
├── voice-video-service/         # Сервис голосовой/видеосвязи
├── deploy/                      # Файлы для развёртывания (init-db.sql, конфиги мониторинга)
├── docs/                        # Документация
├── pkg/                         # Общие пакеты Go
├── tests/                       # Тесты
├── docker-compose.yaml          # Docker Compose для всех сервисов
├── docker-compose-infra.yaml    # Docker Compose только для инфраструктуры
├── Makefile                     # Команды для сборки/запуска
└── start.sh                     # Скрипт быстрого запуска
```

## Быстрый старт

### Требования

- Docker и Docker Compose
- Go (для локальной разработки вне контейнеров)
- Make (опционально, для использования команд из `Makefile`)

### Запуск всей системы

```bash
git clone https://github.com/MrNikto1/Vela.git
cd Vela
docker compose up --build
```

Либо через скрипт:

```bash
./start.sh
```

После запуска система будет доступна по адресам:

- API Gateway: `http://localhost:8080`
- Auth Service: `http://localhost:8081`
- Chat Service (HTTP): `http://localhost:8082`
- Chat Service (WebSocket): `ws://localhost:8083`
- User Profile Service: `http://localhost:8020`
- Voice/Video Service: `http://localhost:8030`
- Notification Service: `http://localhost:8040`
- Analytics Service: `http://localhost:8050`
- Config Service: `http://localhost:8090`
- Grafana: `http://localhost:3030` (логин/пароль по умолчанию: `admin` / `admin`)
- Prometheus: `http://localhost:9090`

### Запуск только инфраструктуры

Если нужно поднять только PostgreSQL, Redis и мониторинг (например, для локальной разработки сервисов вне Docker):

```bash
docker compose -f docker-compose-infra.yaml up
```

### Использование Makefile

В репозитории есть `Makefile` с готовыми командами для сборки и запуска проекта — см. содержимое файла для полного списка доступных целей.

## Конфигурация

Каждый сервис настраивается через переменные окружения (заданы по умолчанию в `docker-compose.yaml` для локального запуска). Ключевые переменные:

**auth-service**
- `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME` — подключение к PostgreSQL
- `JWT_SECRET`, `JWT_ISSUER`, `JWT_AUDIENCE` — параметры JWT
- `JWT_ACCESS_EXPIRATION_MIN` (по умолчанию 15 мин), `JWT_REFRESH_EXPIRATION_DAYS` (по умолчанию 7 дней)
- `REDIS_ADDRESS`, `REDIS_PASSWORD`, `REDIS_DB`
- `EMAIL_USE_MOCK` — использовать заглушку вместо реальной отправки email

**chat-service**
- `HTTP_PORT`, `WS_PORT` — порты HTTP и WebSocket
- `PG_DSN`, `PG_MAX_CONNECTIONS` — подключение к PostgreSQL
- `AUTH_SERVICE_URL` — адрес сервиса аутентификации для валидации токенов

**api-gateway**
- `SERVICE_AUTH`, `SERVICE_USER_PROFILE`, `SERVICE_VOICE_VIDEO`, `SERVICE_NOTIFICATION`, `SERVICE_CHAT`, `SERVICE_ANALYTICS`, `SERVICE_CONFIG` — адреса внутренних сервисов
- `ALLOWED_ORIGINS` — список разрешённых источников для CORS
- `RATE_LIMIT_REQUESTS`, `RATE_LIMIT_BURST` — ограничение частоты запросов

> ⚠️ Значения вроде `JWT_SECRET=your-secret-key-change-in-production` и пароли по умолчанию (`postgres`, `admin`) предназначены **только для локальной разработки**. Перед промышленным развёртыванием обязательно замените все секреты и пароли.

## Мониторинг

Система предоставляет готовые дашборды Grafana (`deploy/monitoring/grafana/dashboards`) и конфигурацию Prometheus (`deploy/monitoring/prometheus/prometheus.yml`) для отслеживания состояния всех сервисов в реальном времени.

## Тестирование

Тесты находятся в директории `tests/`, а также в виде модульных тестов внутри каждого сервиса. Запуск тестов осуществляется стандартными командами Go:

```bash
go test ./...
```

## Лицензия

Проект распространяется под лицензией [GPL-3.0](LICENSE).
