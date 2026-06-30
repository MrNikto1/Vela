package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vela-platform/analytics-service/internal/domain/entities"
)

type AnalyticsEventRepository struct {
	pool *pgxpool.Pool
}

func NewAnalyticsEventRepository(pool *pgxpool.Pool) *AnalyticsEventRepository {
	return &AnalyticsEventRepository{pool: pool}
}

func (r *AnalyticsEventRepository) Create(ctx context.Context, event *entities.AnalyticsEvent) error {
	query := `INSERT INTO analytics_events (id, type, user_id, channel_id, group_id, meta, timestamp, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	_, err := r.pool.Exec(ctx, query,
		event.ID, event.Type, event.UserID, event.ChannelID, event.GroupID, event.Meta, event.Timestamp, event.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create analytics event: %w", err)
	}
	return nil
}

func (r *AnalyticsEventRepository) GetByID(ctx context.Context, id string) (*entities.AnalyticsEvent, error) {
	query := `SELECT id, type, user_id, channel_id, group_id, meta, timestamp, created_at
		FROM analytics_events WHERE id = $1`

	row, err := r.pool.Query(ctx, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get event by id: %w", err)
	}
	defer row.Close()

	event, err := pgx.CollectOneRow(row, pgx.RowToStructByName[entities.AnalyticsEvent])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("event not found: %s", id)
		}
		return nil, fmt.Errorf("failed to scan event: %w", err)
	}

	return &event, nil
}

func (r *AnalyticsEventRepository) ListByType(ctx context.Context, eventType entities.EventType, from, to time.Time, limit, offset int) ([]*entities.AnalyticsEvent, error) {
	query := `SELECT id, type, user_id, channel_id, group_id, meta, timestamp, created_at
		FROM analytics_events
		WHERE type = $1 AND timestamp >= $2 AND timestamp <= $3
		ORDER BY timestamp DESC LIMIT $4 OFFSET $5`

	rows, err := r.pool.Query(ctx, query, eventType, from, to, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list events by type: %w", err)
	}
	defer rows.Close()

	return pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[entities.AnalyticsEvent])
}

func (r *AnalyticsEventRepository) ListByUser(ctx context.Context, userID string, from, to time.Time, limit, offset int) ([]*entities.AnalyticsEvent, error) {
	query := `SELECT id, type, user_id, channel_id, group_id, meta, timestamp, created_at
		FROM analytics_events
		WHERE user_id = $1 AND timestamp >= $2 AND timestamp <= $3
		ORDER BY timestamp DESC LIMIT $4 OFFSET $5`

	rows, err := r.pool.Query(ctx, query, userID, from, to, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list events by user: %w", err)
	}
	defer rows.Close()

	return pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[entities.AnalyticsEvent])
}

func (r *AnalyticsEventRepository) ListByChannel(ctx context.Context, channelID string, from, to time.Time, limit, offset int) ([]*entities.AnalyticsEvent, error) {
	query := `SELECT id, type, user_id, channel_id, group_id, meta, timestamp, created_at
		FROM analytics_events
		WHERE channel_id = $1 AND timestamp >= $2 AND timestamp <= $3
		ORDER BY timestamp DESC LIMIT $4 OFFSET $5`

	rows, err := r.pool.Query(ctx, query, channelID, from, to, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list events by channel: %w", err)
	}
	defer rows.Close()

	return pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[entities.AnalyticsEvent])
}

func (r *AnalyticsEventRepository) CountByType(ctx context.Context, eventType entities.EventType, from, to time.Time) (int64, error) {
	query := `SELECT COUNT(*) FROM analytics_events WHERE type = $1 AND timestamp >= $2 AND timestamp <= $3`

	var count int64
	err := r.pool.QueryRow(ctx, query, eventType, from, to).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count events by type: %w", err)
	}
	return count, nil
}

func (r *AnalyticsEventRepository) CountByUser(ctx context.Context, userID string, eventType entities.EventType, from, to time.Time) (int64, error) {
	query := `SELECT COUNT(*) FROM analytics_events WHERE user_id = $1 AND type = $2 AND timestamp >= $3 AND timestamp <= $4`

	var count int64
	err := r.pool.QueryRow(ctx, query, userID, eventType, from, to).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count events by user: %w", err)
	}
	return count, nil
}
