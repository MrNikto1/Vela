package repositories

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vela-platform/notification-service/internal/domain/entities"
	"github.com/vela-platform/notification-service/internal/infrastructure/db"
)

type NotificationRepository struct {
	pool *pgxpool.Pool
	uow  *db.UnitOfWork
}

func NewNotificationRepository(pool *pgxpool.Pool, uow *db.UnitOfWork) *NotificationRepository {
	return &NotificationRepository{pool: pool, uow: uow}
}

func (r *NotificationRepository) exec(ctx context.Context) interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, arguments ...any) pgx.Row
	Query(ctx context.Context, sql string, arguments ...any) (pgx.Rows, error)
} {
	if tx := r.uow.Tx(); tx != nil {
		return tx
	}
	return r.pool
}

func (r *NotificationRepository) GetByID(ctx context.Context, id string) (*entities.Notification, error) {
	row := r.exec(ctx).QueryRow(ctx,
		`SELECT id, user_id, title, body, channel, status, event_type, reference_id, metadata, created_at, sent_at, read_at, failed_at, failure_msg
		 FROM notifications WHERE id = $1`, id)

	return scanNotification(row)
}

func (r *NotificationRepository) ListByUserID(ctx context.Context, userID string, limit, offset int) ([]*entities.Notification, error) {
	rows, err := r.exec(ctx).Query(ctx,
		`SELECT id, user_id, title, body, channel, status, event_type, reference_id, metadata, created_at, sent_at, read_at, failed_at, failure_msg
		 FROM notifications WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notifications []*entities.Notification
	for rows.Next() {
		n, err := scanNotification(rows)
		if err != nil {
			return nil, err
		}
		notifications = append(notifications, n)
	}
	return notifications, nil
}

func (r *NotificationRepository) ListByUserIDAndChannel(ctx context.Context, userID string, channel entities.NotificationChannel, limit, offset int) ([]*entities.Notification, error) {
	rows, err := r.exec(ctx).Query(ctx,
		`SELECT id, user_id, title, body, channel, status, event_type, reference_id, metadata, created_at, sent_at, read_at, failed_at, failure_msg
		 FROM notifications WHERE user_id = $1 AND channel = $2 ORDER BY created_at DESC LIMIT $3 OFFSET $4`,
		userID, string(channel), limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notifications []*entities.Notification
	for rows.Next() {
		n, err := scanNotification(rows)
		if err != nil {
			return nil, err
		}
		notifications = append(notifications, n)
	}
	return notifications, nil
}

func (r *NotificationRepository) Create(ctx context.Context, notification *entities.Notification) error {
	metadataJSON, _ := json.Marshal(notification.Metadata)

	row := r.exec(ctx).QueryRow(ctx,
		`INSERT INTO notifications (user_id, title, body, channel, status, event_type, reference_id, metadata, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		 RETURNING id`,
		notification.UserID, notification.Title, notification.Body, string(notification.Channel),
		string(notification.Status), notification.EventType, notification.ReferenceID, metadataJSON, notification.CreatedAt)

	return row.Scan(&notification.ID)
}

func (r *NotificationRepository) UpdateStatus(ctx context.Context, id string, status entities.NotificationStatus) error {
	now := time.Now().UTC()

	switch status {
	case entities.StatusSent:
		_, err := r.exec(ctx).Exec(ctx,
			`UPDATE notifications SET status = $1, sent_at = $2 WHERE id = $3`,
			string(status), now, id)
		return err
	case entities.StatusRead:
		_, err := r.exec(ctx).Exec(ctx,
			`UPDATE notifications SET status = $1, read_at = $2 WHERE id = $3`,
			string(status), now, id)
		return err
	default:
		_, err := r.exec(ctx).Exec(ctx,
			`UPDATE notifications SET status = $1 WHERE id = $2`,
			string(status), id)
		return err
	}
}

func (r *NotificationRepository) MarkAsRead(ctx context.Context, id string) error {
	_, err := r.exec(ctx).Exec(ctx,
		`UPDATE notifications SET status = 'read', read_at = NOW() WHERE id = $1 AND status != 'read'`, id)
	return err
}

func (r *NotificationRepository) MarkAllAsRead(ctx context.Context, userID string) (int64, error) {
	tag, err := r.exec(ctx).Exec(ctx,
		`UPDATE notifications SET status = 'read', read_at = NOW() WHERE user_id = $1 AND status != 'read'`, userID)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func (r *NotificationRepository) CountUnreadByUserID(ctx context.Context, userID string) (int, error) {
	var count int
	err := r.exec(ctx).QueryRow(ctx,
		`SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND status != 'read'`, userID).Scan(&count)
	return count, err
}

func scanNotification(row interface{ Scan(dest ...interface{}) error }) (*entities.Notification, error) {
	var n entities.Notification
	var metadataJSON []byte
	var sentAt, readAt, failedAt *time.Time
	var failureMsg *string

	err := row.Scan(
		&n.ID, &n.UserID, &n.Title, &n.Body, &n.Channel, &n.Status,
		&n.EventType, &n.ReferenceID, &metadataJSON, &n.CreatedAt,
		&sentAt, &readAt, &failedAt, &failureMsg,
	)
	if err != nil {
		return nil, err
	}

	if metadataJSON != nil {
		json.Unmarshal(metadataJSON, &n.Metadata)
	}
	n.SentAt = sentAt
	n.ReadAt = readAt
	n.FailedAt = failedAt
	n.FailureMsg = failureMsg

	return &n, nil
}
