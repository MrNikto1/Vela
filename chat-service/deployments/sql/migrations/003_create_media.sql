-- Migration: 003_create_media_table.sql

CREATE TABLE IF NOT EXISTS media_attachments (
    id          UUID PRIMARY KEY,
    message_id  UUID NOT NULL,
    file_name   TEXT NOT NULL,
    file_size   BIGINT NOT NULL,
    mime_type   TEXT NOT NULL,
    url         TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_media_message ON media_attachments(message_id);