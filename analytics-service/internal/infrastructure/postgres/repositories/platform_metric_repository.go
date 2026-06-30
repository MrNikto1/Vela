package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vela-platform/analytics-service/internal/domain/entities"
)

type PlatformDailyMetricRepository struct {
	pool *pgxpool.Pool
}

func NewPlatformDailyMetricRepository(pool *pgxpool.Pool) *PlatformDailyMetricRepository {
	return &PlatformDailyMetricRepository{pool: pool}
}

func (r *PlatformDailyMetricRepository) Create(ctx context.Context, metric *entities.PlatformDailyMetric) error {
	query := `INSERT INTO platform_daily_metrics
		(id, date, daily_active_users, total_messages, total_calls, total_calls_duration,
		 total_files, total_reactions, total_voice_messages, total_users, new_users,
		 active_channels, messages_per_user, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`

	_, err := r.pool.Exec(ctx, query,
		metric.ID, metric.Date,
		metric.DailyActiveUsers, metric.TotalMessages, metric.TotalCalls,
		metric.TotalCallsDuration, metric.TotalFiles, metric.TotalReactions,
		metric.TotalVoiceMessages, metric.TotalUsers, metric.NewUsers,
		metric.ActiveChannels, metric.MessagesPerUser, metric.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create platform daily metric: %w", err)
	}
	return nil
}

func (r *PlatformDailyMetricRepository) GetByDate(ctx context.Context, date time.Time) (*entities.PlatformDailyMetric, error) {
	query := `SELECT id, date, daily_active_users, total_messages, total_calls, total_calls_duration,
		total_files, total_reactions, total_voice_messages, total_users, new_users,
		active_channels, messages_per_user, created_at
		FROM platform_daily_metrics WHERE date = $1`

	row, err := r.pool.Query(ctx, query, date)
	if err != nil {
		return nil, fmt.Errorf("failed to get daily metric: %w", err)
	}
	defer row.Close()

	metric, err := pgx.CollectOneRow(row, pgx.RowToStructByName[entities.PlatformDailyMetric])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to scan daily metric: %w", err)
	}

	return &metric, nil
}

func (r *PlatformDailyMetricRepository) Upsert(ctx context.Context, metric *entities.PlatformDailyMetric) error {
	query := `INSERT INTO platform_daily_metrics
		(id, date, daily_active_users, total_messages, total_calls, total_calls_duration,
		 total_files, total_reactions, total_voice_messages, total_users, new_users,
		 active_channels, messages_per_user, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		ON CONFLICT (date) DO UPDATE SET
			daily_active_users = EXCLUDED.daily_active_users,
			total_messages = EXCLUDED.total_messages,
			total_calls = EXCLUDED.total_calls,
			total_calls_duration = EXCLUDED.total_calls_duration,
			total_files = EXCLUDED.total_files,
			total_reactions = EXCLUDED.total_reactions,
			total_voice_messages = EXCLUDED.total_voice_messages,
			total_users = EXCLUDED.total_users,
			new_users = EXCLUDED.new_users,
			active_channels = EXCLUDED.active_channels,
			messages_per_user = EXCLUDED.messages_per_user`

	_, err := r.pool.Exec(ctx, query,
		metric.ID, metric.Date,
		metric.DailyActiveUsers, metric.TotalMessages, metric.TotalCalls,
		metric.TotalCallsDuration, metric.TotalFiles, metric.TotalReactions,
		metric.TotalVoiceMessages, metric.TotalUsers, metric.NewUsers,
		metric.ActiveChannels, metric.MessagesPerUser, metric.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to upsert platform daily metric: %w", err)
	}
	return nil
}

