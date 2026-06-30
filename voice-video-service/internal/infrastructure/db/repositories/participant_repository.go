package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vela-platform/voice-video-service/internal/domain/entities"
	"github.com/vela-platform/voice-video-service/internal/infrastructure/db"
)

type ParticipantRepository struct {
	pool *pgxpool.Pool
	uow  *db.UnitOfWork
}

func NewParticipantRepository(pool *pgxpool.Pool, uow *db.UnitOfWork) *ParticipantRepository {
	return &ParticipantRepository{pool: pool, uow: uow}
}

func (r *ParticipantRepository) exec(ctx context.Context) interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, arguments ...any) pgx.Row
	Query(ctx context.Context, sql string, arguments ...any) (pgx.Rows, error)
} {
	if tx := r.uow.Tx(); tx != nil {
		return tx
	}
	return r.pool
}

func (r *ParticipantRepository) GetByCallAndUser(ctx context.Context, callID, userID string) (*entities.CallParticipant, error) {
	row := r.exec(ctx).QueryRow(ctx,
		`SELECT call_id, user_id, role, joined_at, left_at, duration_sec,
				audio_enabled, video_enabled, screen_shared, connection_score, is_muted_by_host
		 FROM call_participants WHERE call_id = $1 AND user_id = $2 AND left_at IS NULL`,
		callID, userID)
	return scanParticipant(row)
}

func (r *ParticipantRepository) ListByCallID(ctx context.Context, callID string) ([]*entities.CallParticipant, error) {
	rows, err := r.exec(ctx).Query(ctx,
		`SELECT call_id, user_id, role, joined_at, left_at, duration_sec,
				audio_enabled, video_enabled, screen_shared, connection_score, is_muted_by_host
		 FROM call_participants WHERE call_id = $1 AND left_at IS NULL ORDER BY joined_at`, callID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var participants []*entities.CallParticipant
	for rows.Next() {
		p, err := scanParticipant(rows)
		if err != nil {
			return nil, err
		}
		participants = append(participants, p)
	}
	return participants, nil
}

func (r *ParticipantRepository) CountByCallID(ctx context.Context, callID string) (int, error) {
	var count int
	err := r.exec(ctx).QueryRow(ctx,
		`SELECT COUNT(*) FROM call_participants WHERE call_id = $1 AND left_at IS NULL`, callID).Scan(&count)
	return count, err
}

func (r *ParticipantRepository) Create(ctx context.Context, p *entities.CallParticipant) error {
	_, err := r.exec(ctx).Exec(ctx,
		`INSERT INTO call_participants (call_id, user_id, role, joined_at, audio_enabled, video_enabled, screen_shared, is_muted_by_host)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		p.CallID, p.UserID, string(p.Role), p.JoinedAt,
		p.AudioEnabled, p.VideoEnabled, p.ScreenShared, p.IsMutedByHost)
	return err
}

func (r *ParticipantRepository) Update(ctx context.Context, p *entities.CallParticipant) error {
	_, err := r.exec(ctx).Exec(ctx,
		`UPDATE call_participants SET left_at = $1, duration_sec = $2, audio_enabled = $3, video_enabled = $4,
				screen_shared = $5, is_muted_by_host = $6 WHERE call_id = $7 AND user_id = $8`,
		p.LeftAt, p.DurationSec, p.AudioEnabled, p.VideoEnabled, p.ScreenShared, p.IsMutedByHost, p.CallID, p.UserID)
	return err
}

func (r *ParticipantRepository) Delete(ctx context.Context, callID, userID string) error {
	_, err := r.exec(ctx).Exec(ctx,
		`DELETE FROM call_participants WHERE call_id = $1 AND user_id = $2`, callID, userID)
	return err
}

func (r *ParticipantRepository) UpdateAudio(ctx context.Context, callID, userID string, enabled bool) error {
	_, err := r.exec(ctx).Exec(ctx,
		`UPDATE call_participants SET audio_enabled = $1 WHERE call_id = $2 AND user_id = $3`,
		enabled, callID, userID)
	return err
}

func (r *ParticipantRepository) UpdateVideo(ctx context.Context, callID, userID string, enabled bool) error {
	_, err := r.exec(ctx).Exec(ctx,
		`UPDATE call_participants SET video_enabled = $1 WHERE call_id = $2 AND user_id = $3`,
		enabled, callID, userID)
	return err
}

func (r *ParticipantRepository) UpdateScreenShare(ctx context.Context, callID, userID string, shared bool) error {
	_, err := r.exec(ctx).Exec(ctx,
		`UPDATE call_participants SET screen_shared = $1 WHERE call_id = $2 AND user_id = $3`,
		shared, callID, userID)
	return err
}

func scanParticipant(row interface{ Scan(dest ...interface{}) error }) (*entities.CallParticipant, error) {
	var p entities.CallParticipant
	var leftAt *interface{}
	var connectionScore *float32

	err := row.Scan(
		&p.CallID, &p.UserID, &p.Role, &p.JoinedAt, &leftAt, &p.DurationSec,
		&p.AudioEnabled, &p.VideoEnabled, &p.ScreenShared, &connectionScore, &p.IsMutedByHost,
	)
	if err != nil {
		return nil, err
	}

	if connectionScore != nil {
		p.ConnectionScore = connectionScore
	}

	return &p, nil
}
