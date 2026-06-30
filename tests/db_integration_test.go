package tests

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func applyMigrations(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()

	migrations := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE TABLE IF NOT EXISTS users (
			id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			email           VARCHAR(255) NOT NULL UNIQUE,
			username        VARCHAR(100) NOT NULL UNIQUE,
			display_name    VARCHAR(200) NOT NULL,
			password_hash   TEXT NOT NULL,
			user_type       VARCHAR(50) NOT NULL DEFAULT 'User',
			is_active       BOOLEAN NOT NULL DEFAULT true,
			is_verified     BOOLEAN NOT NULL DEFAULT false,
			mfa_enabled     BOOLEAN NOT NULL DEFAULT false,
			email_verified  BOOLEAN NOT NULL DEFAULT false,
			mfa_secret      TEXT,
			last_login_at   TIMESTAMP WITH TIME ZONE,
			last_activity_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			created_at      TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
			deleted_at      TIMESTAMP WITH TIME ZONE,
			updated_at      TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
			is_deleted      BOOLEAN NOT NULL DEFAULT false
		)`,
		`CREATE TABLE IF NOT EXISTS refresh_tokens (
			id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			token           VARCHAR(500) NOT NULL UNIQUE,
			expires_at      TIMESTAMP WITH TIME ZONE NOT NULL,
			created_at      TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
			revoked_at      TIMESTAMP WITH TIME ZONE,
			revoked_reason  TEXT,
			is_revoked      BOOLEAN NOT NULL DEFAULT false,
			device_type     VARCHAR(50),
			ip_address      VARCHAR(45)
		)`,
		`CREATE TABLE IF NOT EXISTS login_attempts (
			id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			user_id         UUID REFERENCES users(id) ON DELETE SET NULL,
			email           VARCHAR(256),
			user_agent      TEXT,
			failure_reason  VARCHAR(500),
			attempt_at      TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
			device_id       VARCHAR(100),
			location        VARCHAR(200),
			ip_address      VARCHAR(45) NOT NULL,
			success         BOOLEAN NOT NULL DEFAULT false
		)`,
	}

	for _, m := range migrations {
		if _, err := pool.Exec(ctx, m); err != nil {
			t.Fatalf("Migration failed: %v\nSQL: %s", err, m)
		}
	}
}

func newPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, pgConnString)
	if err != nil {
		t.Fatalf("Failed to create pool: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestDB_Migrations(t *testing.T) {
	pool := newPool(t)
	applyMigrations(t, pool)

	ctx := context.Background()
	var tables []string
	rows, err := pool.Query(ctx, `SELECT table_name FROM information_schema.tables WHERE table_schema='public' ORDER BY table_name`)
	if err != nil {
		t.Fatalf("Failed to list tables: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		rows.Scan(&name)
		tables = append(tables, name)
	}
	got := strings.Join(tables, ",")
	for _, want := range []string{"users", "refresh_tokens", "login_attempts"} {
		if !strings.Contains(got, want) {
			t.Errorf("Missing table: %s (have: %s)", want, got)
		}
	}
}

func TestDB_UserCRUD(t *testing.T) {
	pool := newPool(t)
	applyMigrations(t, pool)
	ctx := context.Background()

	var userID string
	err := pool.QueryRow(ctx, `INSERT INTO users (email, username, display_name, password_hash)
		VALUES ('alice@test.com', 'alice', 'Alice', '$2a$10$hash')
		RETURNING id`).Scan(&userID)
	if err != nil {
		t.Fatalf("Insert user failed: %v", err)
	}
	if userID == "" {
		t.Fatal("Expected non-empty user ID")
	}

	var email, username string
	err = pool.QueryRow(ctx, `SELECT email, username FROM users WHERE id = $1`, userID).Scan(&email, &username)
	if err != nil {
		t.Fatalf("Select user failed: %v", err)
	}
	if email != "alice@test.com" {
		t.Errorf("Expected email 'alice@test.com', got '%s'", email)
	}
	if username != "alice" {
		t.Errorf("Expected username 'alice', got '%s'", username)
	}

	_, err = pool.Exec(ctx, `UPDATE users SET display_name = 'Alice Updated', updated_at = NOW() WHERE id = $1`, userID)
	if err != nil {
		t.Fatalf("Update user failed: %v", err)
	}

	var displayName string
	err = pool.QueryRow(ctx, `SELECT display_name FROM users WHERE id = $1`, userID).Scan(&displayName)
	if err != nil {
		t.Fatalf("Select updated user failed: %v", err)
	}
	if displayName != "Alice Updated" {
		t.Errorf("Expected display_name 'Alice Updated', got '%s'", displayName)
	}

	_, err = pool.Exec(ctx, `UPDATE users SET is_deleted = true, deleted_at = NOW() WHERE id = $1`, userID)
	if err != nil {
		t.Fatalf("Soft delete user failed: %v", err)
	}

	var count int
	err = pool.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE id = $1 AND is_deleted = false`, userID).Scan(&count)
	if err != nil {
		t.Fatalf("Count query failed: %v", err)
	}
	if count != 0 {
		t.Errorf("Expected deleted user not to appear, count=%d", count)
	}
}

