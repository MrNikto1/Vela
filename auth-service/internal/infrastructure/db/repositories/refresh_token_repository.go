package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vela-platform/auth-service/internal/domain/entities"
	"github.com/vela-platform/auth-service/internal/infrastructure/db"
)

type refreshTokenRepository struct {
	pool *pgxpool.Pool
	uow  *db.UnitOfWork
}

func NewRefreshTokenRepository(pool *pgxpool.Pool, uow *db.UnitOfWork) *refreshTokenRepository {
	return &refreshTokenRepository{pool: pool, uow: uow}
}

func (r *refreshTokenRepository) GetByToken(ctx context.Context, token string) (*entities.RefreshToken, error) {
	query := `SELECT id, user_id, token, expires_at, created_at, revoked_at, revoked_reason, is_revoked, device_type, ip_address
		FROM refresh_tokens WHERE token = $1`

	var rt entities.RefreshToken
	err := r.queryRow(ctx, query, token).Scan(
		&rt.ID, &rt.UserID, &rt.Token, &rt.ExpiresAt, &rt.CreatedAt,
		&rt.RevokedAt, &rt.RevokedReason, &rt.IsRevoked, &rt.DeviceType, &rt.IPAddress,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get refresh token: %w", err)
	}
	return &rt, nil
}

func (r *refreshTokenRepository) GetActiveByUserID(ctx context.Context, userID string) ([]*entities.RefreshToken, error) {
	query := `SELECT id, user_id, token, expires_at, created_at, revoked_at, revoked_reason, is_revoked, device_type, ip_address
		FROM refresh_tokens WHERE user_id = $1 AND is_revoked = false AND expires_at > NOW()`

	rows, err := r.query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get active tokens: %w", err)
	}
	defer rows.Close()

	var tokens []*entities.RefreshToken
	for rows.Next() {
		var rt entities.RefreshToken
		if err := rows.Scan(&rt.ID, &rt.UserID, &rt.Token, &rt.ExpiresAt, &rt.CreatedAt,
			&rt.RevokedAt, &rt.RevokedReason, &rt.IsRevoked, &rt.DeviceType, &rt.IPAddress); err != nil {
			return nil, err
		}
		tokens = append(tokens, &rt)
	}
	return tokens, nil
}

func (r *refreshTokenRepository) Create(ctx context.Context, token *entities.RefreshToken) error {
	query := `INSERT INTO refresh_tokens (id, user_id, token, expires_at, created_at, is_revoked, device_type, ip_address)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	_, err := r.exec(ctx, query,
		token.ID, token.UserID, token.Token, token.ExpiresAt, token.CreatedAt,
		token.IsRevoked, token.DeviceType, token.IPAddress,
	)
	return err
}

func (r *refreshTokenRepository) Update(ctx context.Context, token *entities.RefreshToken) error {
	query := `UPDATE refresh_tokens SET is_revoked = $2, revoked_at = $3, revoked_reason = $4 WHERE id = $1`

	_, err := r.exec(ctx, query,
		token.ID, token.IsRevoked, token.RevokedAt, token.RevokedReason,
	)
	return err
}

func (r *refreshTokenRepository) RevokeAllForUser(ctx context.Context, userID, reason string) error {
	query := `UPDATE refresh_tokens SET is_revoked = true, revoked_at = NOW(), revoked_reason = $2
		WHERE user_id = $1 AND is_revoked = false`

	_, err := r.exec(ctx, query, userID, reason)
	return err
}

func (r *refreshTokenRepository) query(ctx context.Context, query string, args ...any) (pgx.Rows, error) {
	if r.uow.Tx() != nil {
		return r.uow.Tx().Query(ctx, query, args...)
	}
	return r.pool.Query(ctx, query, args...)
}

func (r *refreshTokenRepository) queryRow(ctx context.Context, query string, args ...any) pgx.Row {
	if r.uow.Tx() != nil {
		return r.uow.Tx().QueryRow(ctx, query, args...)
	}
	return r.pool.QueryRow(ctx, query, args...)
}

func (r *refreshTokenRepository) exec(ctx context.Context, query string, args ...any) (any, error) {
	if r.uow.Tx() != nil {
		return r.uow.Tx().Exec(ctx, query, args...)
	}
	return r.pool.Exec(ctx, query, args...)
}
