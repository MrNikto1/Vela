package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vela-platform/analytics-service/internal/domain/entities"
)

type ChannelDailyActivityRepository struct {
	pool *pgxpool.Pool
}

func NewChannelDailyActivityRepository(pool *pgxpool.Pool) *ChannelDailyActivityRepository {
	return &ChannelDailyActivityRepository{pool: pool}
}

func (r *ChannelDailyActivityRepository) Create(ctx context.Context, activity *entities.ChannelDailyActivity) error {
	query := `INSERT INTO channel_daily_activities
		(id, channel_id, date, messages_count, calls_count, calls_duration, files_count, reactions_count,
		 active_users, new_members, left_members, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`

	_, err := r.pool.Exec(ctx, query,
		activity.ID, activity.ChannelID, activity.Date,
		activity.MessagesCount, activity.CallsCount, activity.CallsDuration,
		activity.FilesCount, activity.ReactionsCount,
		activity.ActiveUsers, activity.NewMembers, activity.LeftMembers,
		activity.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create channel daily activity: %w", err)
	}
	return nil
}

func (r *ChannelDailyActivityRepository) GetByChannelAndDate(ctx context.Context, channelID string, date time.Time) (*entities.ChannelDailyActivity, error) {
	query := `SELECT id, channel_id, date, messages_count, calls_count, calls_duration, files_count, reactions_count,
		active_users, new_members, left_members, created_at
		FROM channel_daily_activities WHERE channel_id = $1 AND date = $2`

	row, err := r.pool.Query(ctx, query, channelID, date)
	if err != nil {
		return nil, fmt.Errorf("failed to get channel activity: %w", err)
	}
	defer row.Close()

	activity, err := pgx.CollectOneRow(row, pgx.RowToStructByName[entities.ChannelDailyActivity])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("channel activity not found for %s on %s", channelID, date)
		}
		return nil, fmt.Errorf("failed to scan channel activity: %w", err)
	}

	return &activity, nil
}

func (r *ChannelDailyActivityRepository) Upsert(ctx context.Context, activity *entities.ChannelDailyActivity) error {
	query := `INSERT INTO channel_daily_activities
		(id, channel_id, date, messages_count, calls_count, calls_duration, files_count, reactions_count,
		 active_users, new_members, left_members, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		ON CONFLICT (channel_id, date) DO UPDATE SET
			messages_count = EXCLUDED.messages_count,
			calls_count = EXCLUDED.calls_count,
			calls_duration = EXCLUDED.calls_duration,
			files_count = EXCLUDED.files_count,
			reactions_count = EXCLUDED.reactions_count,
			active_users = EXCLUDED.active_users,
			new_members = EXCLUDED.new_members,
			left_members = EXCLUDED.left_members`

	_, err := r.pool.Exec(ctx, query,
		activity.ID, activity.ChannelID, activity.Date,
		activity.MessagesCount, activity.CallsCount, activity.CallsDuration,
		activity.FilesCount, activity.ReactionsCount,
		activity.ActiveUsers, activity.NewMembers, activity.LeftMembers,
		activity.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to upsert channel daily activity: %w", err)
	}
	return nil
}

func (r *ChannelDailyActivityRepository) ListByChannel(ctx context.Context, channelID string, from, to time.Time) ([]*entities.ChannelDailyActivity, error) {
	query := `SELECT id, channel_id, date, messages_count, calls_count, calls_duration, files_count, reactions_count,
		active_users, new_members, left_members, created_at
		FROM channel_daily_activities
		WHERE channel_id = $1 AND date >= $2 AND date <= $3
		ORDER BY date DESC`

	rows, err := r.pool.Query(ctx, query, channelID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to list channel activities: %w", err)
	}
	defer rows.Close()

	return pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[entities.ChannelDailyActivity])
}

func (r *ChannelDailyActivityRepository) ListByDate(ctx context.Context, date time.Time) ([]*entities.ChannelDailyActivity, error) {
	query := `SELECT id, channel_id, date, messages_count, calls_count, calls_duration, files_count, reactions_count,
		active_users, new_members, left_members, created_at
		FROM channel_daily_activities WHERE date = $1`

	rows, err := r.pool.Query(ctx, query, date)
	if err != nil {
		return nil, fmt.Errorf("failed to list activities by date: %w", err)
	}
	defer rows.Close()

	return pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[entities.ChannelDailyActivity])
}

func (r *ChannelDailyActivityRepository) GetTopChannels(ctx context.Context, from, to time.Time, limit int) ([]*entities.ChannelDailyActivity, error) {
	query := `SELECT channel_id, SUM(messages_count) as messages_count, SUM(calls_count) as calls_count,
		SUM(calls_duration) as calls_duration, SUM(files_count) as files_count,
		SUM(reactions_count) as reactions_count, MAX(active_users) as active_users
		FROM channel_daily_activities
		WHERE date >= $1 AND date <= $2
		GROUP BY channel_id
		ORDER BY messages_count DESC LIMIT $3`

	rows, err := r.pool.Query(ctx, query, from, to, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get top channels: %w", err)
	}
	defer rows.Close()

	return pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[entities.ChannelDailyActivity])
}

func (r *ChannelDailyActivityRepository) CountActiveChannels(ctx context.Context, date time.Time) (int64, error) {
	query := `SELECT COUNT(*) FROM channel_daily_activities WHERE date = $1 AND active_users > 0`

	var count int64
	err := r.pool.QueryRow(ctx, query, date).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count active channels: %w", err)
	}
	return count, nil
}