func TestDB_UserUniqueConstraints(t *testing.T) {
	pool := newPool(t)
	applyMigrations(t, pool)
	ctx := context.Background()

	_, err := pool.Exec(ctx, `INSERT INTO users (email, username, display_name, password_hash)
		VALUES ('dup@test.com', 'dupuser', 'Dup', 'hash1')`)
	if err != nil {
		t.Fatalf("First insert failed: %v", err)
	}

	_, err = pool.Exec(ctx, `INSERT INTO users (email, username, display_name, password_hash)
		VALUES ('dup@test.com', 'dupuser2', 'Dup2', 'hash2')`)
	if err == nil {
		t.Error("Expected error for duplicate email, got nil")
	}

	_, err = pool.Exec(ctx, `INSERT INTO users (email, username, display_name, password_hash)
		VALUES ('dup2@test.com', 'dupuser', 'Dup3', 'hash3')`)
	if err == nil {
		t.Error("Expected error for duplicate username, got nil")
	}
}

func TestDB_RefreshTokenLifecycle(t *testing.T) {
	pool := newPool(t)
	applyMigrations(t, pool)
	ctx := context.Background()

	var userID string
	pool.QueryRow(ctx, `INSERT INTO users (email, username, display_name, password_hash)
		VALUES ('tokenuser@test.com', 'tokenuser', 'Token User', 'hash')
		RETURNING id`).Scan(&userID)

	var tokenID, token string
	err := pool.QueryRow(ctx, `INSERT INTO refresh_tokens (user_id, token, expires_at)
		VALUES ($1, 'rt_token_123', NOW() + INTERVAL '7 days')
		RETURNING id, token`, userID).Scan(&tokenID, &token)
	if err != nil {
		t.Fatalf("Insert refresh token failed: %v", err)
	}
	if token != "rt_token_123" {
		t.Errorf("Expected token 'rt_token_123', got '%s'", token)
	}

	var isRevoked bool
	err = pool.QueryRow(ctx, `SELECT is_revoked FROM refresh_tokens WHERE id = $1`, tokenID).Scan(&isRevoked)
	if err != nil {
		t.Fatalf("Select refresh token failed: %v", err)
	}
	if isRevoked {
		t.Error("Expected token to be not revoked initially")
	}

	_, err = pool.Exec(ctx, `UPDATE refresh_tokens SET is_revoked = true, revoked_at = NOW(), revoked_reason = 'logout' WHERE id = $1`, tokenID)
	if err != nil {
		t.Fatalf("Revoke token failed: %v", err)
	}

	err = pool.QueryRow(ctx, `SELECT is_revoked FROM refresh_tokens WHERE id = $1 AND is_revoked = false`, tokenID).Scan(&isRevoked)
	if err == nil {
		t.Error("Expected no rows for revoked token query")
	}
}

func TestDB_LoginAttemptInsert(t *testing.T) {
	pool := newPool(t)
	applyMigrations(t, pool)
	ctx := context.Background()

	var userID string
	pool.QueryRow(ctx, `INSERT INTO users (email, username, display_name, password_hash)
		VALUES ('logintest@test.com', 'logintest', 'Login Test', 'hash')
		RETURNING id`).Scan(&userID)

	now := time.Now().UTC()
	_, err := pool.Exec(ctx, `INSERT INTO login_attempts (user_id, email, user_agent, failure_reason, attempt_at, ip_address, success)
		VALUES ($1, 'logintest@test.com', 'test-agent', 'invalid_password', $2, '192.168.1.1', false)`,
		userID, now)
	if err != nil {
		t.Fatalf("Insert login attempt failed: %v", err)
	}

	var count int
	err = pool.QueryRow(ctx, `SELECT COUNT(*) FROM login_attempts WHERE user_id = $1 AND success = false`, userID).Scan(&count)
	if err != nil {
		t.Fatalf("Count login attempts failed: %v", err)
	}
	if count != 1 {
		t.Errorf("Expected 1 failed attempt, got %d", count)
	}
}

func TestDB_TransactionRollback(t *testing.T) {
	pool := newPool(t)
	applyMigrations(t, pool)
	ctx := context.Background()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("Begin tx failed: %v", err)
	}

	_, err = tx.Exec(ctx, `INSERT INTO users (email, username, display_name, password_hash)
		VALUES ('rollback@test.com', 'rollback', 'Rollback Test', 'hash')`)
	if err != nil {
		t.Fatalf("Insert in tx failed: %v", err)
	}

	err = tx.Rollback(ctx)
	if err != nil {
		t.Fatalf("Rollback failed: %v", err)
	}

	var count int
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE email = 'rollback@test.com'`).Scan(&count)
	if count != 0 {
		t.Errorf("Expected 0 users after rollback, got %d", count)
	}
}
