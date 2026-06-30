package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vela-platform/user-profile-service/internal/domain/entities"
	"github.com/vela-platform/user-profile-service/internal/infrastructure/db"
)

type PrivacyRepository struct {
	pool *pgxpool.Pool
	uow  *db.UnitOfWork
}

func NewPrivacyRepository(pool *pgxpool.Pool, uow *db.UnitOfWork) *PrivacyRepository {
	return &PrivacyRepository{pool: pool, uow: uow}
}

func (r *PrivacyRepository) getQuerier(ctx context.Context) interface {
	QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row
	Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error)
} {
	if r.uow != nil {
		if tx := r.uow.GetTx(); tx != nil {
			return tx
		}
	}
	return r.pool
}

func (r *PrivacyRepository) GetByUserID(ctx context.Context, userID string) (*entities.PrivacySettings, error) {
	q := r.getQuerier(ctx)
	row := q.QueryRow(ctx, `SELECT user_id, show_online_status, show_last_seen, allow_friend_requests, show_in_search, updated_at FROM privacy_settings WHERE user_id = $1`, userID)
	var s entities.PrivacySettings
	err := row.Scan(&s.UserID, &s.ShowOnlineStatus, &s.ShowLastSeen, &s.AllowFriendRequests, &s.ShowInSearch, &s.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *PrivacyRepository) Upsert(ctx context.Context, settings *entities.PrivacySettings) error {
	q := r.getQuerier(ctx)
	_, err := q.Query(ctx, `INSERT INTO privacy_settings (user_id, show_online_status, show_last_seen, allow_friend_requests, show_in_search, updated_at) VALUES ($1,$2,$3,$4,$5,$6) ON CONFLICT (user_id) DO UPDATE SET show_online_status=$2, show_last_seen=$3, allow_friend_requests=$4, show_in_search=$5, updated_at=$6`,
		settings.UserID, settings.ShowOnlineStatus, settings.ShowLastSeen, settings.AllowFriendRequests, settings.ShowInSearch, settings.UpdatedAt)
	return err
}
