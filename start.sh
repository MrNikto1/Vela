#!/bin/bash
set -e

# Цвета для логов
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

LOG_DIR="./logs"
mkdir -p "$LOG_DIR"

PIDS=()

log()  { echo -e "${CYAN}[$(date +%T)]${NC} $1"; }
ok()   { echo -e "${GREEN}[$(date +%T)] ✓ $1${NC}"; }
err()  { echo -e "${RED}[$(date +%T)] ✗ $1${NC}"; }
warn() { echo -e "${YELLOW}[$(date +%T)] ⚠ $1${NC}"; }

# Функция запуска сервиса
# Аргументы: <name> <port> <dir> <cmd...>
start_service() {
  local name="$1"
  local port="$2"
  local dir="$3"
  shift 3
  local cmd=("$@")

  log "Запускаю $name (порт $port)..."

  (cd "$dir" && "${cmd[@]}" > "../$LOG_DIR/${name}.log" 2>&1) &
  local pid=$!
  PIDS+=("$pid")

  # Ждём, пока порт откроется (таймаут 30 сек)
  local attempts=0
  while ! nc -z localhost "$port" 2>/dev/null; do
    sleep 0.5
    attempts=$((attempts + 1))
    if [ $attempts -ge 60 ]; then
      err "$name не поднялся за 30 секунд. Смотри $LOG_DIR/${name}.log"
      stop_all
      exit 1
    fi
    # Проверяем, не упал ли процесс
    if ! kill -0 "$pid" 2>/dev/null; then
      err "$name завершился с ошибкой. Смотри $LOG_DIR/${name}.log"
      stop_all
      exit 1
    fi
  done

  ok "$name готов (PID $pid)"
}

# Остановка всех сервисов
stop_all() {
  warn "Останавливаю все сервисы..."
  for pid in "${PIDS[@]}"; do
    kill "$pid" 2>/dev/null && echo "  Остановлен PID $pid"
  done
}

# Перехватываем Ctrl+C и завершение скрипта
trap stop_all EXIT INT TERM

# ── Запуск сервисов по порядку ──────────────────────────────────────────────

start_service "auth-service" 8081 "auth-service" \
  go run ./cmd/server/ \
    -port=8081 \
    -db="host=localhost port=5432 user=postgres password=postgres dbname=vela_auth sslmode=disable" \
    -redis="localhost:6379"

start_service "user-profile-service" 8020 "user-profile-service" \
  go run ./cmd/server/

start_service "chat-service" 8082 "chat-service" \
  env HTTP_PORT=8082 WS_PORT=8083 AUTH_SERVICE_URL=http://localhost:8081 go run ./cmd/api/

start_service "voice-video-service" 8030 "voice-video-service" \
  go run ./cmd/server/

start_service "notification-service" 8040 "notification-service" \
  go run ./cmd/server/

start_service "analytics-service" 8050 "analytics-service" \
  env SERVER_PORT=8050 go run ./cmd/server/

start_service "config-service" 8090 "config-service" \
  go run ./cmd/server/

# api-gateway запускаем последним — передаём адреса всех сервисов
start_service "api-gateway" 8080 "api-gateway" \
  env \
    SERVICE_AUTH=http://localhost:8081 \
    SERVICE_USER_PROFILE=http://localhost:8020 \
    SERVICE_CHAT=http://localhost:8082 \
    SERVICE_VOICE_VIDEO=http://localhost:8030 \
    SERVICE_NOTIFICATION=http://localhost:8040 \
    SERVICE_ANALYTICS=http://localhost:8050 \
    AUTH_SERVICE_URL=http://localhost:8081 \
    ALLOWED_ORIGINS=http://localhost:3000,http://localhost:5173 \
  go run ./cmd/server/

# ────────────────────────────────────────────────────────────────────────────

echo ""
ok "Все сервисы запущены!"
echo -e "  Логи: ${CYAN}$LOG_DIR/${NC}"
echo -e "  Остановить: ${YELLOW}Ctrl+C${NC}"
echo ""

echo ""
echo -e "${CYAN}══════════════════════════════════════════════${NC}"
echo -e "${CYAN}  Бэкенд запущен!${NC}"
echo -e "${CYAN}  API Gateway: http://localhost:8080${NC}"
echo -e "${CYAN}  Frontend:    cd ~/Project/vela-frontend && npm run dev${NC}"
echo -e "${CYAN}══════════════════════════════════════════════${NC}"
echo ""

# Держим скрипт живым, пока не нажмут Ctrl+C
wait