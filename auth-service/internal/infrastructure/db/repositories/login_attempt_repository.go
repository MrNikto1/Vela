package repositories

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vela-platform/auth-service/internal/domain/entities"
	"github.com/vela-platform/auth-service/internal/infrastructure/db"
)


type loginAttemptRepository struct {
	pool *pgxpool.Pool
	uow  *db.UnitOfWork
}

func NewLoginAttemptRepository(pool *pgxpool.Pool, uow *db.UnitOfWork) *loginAttemptRepository {
	return &loginAttemptRepository{pool: pool, uow: uow}
}
func (r *loginAttemptRepository) Create(ctx context.Context, attempt *entities.LoginAttempt) error {
	query := `INSERT INTO login_attempts (id, user_id, email, user_agent, failure_reason,
		attempt_at, device_id, location, ip_address, success)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
	_, err := r.exec(ctx, query,
		attempt.ID, attempt.UserID, attempt.Email, attempt.UserAgent,
		attempt.FailureReason, attempt.AttemptAt, attempt.DeviceID,
		attempt.Location, attempt.IPAddress, attempt.Success,
	)
	if err != nil {
		return fmt.Errorf("failed to create login attempt: %w", err)
	}
	return nil
}

func (r *loginAttemptRepository) exec(ctx context.Context, query string, args ...any) (any, error) {
	if r.uow.Tx() != nil {
		return r.uow.Tx().Exec(ctx, query, args...)
	}
	return r.pool.Exec(ctx, query, args...)
}