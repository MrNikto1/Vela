package repositories

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vela-platform/auth-service/internal/domain/entities"
	"github.com/vela-platform/auth-service/internal/domain/interfaces"
)

type FederatedIdentityRepository struct {
	pool *pgxpool.Pool
}

func NewFederatedIdentityRepository(pool *pgxpool.Pool) interfaces.FederatedIdentityRepository {
	return &FederatedIdentityRepository{pool: pool}
}

func (r *FederatedIdentityRepository) GetByID(ctx context.Context, id string) (*entities.FederatedIdentity, error) {
	query := `SELECT id, user_id, provider, provider_id, email, display_name, avatar_url,
		access_token, refresh_token, expires_at, linked_at, last_used_at
		FROM federated_identities WHERE id = $1`

	row := r.pool.QueryRow(ctx, query, id)
	return scanFederatedIdentity(row)
}

func (r *FederatedIdentityRepository) GetByProvider(ctx context.Context, provider entities.IdentityProvider, providerID string) (*entities.FederatedIdentity, error) {
	query := `SELECT id, user_id, provider, provider_id, email, display_name, avatar_url,
		access_token, refresh_token, expires_at, linked_at, last_used_at
		FROM federated_identities WHERE provider = $1 AND provider_id = $2`

	row := r.pool.QueryRow(ctx, query, string(provider), providerID)
	return scanFederatedIdentity(row)
}

func (r *FederatedIdentityRepository) ListByUserID(ctx context.Context, userID string) ([]*entities.FederatedIdentity, error) {
	query := `SELECT id, user_id, provider, provider_id, email, display_name, avatar_url,
		access_token, refresh_token, expires_at, linked_at, last_used_at
		FROM federated_identities WHERE user_id = $1 ORDER BY linked_at DESC`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var identities []*entities.FederatedIdentity
	for rows.Next() {
		identity, err := scanFederatedIdentity(rows)
		if err != nil {
			return nil, err
		}
		identities = append(identities, identity)
	}

	return identities, nil
}

func (r *FederatedIdentityRepository) Create(ctx context.Context, identity *entities.FederatedIdentity) error {
	query := `INSERT INTO federated_identities (id, user_id, provider, provider_id, email, display_name, avatar_url,
		access_token, refresh_token, expires_at, linked_at, last_used_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`

	_, err := r.pool.Exec(ctx, query,
		identity.ID, identity.UserID, string(identity.Provider), identity.ProviderID,
		identity.Email, identity.DisplayName, identity.AvatarURL,
		identity.AccessToken, identity.RefreshToken, identity.ExpiresAt,
		identity.LinkedAt, identity.LastUsedAt,
	)
	return err
}

func (r *FederatedIdentityRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM federated_identities WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}

type scanner interface {
	Scan(dest ...interface{}) error
}

func scanFederatedIdentity(row scanner) (*entities.FederatedIdentity, error) {
	var (
		id, userID, provider, providerID, email, displayName, avatarURL string
		accessToken, refreshToken                                       string
		expiresAtN, lastUsedAtN                                         *time.Time
		linkedAt                                                        time.Time
	)

	err := row.Scan(&id, &userID, &provider, &providerID, &email, &displayName, &avatarURL,
		&accessToken, &refreshToken, &expiresAtN, &linkedAt, &lastUsedAtN)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &entities.FederatedIdentity{
		ID:           id,
		UserID:       userID,
		Provider:     entities.IdentityProvider(provider),
		ProviderID:   providerID,
		Email:        email,
		DisplayName:  displayName,
		AvatarURL:    avatarURL,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    expiresAtN,
		LinkedAt:     linkedAt,
		LastUsedAt:   lastUsedAtN,
	}, nil
}
