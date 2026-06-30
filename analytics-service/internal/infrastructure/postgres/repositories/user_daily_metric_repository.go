package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vela-platform/analytics-service/internal/domain/entities"
)

type UserDailyMetricRepository struct {
	pool *pgxpool.Pool
}

func NewUserDailyMetricRepository(pool *pgxpool.Pool) *UserDailyMetricRepository {
	return &UserDailyMetricRepository{pool: pool}
}

func (r *UserDailyMetricRepository) Create(ctx context.Context, metric *entities.UserDailyMetric) error {
	query := `INSERT INTO user_daily_metrics
		(id, user_id, date, messages_sent, calls_made, calls_duration, files_uploaded,
		 reactions_added, voice_messages_sent, channels_joined, channels_left, active_minutes,
		 last_activity_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`

	_, err := r.pool.Exec(ctx, query,
		metric.ID, metric.UserID, metric.Date,
		metric.MessagesSent, metric.CallsMade, metric.CallsDuration,
		metric.FilesUploaded, metric.ReactionsAdded, metric.VoiceMessagesSent,
		metric.ChannelsJoined, metric.ChannelsLeft, metric.ActiveMinutes,
		metric.LastActivityAt, metric.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create user daily metric: %w", err)
	}
	return nil
}

func (r *UserDailyMetricRepository) GetByUserAndDate(ctx context.Context, userID string, date time.Time) (*entities.UserDailyMetric, error) {
	query := `SELECT id, user_id, date, messages_sent, calls_made, calls_duration, files_uploaded,
		reactions_added, voice_messages_sent, channels_joined, channels_left, active_minutes,
		last_activity_at, created_at
		FROM user_daily_metrics WHERE user_id = $1 AND date = $2`

	row, err := r.pool.Query(ctx, query, userID, date)
	if err != nil {
		return nil, fmt.Errorf("failed to get user metric: %w", err)
	}
	defer row.Close()

	metric, err := pgx.CollectOneRow(row, pgx.RowToStructByName[entities.UserDailyMetric])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to scan user metric: %w", err)
	}

	return &metric, nil
}

func (r *UserDailyMetricRepository) Upsert(ctx context.Context, metric *entities.UserDailyMetric) error {
	query := `INSERT INTO user_daily_metrics
		(id, user_id, date, messages_sent, calls_made, calls_duration, files_uploaded,
		 reactions_added, voice_messages_sent, channels_joined, channels_left, active_minutes,
		 last_activity_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		ON CONFLICT (user_id, date) DO UPDATE SET
			messages_sent = EXCLUDED.messages_sent,
			calls_made = EXCLUDED.calls_made,
			calls_duration = EXCLUDED.calls_duration,
			files_uploaded = EXCLUDED.files_uploaded,
			reactions_added = EXCLUDED.reactions_added,
			voice_messages_sent = EXCLUDED.voice_messages_sent,
			channels_joined = EXCLUDED.channels_joined,
			channels_left = EXCLUDED.channels_left,
			active_minutes = EXCLUDED.active_minutes,
			last_activity_at = EXCLUDED.last_activity_at`

	_, err := r.pool.Exec(ctx, query,
		metric.ID, metric.UserID, metric.Date,
		metric.MessagesSent, metric.CallsMade, metric.CallsDuration,
		metric.FilesUploaded, metric.ReactionsAdded, metric.VoiceMessagesSent,
		metric.ChannelsJoined, metric.ChannelsLeft, metric.ActiveMinutes,
		metric.LastActivityAt, metric.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to upsert user daily metric: %w", err)
	}
	return nil
}

func (r *UserDailyMetricRepository) ListByUser(ctx context.Context, userID string, from, to time.Time) ([]*entities.UserDailyMetric, error) {
	query := `SELECT id, user_id, date, messages_sent, calls_made, calls_duration, files_uploaded,
		reactions_added, voice_messages_sent, channels_joined, channels_left, active_minutes,
		last_activity_at, created_at
		FROM user_daily_metrics
		WHERE user_id = $1 AND date >= $2 AND date <= $3
		ORDER BY date DESC`

	rows, err := r.pool.Query(ctx, query, userID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to list user metrics: %w", err)
	}
	defer rows.Close()

	return pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[entities.UserDailyMetric])
}

func (r *UserDailyMetricRepository) ListByDate(ctx context.Context, date time.Time) ([]*entities.UserDailyMetric, error) {
	query := `SELECT id, user_id, date, messages_sent, calls_made, calls_duration, files_uploaded,
		reactions_added, voice_messages_sent, channels_joined, channels_left, active_minutes,
		last_activity_at, created_at
		FROM user_daily_metrics WHERE date = $1`

	rows, err := r.pool.Query(ctx, query, date)
	if err != nil {
		return nil, fmt.Errorf("failed to list metrics by date: %w", err)
	}
	defer rows.Close()

	return pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[entities.UserDailyMetric])
}

func (r *UserDailyMetricRepository) GetTopUsers(ctx context.Context, from, to time.Time, limit int) ([]*entities.UserDailyMetric, error) {
	query := `SELECT user_id, SUM(messages_sent) as messages_sent, SUM(calls_made) as calls_made,
		SUM(calls_duration) as calls_duration, SUM(files_uploaded) as files_uploaded,
		SUM(reactions_added) as reactions_added, SUM(voice_messages_sent) as voice_messages_sent,
		SUM(active_minutes) as active_minutes
		FROM user_daily_metrics
		WHERE date >= $1 AND date <= $2
		GROUP BY user_id
		ORDER BY messages_sent DESC LIMIT $3`

	rows, err := r.pool.Query(ctx, query, from, to, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get top users: %w", err)
	}
	defer rows.Close()

	return pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[entities.UserDailyMetric])
}

func (r *UserDailyMetricRepository) CountActiveUsers(ctx context.Context, date time.Time) (int64, error) {
	query := `SELECT COUNT(*) FROM user_daily_metrics WHERE date = $1 AND active_minutes > 0`

	var count int64
	err := r.pool.QueryRow(ctx, query, date).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count active users: %w", err)
	}
	return count, nil
}
