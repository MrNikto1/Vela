package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vela-platform/user-profile-service/internal/domain/entities"
	"github.com/vela-platform/user-profile-service/internal/infrastructure/db"
)

type FriendRepository struct {
	pool *pgxpool.Pool
	uow  *db.UnitOfWork
}

func NewFriendRepository(pool *pgxpool.Pool, uow *db.UnitOfWork) *FriendRepository {
	return &FriendRepository{pool: pool, uow: uow}
}

func (r *FriendRepository) getQuerier(ctx context.Context) interface {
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

func (r *FriendRepository) GetByUserAndFriend(ctx context.Context, userID, friendID string) (*entities.Friend, error) {
	q := r.getQuerier(ctx)
	row := q.QueryRow(ctx, `SELECT user_id, friend_id, status, created_at, updated_at FROM friends WHERE (user_id = $1 AND friend_id = $2) OR (user_id = $2 AND friend_id = $1)`, userID, friendID)
	var f entities.Friend
	err := row.Scan(&f.UserID, &f.FriendID, &f.Status, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *FriendRepository) ListByUserID(ctx context.Context, userID string, status entities.FriendStatus) ([]*entities.Friend, error) {
	q := r.getQuerier(ctx)
	rows, err := q.Query(ctx, `SELECT user_id, friend_id, status, created_at, updated_at FROM friends WHERE (user_id = $1 OR friend_id = $1) AND status = $2 ORDER BY created_at DESC`, userID, string(status))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var friends []*entities.Friend
	for rows.Next() {
		var f entities.Friend
		if err := rows.Scan(&f.UserID, &f.FriendID, &f.Status, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		friends = append(friends, &f)
	}
	if friends == nil {
		friends = []*entities.Friend{}
	}
	return friends, nil
}

func (r *FriendRepository) ListFriendIDs(ctx context.Context, userID string) ([]string, error) {
	q := r.getQuerier(ctx)
	rows, err := q.Query(ctx, `SELECT CASE WHEN user_id = $1 THEN friend_id ELSE user_id END FROM friends WHERE (user_id = $1 OR friend_id = $1) AND status = 'accepted'`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if ids == nil {
		ids = []string{}
	}
	return ids, nil
}

func (r *FriendRepository) Create(ctx context.Context, friend *entities.Friend) error {
	q := r.getQuerier(ctx)
	_, err := q.Query(ctx, `INSERT INTO friends (user_id, friend_id, status, created_at, updated_at) VALUES ($1,$2,$3,$4,$5)`,
		friend.UserID, friend.FriendID, string(friend.Status), friend.CreatedAt, friend.UpdatedAt)
	return err
}

func (r *FriendRepository) Update(ctx context.Context, friend *entities.Friend) error {
	q := r.getQuerier(ctx)
	_, err := q.Query(ctx, `UPDATE friends SET status=$1, updated_at=$2 WHERE user_id=$3 AND friend_id=$4`,
		string(friend.Status), friend.UpdatedAt, friend.UserID, friend.FriendID)
	return err
}

func (r *FriendRepository) Delete(ctx context.Context, userID, friendID string) error {
	q := r.getQuerier(ctx)
	_, err := q.Query(ctx, `DELETE FROM friends WHERE (user_id = $1 AND friend_id = $2) OR (user_id = $2 AND friend_id = $1)`, userID, friendID)
	return err
}
