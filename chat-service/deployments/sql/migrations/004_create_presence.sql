-- Migration: 004_create_presence_table.sql

CREATE TABLE IF NOT EXISTS user_presence_log (
    id          BIGSERIAL PRIMARY KEY,
    user_id     UUID NOT NULL,
    status      SMALLINT NOT NULL,  -- 0: offline, 1: online, 2: typing, 3: away
    changed_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_presence_user ON user_presence_log(user_id, changed_at DESC);