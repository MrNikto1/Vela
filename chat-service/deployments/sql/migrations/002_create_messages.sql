-- Migration: 002_create_messages_table.sql
-- Таблица сообщений для PostgreSQL (минимальные метаданные)
-- Полноценное хранение сообщений осуществляется в Cassandra

CREATE TABLE IF NOT EXISTS message_index (
    id          UUID PRIMARY KEY,
    chat_id     UUID NOT NULL,
    sender_id   UUID NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    is_deleted  BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE INDEX IF NOT EXISTS idx_msg_index_chat ON message_index(chat_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_msg_index_sender ON message_index(sender_id, created_at DESC);