func (r *PlatformDailyMetricRepository) List(ctx context.Context, from, to time.Time) ([]*entities.PlatformDailyMetric, error) {
	query := `SELECT id, date, daily_active_users, total_messages, total_calls, total_calls_duration,
		total_files, total_reactions, total_voice_messages, total_users, new_users,
		active_channels, messages_per_user, created_at
		FROM platform_daily_metrics
		WHERE date >= $1 AND date <= $2
		ORDER BY date DESC`

	rows, err := r.pool.Query(ctx, query, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to list daily metrics: %w", err)
	}
	defer rows.Close()

	return pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[entities.PlatformDailyMetric])
}

func (r *PlatformDailyMetricRepository) GetLatest(ctx context.Context) (*entities.PlatformDailyMetric, error) {
	query := `SELECT id, date, daily_active_users, total_messages, total_calls, total_calls_duration,
		total_files, total_reactions, total_voice_messages, total_users, new_users,
		active_channels, messages_per_user, created_at
		FROM platform_daily_metrics
		ORDER BY date DESC LIMIT 1`

	row, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get latest metric: %w", err)
	}
	defer row.Close()

	metric, err := pgx.CollectOneRow(row, pgx.RowToStructByName[entities.PlatformDailyMetric])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to scan latest metric: %w", err)
	}

	return &metric, nil
}

type PlatformWeeklyMetricRepository struct {
	pool *pgxpool.Pool
}

func NewPlatformWeeklyMetricRepository(pool *pgxpool.Pool) *PlatformWeeklyMetricRepository {
	return &PlatformWeeklyMetricRepository{pool: pool}
}

func (r *PlatformWeeklyMetricRepository) Create(ctx context.Context, metric *entities.PlatformWeeklyMetric) error {
	query := `INSERT INTO platform_weekly_metrics
		(id, week_start, week_end, weekly_active_users, total_messages, total_calls,
		 total_calls_duration, total_files, new_users, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`

	_, err := r.pool.Exec(ctx, query,
		metric.ID, metric.WeekStart, metric.WeekEnd,
		metric.WeeklyActiveUsers, metric.TotalMessages, metric.TotalCalls,
		metric.TotalCallsDuration, metric.TotalFiles, metric.NewUsers, metric.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create weekly metric: %w", err)
	}
	return nil
}

func (r *PlatformWeeklyMetricRepository) GetByWeek(ctx context.Context, weekStart time.Time) (*entities.PlatformWeeklyMetric, error) {
	query := `SELECT id, week_start, week_end, weekly_active_users, total_messages, total_calls,
		total_calls_duration, total_files, new_users, created_at
		FROM platform_weekly_metrics WHERE week_start = $1`

	row, err := r.pool.Query(ctx, query, weekStart)
	if err != nil {
		return nil, fmt.Errorf("failed to get weekly metric: %w", err)
	}
	defer row.Close()

	metric, err := pgx.CollectOneRow(row, pgx.RowToStructByName[entities.PlatformWeeklyMetric])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to scan weekly metric: %w", err)
	}

	return &metric, nil
}

func (r *PlatformWeeklyMetricRepository) Upsert(ctx context.Context, metric *entities.PlatformWeeklyMetric) error {
	query := `INSERT INTO platform_weekly_metrics
		(id, week_start, week_end, weekly_active_users, total_messages, total_calls,
		 total_calls_duration, total_files, new_users, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (week_start) DO UPDATE SET
			weekly_active_users = EXCLUDED.weekly_active_users,
			total_messages = EXCLUDED.total_messages,
			total_calls = EXCLUDED.total_calls,
			total_calls_duration = EXCLUDED.total_calls_duration,
			total_files = EXCLUDED.total_files,
			new_users = EXCLUDED.new_users`

	_, err := r.pool.Exec(ctx, query,
		metric.ID, metric.WeekStart, metric.WeekEnd,
		metric.WeeklyActiveUsers, metric.TotalMessages, metric.TotalCalls,
		metric.TotalCallsDuration, metric.TotalFiles, metric.NewUsers, metric.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to upsert weekly metric: %w", err)
	}
	return nil
}

