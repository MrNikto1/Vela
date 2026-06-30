-- Migration: 005_create_voice_attachments.sql
-- Добавляет поддержку голосовых сообщений и расширенных метаданных вложений

ALTER TABLE media_attachments
ADD COLUMN IF NOT EXISTS attachment_type TEXT NOT NULL DEFAULT 'file',
ADD COLUMN IF NOT EXISTS width INT DEFAULT 0,
ADD COLUMN IF NOT EXISTS height INT DEFAULT 0,
ADD COLUMN IF NOT EXISTS duration_ms INT DEFAULT 0,
ADD COLUMN IF NOT EXISTS audio_codec TEXT DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_media_type ON media_attachments(attachment_type);
