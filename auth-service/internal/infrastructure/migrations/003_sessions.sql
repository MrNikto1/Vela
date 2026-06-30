-- =============================================================================
-- ТАБЛИЦА СЕССИЙ ПОЛЬЗОВАТЕЛЕЙ
-- =============================================================================
-- Хранит информацию об активных сессиях пользователей для отслеживания
-- одновременных входов, управления устройствами и аудита безопасности.
--
-- ПОЛЯ:
--   id             - UUID первичный ключ
--   user_id        - идентификатор пользователя (FK → users.id)
--   device_id      - уникальный идентификатор устройства (fingerprint)
--   device_name    - человекочитаемое имя устройства (например, "iPhone 15")
--   device_type    - тип устройства: mobile, desktop, tablet, web
--   ip_address     - IP-адрес, с которого выполнен вход
--   user_agent     - строка User-Agent браузера/приложения
--   refresh_token  - хеш refresh-токена для привязки сессии
--   created_at     - время создания сессии (вход)
--   last_active_at - время последнего обращения (обновляется при каждом запросе)
--   expires_at     - время истечения сессии
--   is_active      - статус активности (true — активна, false — завершена)
--   revoked_at     - время отзыва сессии (принудительный выход)
--   revoked_reason - причина отзыва: logout, password_change, admin, expired
--
-- ИНДЕКСЫ:
--   idx_sessions_user_id       - поиск всех сессий пользователя
--   idx_sessions_last_active   - оптимизация запросов "последняя активность"
--   idx_sessions_device        - поиск по устройству
--   idx_sessions_active        - фильтрация активных/неактивных сессий
--   idx_sessions_user_device   - уникальность пары пользователь+устройство
-- =============================================================================

CREATE TABLE IF NOT EXISTS sessions (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    device_id       VARCHAR(255) NOT NULL,
    device_name     VARCHAR(255) NOT NULL DEFAULT '',
    device_type     VARCHAR(50) NOT NULL DEFAULT 'web',
    ip_address      VARCHAR(45) NOT NULL DEFAULT '',
    user_agent      TEXT NOT NULL DEFAULT '',
    refresh_token   TEXT NOT NULL DEFAULT '',
    created_at      TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    last_active_at  TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    expires_at      TIMESTAMP WITH TIME ZONE,
    is_active       BOOLEAN NOT NULL DEFAULT true,
    revoked_at      TIMESTAMP WITH TIME ZONE,
    revoked_reason  VARCHAR(50)
);

CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_last_active ON sessions(last_active_at DESC);
CREATE INDEX IF NOT EXISTS idx_sessions_device ON sessions(device_id);
CREATE INDEX IF NOT EXISTS idx_sessions_active ON sessions(is_active) WHERE is_active = true;
CREATE UNIQUE INDEX IF NOT EXISTS idx_sessions_user_device ON sessions(user_id, device_id) WHERE is_active = true;
