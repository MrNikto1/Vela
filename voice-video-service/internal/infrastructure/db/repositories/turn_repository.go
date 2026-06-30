package repositories

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vela-platform/voice-video-service/internal/domain/entities"
	"github.com/vela-platform/voice-video-service/internal/infrastructure/db"
)

type TURNRepository struct {
	pool *pgxpool.Pool
	uow  *db.UnitOfWork
}

func NewTURNRepository(pool *pgxpool.Pool, uow *db.UnitOfWork) *TURNRepository {
	return &TURNRepository{pool: pool, uow: uow}
}

func (r *TURNRepository) GetByUserID(ctx context.Context, userID string) (*entities.TURNCredential, error) {
	var c entities.TURNCredential
	var urls []string

	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, username, credential, realm, urls, ttl_sec, expires_at, created_at
		 FROM turn_credentials WHERE user_id = $1 AND expires_at > NOW() ORDER BY created_at DESC LIMIT 1`,
		userID).Scan(&c.ID, &c.UserID, &c.Username, &c.Credential, &c.Realm, &urls, &c.TTLSec, &c.ExpiresAt, &c.CreatedAt)
	if err != nil {
		return nil, err
	}

	c.URLs = urls
	return &c, nil
}

func (r *TURNRepository) Create(ctx context.Context, c *entities.TURNCredential) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO turn_credentials (id, user_id, username, credential, realm, urls, ttl_sec, expires_at, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		c.ID, c.UserID, c.Username, c.Credential, c.Realm, c.URLs, c.TTLSec, c.ExpiresAt, c.CreatedAt)
	return err
}

func (r *TURNRepository) DeleteExpired(ctx context.Context) (int64, error) {
	tag, err := r.pool.Exec(ctx, `DELETE FROM turn_credentials WHERE expires_at <= NOW()`)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
