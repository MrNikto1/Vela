CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Analytics Events (raw events ingested from other services)
CREATE TABLE IF NOT EXISTS analytics_events (
    id UUID PRIMARY KEY,
    type VARCHAR(50) NOT NULL,
    user_id UUID NOT NULL,
    channel_id UUID,
    group_id UUID,
    meta JSONB DEFAULT '{}',
    timestamp TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_analytics_events_type ON analytics_events(type);
CREATE INDEX idx_analytics_events_user_id ON analytics_events(user_id);
CREATE INDEX idx_analytics_events_channel_id ON analytics_events(channel_id);
CREATE INDEX idx_analytics_events_timestamp ON analytics_events(timestamp DESC);
CREATE INDEX idx_analytics_events_type_timestamp ON analytics_events(type, timestamp DESC);

-- User Activities (human-readable activity feed)
CREATE TABLE IF NOT EXISTS user_activities (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    event_type VARCHAR(50) NOT NULL,
    description TEXT,
    ip VARCHAR(45),
    user_agent TEXT,
    session_id VARCHAR(255),
    meta JSONB DEFAULT '{}',
    timestamp TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_user_activities_user_id ON user_activities(user_id);
CREATE INDEX idx_user_activities_timestamp ON user_activities(timestamp DESC);
CREATE INDEX idx_user_activities_user_type ON user_activities(user_id, event_type);

-- Channel Daily Activities
CREATE TABLE IF NOT EXISTS channel_daily_activities (
    id UUID PRIMARY KEY,
    channel_id UUID NOT NULL,
    date DATE NOT NULL,
    messages_count BIGINT NOT NULL DEFAULT 0,
    calls_count BIGINT NOT NULL DEFAULT 0,
    calls_duration BIGINT NOT NULL DEFAULT 0,
    files_count BIGINT NOT NULL DEFAULT 0,
    reactions_count BIGINT NOT NULL DEFAULT 0,
    active_users BIGINT NOT NULL DEFAULT 0,
    new_members BIGINT NOT NULL DEFAULT 0,
    left_members BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(channel_id, date)
);

CREATE INDEX idx_channel_daily_date ON channel_daily_activities(date);
CREATE INDEX idx_channel_daily_channel_date ON channel_daily_activities(channel_id, date);

-- User Daily Metrics
CREATE TABLE IF NOT EXISTS user_daily_metrics (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    date DATE NOT NULL,
    messages_sent BIGINT NOT NULL DEFAULT 0,
    calls_made BIGINT NOT NULL DEFAULT 0,
    calls_duration BIGINT NOT NULL DEFAULT 0,
    files_uploaded BIGINT NOT NULL DEFAULT 0,
    reactions_added BIGINT NOT NULL DEFAULT 0,
    voice_messages_sent BIGINT NOT NULL DEFAULT 0,
    channels_joined BIGINT NOT NULL DEFAULT 0,
    channels_left BIGINT NOT NULL DEFAULT 0,
    active_minutes BIGINT NOT NULL DEFAULT 0,
    last_activity_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(user_id, date)
);

CREATE INDEX idx_user_daily_metrics_date ON user_daily_metrics(date);
CREATE INDEX idx_user_daily_metrics_user_date ON user_daily_metrics(user_id, date);

-- Platform Daily Metrics
CREATE TABLE IF NOT EXISTS platform_daily_metrics (
    id UUID PRIMARY KEY,
    date DATE NOT NULL UNIQUE,
    daily_active_users BIGINT NOT NULL DEFAULT 0,
    total_messages BIGINT NOT NULL DEFAULT 0,
    total_calls BIGINT NOT NULL DEFAULT 0,
    total_calls_duration BIGINT NOT NULL DEFAULT 0,
    total_files BIGINT NOT NULL DEFAULT 0,
    total_reactions BIGINT NOT NULL DEFAULT 0,
    total_voice_messages BIGINT NOT NULL DEFAULT 0,
    total_users BIGINT NOT NULL DEFAULT 0,
    new_users BIGINT NOT NULL DEFAULT 0,
    active_channels BIGINT NOT NULL DEFAULT 0,
    messages_per_user DOUBLE PRECISION DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_platform_daily_date ON platform_daily_metrics(date DESC);

-- Platform Weekly Metrics
CREATE TABLE IF NOT EXISTS platform_weekly_metrics (
    id UUID PRIMARY KEY,
    week_start DATE NOT NULL UNIQUE,
    week_end DATE NOT NULL,
    weekly_active_users BIGINT NOT NULL DEFAULT 0,
    total_messages BIGINT NOT NULL DEFAULT 0,
    total_calls BIGINT NOT NULL DEFAULT 0,
    total_calls_duration BIGINT NOT NULL DEFAULT 0,
    total_files BIGINT NOT NULL DEFAULT 0,
    new_users BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_platform_weekly_start ON platform_weekly_metrics(week_start DESC);

-- Platform Monthly Metrics
CREATE TABLE IF NOT EXISTS platform_monthly_metrics (
    id UUID PRIMARY KEY,
    month_start DATE NOT NULL UNIQUE,
    month_end DATE NOT NULL,
    monthly_active_users BIGINT NOT NULL DEFAULT 0,
    total_messages BIGINT NOT NULL DEFAULT 0,
    total_calls BIGINT NOT NULL DEFAULT 0,
    total_calls_duration BIGINT NOT NULL DEFAULT 0,
    total_files BIGINT NOT NULL DEFAULT 0,
    new_users BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_platform_monthly_start ON platform_monthly_metrics(month_start DESC);

-- Admin Reports
CREATE TABLE IF NOT EXISTS admin_reports (
    id UUID PRIMARY KEY,
    type VARCHAR(50) NOT NULL,
    period VARCHAR(20) NOT NULL,
    date_from DATE NOT NULL,
    date_to DATE NOT NULL,
    generated_by VARCHAR(255),
    data JSONB DEFAULT '{}',
    total_rows BIGINT DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_admin_reports_type ON admin_reports(type);
CREATE INDEX idx_admin_reports_created ON admin_reports(created_at DESC);
