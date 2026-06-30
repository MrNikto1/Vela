-- Migration: 001_create_chats_table.sql
-- Создание таблицы чатов

CREATE TABLE IF NOT EXISTS chats (
    id          UUID PRIMARY KEY,
    name        TEXT,
    description TEXT,
    chat_type   SMALLINT NOT NULL DEFAULT 0,  -- 0: direct, 1: group, 2: channel
    avatar_url  TEXT,
    owner_id    UUID NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_chats_owner ON chats(owner_id);
CREATE INDEX IF NOT EXISTS idx_chats_updated ON chats(updated_at DESC);
CREATE INDEX IF NOT EXISTS idx_chats_deleted ON chats(deleted_at) WHERE deleted_at IS NULL;

-- Migration: 002_create_chat_members_table.sql
-- Создание таблицы участников чатов

CREATE TABLE IF NOT EXISTS chat_members (
    chat_id    UUID NOT NULL,
    user_id    UUID NOT NULL,
    role       SMALLINT NOT NULL DEFAULT 0,  -- 0: member, 1: admin, 2: owner, 3: muted, 4: banned
    joined_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    left_at    TIMESTAMPTZ,
    PRIMARY KEY (chat_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_chat_members_user ON chat_members(user_id);
CREATE INDEX IF NOT EXISTS idx_chat_members_active ON chat_members(chat_id, user_id) WHERE left_at IS NULL;

-- Migration: 003_alter_chats_add_members_count.sql
-- Добавление счётчика участников (опционально)

ALTER TABLE chats ADD COLUMN IF NOT EXISTS members_count INT NOT NULL DEFAULT 0;