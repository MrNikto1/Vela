package repositories

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vela-platform/voice-video-service/internal/domain/entities"
	"github.com/vela-platform/voice-video-service/internal/infrastructure/db"
)

type CallRepository struct {
	pool *pgxpool.Pool
	uow  *db.UnitOfWork
}

func NewCallRepository(pool *pgxpool.Pool, uow *db.UnitOfWork) *CallRepository {
	return &CallRepository{pool: pool, uow: uow}
}

func (r *CallRepository) exec(ctx context.Context) interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, arguments ...any) pgx.Row
	Query(ctx context.Context, sql string, arguments ...any) (pgx.Rows, error)
} {
	if tx := r.uow.Tx(); tx != nil {
		return tx
	}
	return r.pool
}

func (r *CallRepository) GetByID(ctx context.Context, id string) (*entities.Call, error) {
	row := r.exec(ctx).QueryRow(ctx,
		`SELECT id, room_id, chat_id, call_type, status, initiator_id, quality_mode, max_participants,
				started_at, ended_at, duration_sec, deleted_at, created_at
		 FROM calls WHERE id = $1 AND deleted_at IS NULL`, id)
	return scanCall(row)
}

func (r *CallRepository) GetByRoomID(ctx context.Context, roomID string) (*entities.Call, error) {
	row := r.exec(ctx).QueryRow(ctx,
		`SELECT id, room_id, chat_id, call_type, status, initiator_id, quality_mode, max_participants,
				started_at, ended_at, duration_sec, deleted_at, created_at
		 FROM calls WHERE room_id = $1 AND deleted_at IS NULL`, roomID)
	return scanCall(row)
}

func (r *CallRepository) GetActiveByChannelID(ctx context.Context, channelID string) (*entities.Call, error) {
	row := r.exec(ctx).QueryRow(ctx,
		`SELECT id, room_id, chat_id, call_type, status, initiator_id, quality_mode, max_participants,
				started_at, ended_at, duration_sec, deleted_at, created_at
		 FROM calls WHERE chat_id = $1 AND status = 'active' AND deleted_at IS NULL
		 ORDER BY created_at DESC LIMIT 1`, channelID)
	return scanCall(row)
}

func (r *CallRepository) Create(ctx context.Context, call *entities.Call) error {
	row := r.exec(ctx).QueryRow(ctx,
		`INSERT INTO calls (room_id, chat_id, call_type, status, initiator_id, quality_mode, max_participants, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		 RETURNING id`,
		call.RoomID, call.ChatID, string(call.CallType), string(call.Status),
		call.InitiatorID, string(call.QualityMode), call.MaxParticipants, call.CreatedAt)
	return row.Scan(&call.ID)
}

func (r *CallRepository) Update(ctx context.Context, call *entities.Call) error {
	_, err := r.exec(ctx).Exec(ctx,
		`UPDATE calls SET status = $1, started_at = $2, ended_at = $3, duration_sec = $4, quality_mode = $5
		 WHERE id = $6`,
		string(call.Status), call.StartedAt, call.EndedAt, call.DurationSec, string(call.QualityMode), call.ID)
	return err
}

func (r *CallRepository) UpdateStatus(ctx context.Context, id string, status entities.CallStatus, endedAt *entities.Call) error {
	_, err := r.exec(ctx).Exec(ctx,
		`UPDATE calls SET status = $1 WHERE id = $2`, string(status), id)
	return err
}

func scanCall(row interface{ Scan(dest ...interface{}) error }) (*entities.Call, error) {
	var c entities.Call
	var chatID, deletedAt *string
	var startedAt, endedAt *time.Time

	err := row.Scan(
		&c.ID, &c.RoomID, &chatID, &c.CallType, &c.Status, &c.InitiatorID,
		&c.QualityMode, &c.MaxParticipants, &startedAt, &endedAt,
		&c.DurationSec, &deletedAt, &c.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	if chatID != nil {
		c.ChatID = chatID
	}
	c.StartedAt = startedAt
	c.EndedAt = endedAt

	return &c, nil
}
