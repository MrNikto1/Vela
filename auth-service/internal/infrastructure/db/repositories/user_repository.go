package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vela-platform/auth-service/internal/domain/entities"
	"github.com/vela-platform/auth-service/internal/infrastructure/db"
)

type userRepository struct {
	pool *pgxpool.Pool
	uow  *db.UnitOfWork
}

func NewUserRepository(pool *pgxpool.Pool, uow *db.UnitOfWork) *userRepository {
	return &userRepository{pool: pool, uow: uow}
}

func (r *userRepository) GetByID(ctx context.Context, id string) (*entities.User, error) {
	query := `SELECT id, email, username, display_name, avatar_url, password_hash, user_type, 
		is_active, is_verified, mfa_enabled, email_verified, mfa_secret, 
		last_login_at, last_activity_at, created_at, deleted_at, updated_at, is_deleted
		FROM users WHERE id = $1 AND is_deleted = false`

	return r.scanUser(r.queryRow(ctx, query, id))
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*entities.User, error) {
	query := `SELECT id, email, username, display_name, avatar_url, password_hash, user_type, 
		is_active, is_verified, mfa_enabled, email_verified, mfa_secret, 
		last_login_at, last_activity_at, created_at, deleted_at, updated_at, is_deleted
		FROM users WHERE email = $1 AND is_deleted = false`

	return r.scanUser(r.queryRow(ctx, query, email))
}

func (r *userRepository) GetByEmailWithRoles(ctx context.Context, email string) (*entities.User, error) {
	return r.GetByEmail(ctx, email)
}

func (r *userRepository) GetByUsername(ctx context.Context, username string) (*entities.User, error) {
	query := `SELECT id, email, username, display_name, avatar_url, password_hash, user_type, 
		is_active, is_verified, mfa_enabled, email_verified, mfa_secret, 
		last_login_at, last_activity_at, created_at, deleted_at, updated_at, is_deleted
		FROM users WHERE username = $1 AND is_deleted = false`

	return r.scanUser(r.queryRow(ctx, query, username))
}

func (r *userRepository) GetByEmailOrUsername(ctx context.Context, emailOrUsername string) (*entities.User, error) {
	query := `SELECT id, email, username, display_name, avatar_url, password_hash, user_type, 
		is_active, is_verified, mfa_enabled, email_verified, mfa_secret, 
		last_login_at, last_activity_at, created_at, deleted_at, updated_at, is_deleted
		FROM users WHERE (email = $1 OR username = $1) AND is_deleted = false`

	return r.scanUser(r.queryRow(ctx, query, emailOrUsername))
}

func (r *userRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1 AND is_deleted = false)`
	err := r.queryRow(ctx, query, email).Scan(&exists)
	return exists, err
}

func (r *userRepository) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE username = $1 AND is_deleted = false)`
	err := r.queryRow(ctx, query, username).Scan(&exists)
	return exists, err
}

func (r *userRepository) Create(ctx context.Context, user *entities.User) error {
	query := `INSERT INTO users (id, email, username, display_name, avatar_url, password_hash, user_type, 
		is_active, is_verified, mfa_enabled, email_verified, mfa_secret, 
		last_activity_at, created_at, updated_at, is_deleted)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)`

	_, err := r.exec(ctx, query,
		user.ID, user.Email, user.Username, user.DisplayName, user.AvatarURL, user.PasswordHash,
		string(user.UserType), user.IsActive, user.IsVerified, user.MfaEnabled,
		user.EmailVerified, user.MfaSecret, user.LastActivityAt, user.CreatedAt,
		user.UpdatedAt, user.IsDeleted,
	)
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}
	return nil
}

func (r *userRepository) Update(ctx context.Context, user *entities.User) error {
	query := `UPDATE users SET email = $2, username = $3, display_name = $4, avatar_url = $5, password_hash = $6,
		user_type = $7, is_active = $8, is_verified = $9, mfa_enabled = $10, email_verified = $11,
		mfa_secret = $12, last_login_at = $13, last_activity_at = $14, deleted_at = $15,
		updated_at = $16, is_deleted = $17 WHERE id = $1`

	_, err := r.exec(ctx, query,
		user.ID, user.Email, user.Username, user.DisplayName, user.AvatarURL, user.PasswordHash,
		string(user.UserType), user.IsActive, user.IsVerified, user.MfaEnabled,
		user.EmailVerified, user.MfaSecret, user.LastLoginAt, user.LastActivityAt,
		user.DeletedAt, user.UpdatedAt, user.IsDeleted,
	)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}
	return nil
}

func (r *userRepository) SearchByQuery(ctx context.Context, query string, limit int) ([]entities.User, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	sql := `SELECT id, email, username, display_name, avatar_url, password_hash, user_type, 
		is_active, is_verified, mfa_enabled, email_verified, mfa_secret, 
		last_login_at, last_activity_at, created_at, deleted_at, updated_at, is_deleted
		FROM users WHERE is_deleted = false AND (
			email ILIKE $1 OR username ILIKE $1 OR display_name ILIKE $1
		) ORDER BY display_name ASC LIMIT $2`

	like := "%" + query + "%"
	rows, err := r.query(ctx, sql, like, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to search users: %w", err)
	}
	defer rows.Close()

	var users []entities.User
	for rows.Next() {
		var user entities.User
		err := rows.Scan(
			&user.ID, &user.Email, &user.Username, &user.DisplayName, &user.AvatarURL, &user.PasswordHash,
			&user.UserType, &user.IsActive, &user.IsVerified, &user.MfaEnabled, &user.EmailVerified,
			&user.MfaSecret, &user.LastLoginAt, &user.LastActivityAt, &user.CreatedAt,
			&user.DeletedAt, &user.UpdatedAt, &user.IsDeleted,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, user)
	}
	return users, nil
}

func (r *userRepository) query(ctx context.Context, query string, args ...any) (pgx.Rows, error) {
	if r.uow.Tx() != nil {
		return r.uow.Tx().Query(ctx, query, args...)
	}
	return r.pool.Query(ctx, query, args...)
}

func (r *userRepository) queryRow(ctx context.Context, query string, args ...any) pgx.Row {
	if r.uow.Tx() != nil {
		return r.uow.Tx().QueryRow(ctx, query, args...)
	}
	return r.pool.QueryRow(ctx, query, args...)
}

func (r *userRepository) exec(ctx context.Context, query string, args ...any) (any, error) {
	if r.uow.Tx() != nil {
		return r.uow.Tx().Exec(ctx, query, args...)
	}
	return r.pool.Exec(ctx, query, args...)
}

func (r *userRepository) scanUser(row pgx.Row) (*entities.User, error) {
	var user entities.User
	err := row.Scan(
		&user.ID, &user.Email, &user.Username, &user.DisplayName, &user.AvatarURL, &user.PasswordHash,
		&user.UserType, &user.IsActive, &user.IsVerified, &user.MfaEnabled, &user.EmailVerified,
		&user.MfaSecret, &user.LastLoginAt, &user.LastActivityAt, &user.CreatedAt,
		&user.DeletedAt, &user.UpdatedAt, &user.IsDeleted,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to scan user: %w", err)
	}
	return &user, nil
}