func (r *PlatformWeeklyMetricRepository) List(ctx context.Context, from, to time.Time) ([]*entities.PlatformWeeklyMetric, error) {
	query := `SELECT id, week_start, week_end, weekly_active_users, total_messages, total_calls,
		total_calls_duration, total_files, new_users, created_at
		FROM platform_weekly_metrics
		WHERE week_start >= $1 AND week_end <= $2
		ORDER BY week_start DESC`

	rows, err := r.pool.Query(ctx, query, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to list weekly metrics: %w", err)
	}
	defer rows.Close()

	return pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[entities.PlatformWeeklyMetric])
}

type PlatformMonthlyMetricRepository struct {
	pool *pgxpool.Pool
}

func NewPlatformMonthlyMetricRepository(pool *pgxpool.Pool) *PlatformMonthlyMetricRepository {
	return &PlatformMonthlyMetricRepository{pool: pool}
}

func (r *PlatformMonthlyMetricRepository) Create(ctx context.Context, metric *entities.PlatformMonthlyMetric) error {
	query := `INSERT INTO platform_monthly_metrics
		(id, month_start, month_end, monthly_active_users, total_messages, total_calls,
		 total_calls_duration, total_files, new_users, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`

	_, err := r.pool.Exec(ctx, query,
		metric.ID, metric.MonthStart, metric.MonthEnd,
		metric.MonthlyActiveUsers, metric.TotalMessages, metric.TotalCalls,
		metric.TotalCallsDuration, metric.TotalFiles, metric.NewUsers, metric.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create monthly metric: %w", err)
	}
	return nil
}

func (r *PlatformMonthlyMetricRepository) GetByMonth(ctx context.Context, monthStart time.Time) (*entities.PlatformMonthlyMetric, error) {
	query := `SELECT id, month_start, month_end, monthly_active_users, total_messages, total_calls,
		total_calls_duration, total_files, new_users, created_at
		FROM platform_monthly_metrics WHERE month_start = $1`

	row, err := r.pool.Query(ctx, query, monthStart)
	if err != nil {
		return nil, fmt.Errorf("failed to get monthly metric: %w", err)
	}
	defer row.Close()

	metric, err := pgx.CollectOneRow(row, pgx.RowToStructByName[entities.PlatformMonthlyMetric])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to scan monthly metric: %w", err)
	}

	return &metric, nil
}

func (r *PlatformMonthlyMetricRepository) Upsert(ctx context.Context, metric *entities.PlatformMonthlyMetric) error {
	query := `INSERT INTO platform_monthly_metrics
		(id, month_start, month_end, monthly_active_users, total_messages, total_calls,
		 total_calls_duration, total_files, new_users, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (month_start) DO UPDATE SET
			monthly_active_users = EXCLUDED.monthly_active_users,
			total_messages = EXCLUDED.total_messages,
			total_calls = EXCLUDED.total_calls,
			total_calls_duration = EXCLUDED.total_calls_duration,
			total_files = EXCLUDED.total_files,
			new_users = EXCLUDED.new_users`

	_, err := r.pool.Exec(ctx, query,
		metric.ID, metric.MonthStart, metric.MonthEnd,
		metric.MonthlyActiveUsers, metric.TotalMessages, metric.TotalCalls,
		metric.TotalCallsDuration, metric.TotalFiles, metric.NewUsers, metric.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to upsert monthly metric: %w", err)
	}
	return nil
}

func (r *PlatformMonthlyMetricRepository) List(ctx context.Context, from, to time.Time) ([]*entities.PlatformMonthlyMetric, error) {
	query := `SELECT id, month_start, month_end, monthly_active_users, total_messages, total_calls,
		total_calls_duration, total_files, new_users, created_at
		FROM platform_monthly_metrics
		WHERE month_start >= $1 AND month_end <= $2
		ORDER BY month_start DESC`

	rows, err := r.pool.Query(ctx, query, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to list monthly metrics: %w", err)
	}
	defer rows.Close()

	return pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[entities.PlatformMonthlyMetric])
}
