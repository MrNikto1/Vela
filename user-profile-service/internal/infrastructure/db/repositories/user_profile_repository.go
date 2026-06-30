package repositories

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vela-platform/user-profile-service/internal/domain/entities"
	"github.com/vela-platform/user-profile-service/internal/infrastructure/db"
)

type UserProfileRepository struct {
	pool *pgxpool.Pool
	uow  *db.UnitOfWork
}

func NewUserProfileRepository(pool *pgxpool.Pool, uow *db.UnitOfWork) *UserProfileRepository {
	return &UserProfileRepository{pool: pool, uow: uow}
}

func (r *UserProfileRepository) getQuerier(ctx context.Context) interface {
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

func (r *UserProfileRepository) GetByID(ctx context.Context, id string) (*entities.UserProfile, error) {
	q := r.getQuerier(ctx)
	row := q.QueryRow(ctx, `SELECT id, username, display_name, bio, avatar_url, language, timezone, theme, user_type, online_status, last_seen_at, created_at, updated_at FROM user_profiles WHERE id = $1`, id)
	return scanProfile(row)
}

func (r *UserProfileRepository) GetByUsername(ctx context.Context, username string) (*entities.UserProfile, error) {
	q := r.getQuerier(ctx)
	row := q.QueryRow(ctx, `SELECT id, username, display_name, bio, avatar_url, language, timezone, theme, user_type, online_status, last_seen_at, created_at, updated_at FROM user_profiles WHERE username = $1`, username)
	return scanProfile(row)
}

func (r *UserProfileRepository) Search(ctx context.Context, query string, limit, offset int) ([]*entities.UserProfile, error) {
	q := r.getQuerier(ctx)
	rows, err := q.Query(ctx, `SELECT id, username, display_name, bio, avatar_url, language, timezone, theme, user_type, online_status, last_seen_at, created_at, updated_at FROM user_profiles WHERE username ILIKE $1 OR display_name ILIKE $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, "%"+query+"%", limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var profiles []*entities.UserProfile
	for rows.Next() {
		p, err := scanProfileFromRows(rows)
		if err != nil {
			return nil, err
		}
		profiles = append(profiles, p)
	}
	if profiles == nil {
		profiles = []*entities.UserProfile{}
	}
	return profiles, nil
}

func (r *UserProfileRepository) Create(ctx context.Context, profile *entities.UserProfile) error {
	q := r.getQuerier(ctx)
	_, err := q.Query(ctx, `INSERT INTO user_profiles (id, username, display_name, bio, avatar_url, language, timezone, theme, user_type, online_status, last_seen_at, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`,
		profile.ID, profile.Username, profile.DisplayName, profile.Bio, profile.AvatarURL, profile.Language, profile.Timezone, profile.Theme, profile.UserType, string(profile.OnlineStatus), profile.LastSeenAt, profile.CreatedAt, profile.UpdatedAt)
	return err
}

func (r *UserProfileRepository) Update(ctx context.Context, profile *entities.UserProfile) error {
	q := r.getQuerier(ctx)
	_, err := q.Query(ctx, `UPDATE user_profiles SET display_name=$1, bio=$2, avatar_url=$3, language=$4, timezone=$5, theme=$6, online_status=$7, last_seen_at=$8, updated_at=$9 WHERE id=$10`,
		profile.DisplayName, profile.Bio, profile.AvatarURL, profile.Language, profile.Timezone, profile.Theme, string(profile.OnlineStatus), profile.LastSeenAt, profile.UpdatedAt, profile.ID)
	return err
}

func (r *UserProfileRepository) UpdateStatus(ctx context.Context, id string, status entities.UserStatus) error {
	q := r.getQuerier(ctx)
	now := time.Now().UTC()
	_, err := q.Query(ctx, `UPDATE user_profiles SET online_status=$1, last_seen_at=$2, updated_at=$3 WHERE id=$4`,
		string(status), &now, now, id)
	return err
}

func (r *UserProfileRepository) UpdateAvatar(ctx context.Context, id, avatarURL string) error {
	q := r.getQuerier(ctx)
	now := time.Now().UTC()
	_, err := q.Query(ctx, `UPDATE user_profiles SET avatar_url=$1, updated_at=$2 WHERE id=$3`,
		avatarURL, now, id)
	return err
}

func scanProfile(row pgx.Row) (*entities.UserProfile, error) {
	var p entities.UserProfile
	var lastSeenAt *time.Time
	err := row.Scan(&p.ID, &p.Username, &p.DisplayName, &p.Bio, &p.AvatarURL, &p.Language, &p.Timezone, &p.Theme, &p.UserType, &p.OnlineStatus, &lastSeenAt, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	p.LastSeenAt = lastSeenAt
	return &p, nil
}

func scanProfileFromRows(rows pgx.Rows) (*entities.UserProfile, error) {
	var p entities.UserProfile
	var lastSeenAt *time.Time
	err := rows.Scan(&p.ID, &p.Username, &p.DisplayName, &p.Bio, &p.AvatarURL, &p.Language, &p.Timezone, &p.Theme, &p.UserType, &p.OnlineStatus, &lastSeenAt, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	p.LastSeenAt = lastSeenAt
	return &p, nil
}
