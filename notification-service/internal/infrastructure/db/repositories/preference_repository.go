package repositories

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vela-platform/notification-service/internal/domain/entities"
	"github.com/vela-platform/notification-service/internal/infrastructure/db"
)

type PreferenceRepository struct {
	pool *pgxpool.Pool
	uow  *db.UnitOfWork
}

func NewPreferenceRepository(pool *pgxpool.Pool, uow *db.UnitOfWork) *PreferenceRepository {
	return &PreferenceRepository{pool: pool, uow: uow}
}

func (r *PreferenceRepository) GetByUserID(ctx context.Context, userID string) (*entities.NotificationPreference, error) {
	var p entities.NotificationPreference
	var eventTypesJSON []byte

	err := r.pool.QueryRow(ctx,
		`SELECT user_id, in_app_notifications, event_types, quiet_hours_start, quiet_hours_end, updated_at
		 FROM notification_preferences WHERE user_id = $1`, userID).Scan(
		&p.UserID, &p.InAppNotifications,
		&eventTypesJSON, &p.QuietHoursStart, &p.QuietHoursEnd, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}

	if eventTypesJSON != nil {
		json.Unmarshal(eventTypesJSON, &p.EventTypes)
	}

	return &p, nil
}

func (r *PreferenceRepository) Upsert(ctx context.Context, preference *entities.NotificationPreference) error {
	eventTypesJSON, _ := json.Marshal(preference.EventTypes)

	_, err := r.pool.Exec(ctx,
		`INSERT INTO notification_preferences (user_id, in_app_notifications, event_types, quiet_hours_start, quiet_hours_end, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 ON CONFLICT (user_id) DO UPDATE SET
		   in_app_notifications = EXCLUDED.in_app_notifications,
		   event_types = EXCLUDED.event_types,
		   quiet_hours_start = EXCLUDED.quiet_hours_start,
		   quiet_hours_end = EXCLUDED.quiet_hours_end,
		   updated_at = EXCLUDED.updated_at`,
		preference.UserID, preference.InAppNotifications, eventTypesJSON,
		preference.QuietHoursStart, preference.QuietHoursEnd, preference.UpdatedAt)

	return err
}
