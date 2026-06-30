package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vela-platform/analytics-service/internal/domain/entities"
)

type UserActivityRepository struct {
	pool *pgxpool.Pool
}

func NewUserActivityRepository(pool *pgxpool.Pool) *UserActivityRepository {
	return &UserActivityRepository{pool: pool}
}

func (r *UserActivityRepository) Create(ctx context.Context, activity *entities.UserActivity) error {
	query := `INSERT INTO user_activities (id, user_id, event_type, description, ip, user_agent, session_id, meta, timestamp, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`

	_, err := r.pool.Exec(ctx, query,
		activity.ID, activity.UserID, activity.EventType, activity.Description,
		activity.IP, activity.UserAgent, activity.SessionID, activity.Meta,
		activity.Timestamp, activity.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create user activity: %w", err)
	}
	return nil
}

func (r *UserActivityRepository) GetByID(ctx context.Context, id string) (*entities.UserActivity, error) {
	query := `SELECT id, user_id, event_type, description, ip, user_agent, session_id, meta, timestamp, created_at
		FROM user_activities WHERE id = $1`

	row, err := r.pool.Query(ctx, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get activity by id: %w", err)
	}
	defer row.Close()

	activity, err := pgx.CollectOneRow(row, pgx.RowToStructByName[entities.UserActivity])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("activity not found: %s", id)
		}
		return nil, fmt.Errorf("failed to scan activity: %w", err)
	}

	return &activity, nil
}

func (r *UserActivityRepository) ListByUser(ctx context.Context, userID string, from, to time.Time, limit, offset int) ([]*entities.UserActivity, error) {
	query := `SELECT id, user_id, event_type, description, ip, user_agent, session_id, meta, timestamp, created_at
		FROM user_activities
		WHERE user_id = $1 AND timestamp >= $2 AND timestamp <= $3
		ORDER BY timestamp DESC LIMIT $4 OFFSET $5`

	rows, err := r.pool.Query(ctx, query, userID, from, to, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list activities by user: %w", err)
	}
	defer rows.Close()

	return pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[entities.UserActivity])
}

func (r *UserActivityRepository) ListRecent(ctx context.Context, limit, offset int) ([]*entities.UserActivity, error) {
	query := `SELECT id, user_id, event_type, description, ip, user_agent, session_id, meta, timestamp, created_at
		FROM user_activities
		ORDER BY timestamp DESC LIMIT $1 OFFSET $2`

	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list recent activities: %w", err)
	}
	defer rows.Close()

	return pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[entities.UserActivity])
}

func (r *UserActivityRepository) CountByUserAndType(ctx context.Context, userID string, eventType entities.EventType, from, to time.Time) (int64, error) {
	query := `SELECT COUNT(*) FROM user_activities
		WHERE user_id = $1 AND event_type = $2 AND timestamp >= $3 AND timestamp <= $4`

	var count int64
	err := r.pool.QueryRow(ctx, query, userID, eventType, from, to).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count user activities: %w", err)
	}
	return count, nil
}
