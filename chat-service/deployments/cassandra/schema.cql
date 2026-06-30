-- =============================================================================
-- Keyspace and tables for Cassandra / ScyllaDB
-- Chat message storage (write-heavy, time-series pattern)
-- =============================================================================

-- Create keyspace
CREATE KEYSPACE IF NOT EXISTS vela_chat
WITH replication = {
    'class': 'NetworkTopologyStrategy',
    'datacenter1': 3
}
AND durable_writes = true;

USE vela_chat;

-- =============================================================================
-- Messages table (primary query pattern: by chat_id, ordered by time)
-- =============================================================================
CREATE TABLE IF NOT EXISTS messages (
    chat_id         UUID,
    created_at      TIMESTAMP,
    message_id      UUID,
    sender_id       UUID,
    message_type    INT,
    content         TEXT,
    plain_hash      TEXT,
    media_url       TEXT,
    file_name       TEXT,
    file_size       BIGINT,
    mime_type       TEXT,
    duration_ms     INT,
    reply_to_id     UUID,
    is_edited       BOOLEAN,
    is_deleted      BOOLEAN,
    edited_at       TIMESTAMP,
    deleted_at      TIMESTAMP,
    PRIMARY KEY ((chat_id), created_at, message_id)
) WITH CLUSTERING ORDER BY (created_at DESC)
  AND compaction = {'class': 'TimeWindowCompactionStrategy', 'compaction_window_unit': 'DAYS', 'compaction_window_size': 1}
  AND gc_grace_seconds = 86400;

-- Secondary index for sender-based queries (use sparingly)
CREATE INDEX IF NOT EXISTS idx_messages_sender ON messages (sender_id);

-- Secondary index for message type queries
CREATE INDEX IF NOT EXISTS idx_messages_type ON messages (message_type);

-- =============================================================================
-- E2E encryption keys storage
-- =============================================================================
CREATE TABLE IF NOT EXISTS e2e_keys (
    chat_id       UUID,
    user_id       UUID,
    public_key    BLOB,
    private_key   BLOB,
    created_at    TIMESTAMP,
    rotated_at    TIMESTAMP,
    PRIMARY KEY ((chat_id), user_id)
);

-- =============================================================================
-- E2E key exchange log
-- =============================================================================
CREATE TABLE IF NOT EXISTS e2e_key_exchange (
    chat_id        UUID,
    sender_id      UUID,
    recipient_id   UUID,
    encrypted_key  BLOB,
    created_at     TIMESTAMP,
    PRIMARY KEY ((chat_id), created_at, sender_id, recipient_id)
) WITH CLUSTERING ORDER BY (created_at DESC);

-- =============================================================================
-- Session tracking for WebSocket connections
-- =============================================================================
CREATE TABLE IF NOT EXISTS ws_sessions (
    session_id     UUID PRIMARY KEY,
    user_id        UUID,
    connected_at   TIMESTAMP,
    last_active    TIMESTAMP,
    ip_address     TEXT,
    user_agent     TEXT
);

CREATE INDEX IF NOT EXISTS idx_sessions_user ON ws_sessions (user_id);