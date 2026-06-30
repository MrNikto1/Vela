package postgres

import (
	"database/sql"
	"time"

	"github.com/vela-platform/chat-service/internal/core/errors"
	"github.com/vela-platform/chat-service/internal/core/interfaces/repositories"
)

// ChatRepository — реализация ChatRepository на PostgreSQL.
type ChatRepository struct {
	db *sql.DB
}

// NewChatRepository создаёт новый ChatRepository.
func NewChatRepository(db *sql.DB) repositories.ChatRepository {
	return &ChatRepository{db: db}
}

// Create создаёт новый чат.
func (r *ChatRepository) Create(chatID, name, description, ownerID string, chatType int) error {
	query := `
		INSERT INTO chats (id, name, description, chat_type, owner_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.db.Exec(query, chatID, name, description, chatType, ownerID, time.Now().UTC(), time.Now().UTC())
	if err != nil {
		return errors.Wrap(err, "DB_CREATE_FAILED", "failed to create chat")
	}
	return nil
}

// GetByID возвращает чат по ID.
func (r *ChatRepository) GetByID(chatID string) (*repositories.ChatRow, error) {
	query := `SELECT id, name, description, chat_type, COALESCE(avatar_url, ''), owner_id, created_at, updated_at FROM chats WHERE id = $1`
	row := r.db.QueryRow(query, chatID)

	var cr repositories.ChatRow
	var createdAt, updatedAt time.Time
	if err := row.Scan(&cr.ID, &cr.Name, &cr.Description, &cr.ChatType, &cr.AvatarURL, &cr.OwnerID, &createdAt, &updatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("NOT_FOUND", "chat not found")
		}
		return nil, errors.Wrap(err, "DB_GET_FAILED", "failed to get chat")
	}
	cr.CreatedAt = createdAt.Unix()
	cr.UpdatedAt = updatedAt.Unix()
	return &cr, nil
}

// GetMembers возвращает участников чата.
func (r *ChatRepository) GetMembers(chatID string) ([]repositories.MemberRow, error) {
	query := `SELECT user_id, role, joined_at, left_at FROM chat_members WHERE chat_id = $1 AND left_at IS NULL`
	rows, err := r.db.Query(query, chatID)
	if err != nil {
		return nil, errors.Wrap(err, "DB_QUERY_FAILED", "failed to get members")
	}
	defer rows.Close()

	var members []repositories.MemberRow
	for rows.Next() {
		var m repositories.MemberRow
		var joinedAt time.Time
		if err := rows.Scan(&m.UserID, &m.Role, &joinedAt, &m.LeftAt); err != nil {
			return nil, errors.Wrap(err, "DB_SCAN_FAILED", "failed to scan member row")
		}
		m.JoinedAt = joinedAt.Unix()
		members = append(members, m)
	}
	return members, nil
}

// AddMember добавляет участника в чат.
func (r *ChatRepository) AddMember(chatID, userID string, role int) error {
	query := `INSERT INTO chat_members (chat_id, user_id, role, joined_at) VALUES ($1, $2, $3, $4)`
	_, err := r.db.Exec(query, chatID, userID, role, time.Now().UTC())
	if err != nil {
		return errors.Wrap(err, "DB_INSERT_FAILED", "failed to add member")
	}
	return nil
}

// RemoveMember удаляет участника из чата.
func (r *ChatRepository) RemoveMember(chatID, userID string) error {
	query := `UPDATE chat_members SET left_at = $3 WHERE chat_id = $1 AND user_id = $2 AND left_at IS NULL`
	_, err := r.db.Exec(query, chatID, userID, time.Now().UTC())
	if err != nil {
		return errors.Wrap(err, "DB_UPDATE_FAILED", "failed to remove member")
	}
	return nil
}

// Update обновляет метаданные чата.
func (r *ChatRepository) Update(chatID, name, description string) error {
	query := `UPDATE chats SET name = $2, description = $3, updated_at = $4 WHERE id = $1`
	_, err := r.db.Exec(query, chatID, name, description, time.Now().UTC())
	if err != nil {
		return errors.Wrap(err, "DB_UPDATE_FAILED", "failed to update chat")
	}
	return nil
}

// Delete помечает чат как удалённый.
func (r *ChatRepository) Delete(chatID string) error {
	query := `UPDATE chats SET deleted_at = $2 WHERE id = $1`
	_, err := r.db.Exec(query, chatID, time.Now().UTC())
	if err != nil {
		return errors.Wrap(err, "DB_DELETE_FAILED", "failed to delete chat")
	}
	return nil
}

// GetUserChats возвращает список чатов пользователя.
func (r *ChatRepository) GetUserChats(userID string, limit, offset int) ([]repositories.ChatRow, error) {
	query := `
		SELECT c.id, c.name, c.description, c.chat_type, COALESCE(c.avatar_url, ''), c.owner_id, c.created_at, c.updated_at
		FROM chats c
		INNER JOIN chat_members cm ON cm.chat_id = c.id
		WHERE cm.user_id = $1 AND cm.left_at IS NULL AND c.deleted_at IS NULL
		ORDER BY c.updated_at DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.db.Query(query, userID, limit, offset)
	if err != nil {
		return nil, errors.Wrap(err, "DB_QUERY_FAILED", "failed to get user chats")
	}
	defer rows.Close()

	var chats []repositories.ChatRow
	for rows.Next() {
		var cr repositories.ChatRow
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&cr.ID, &cr.Name, &cr.Description, &cr.ChatType, &cr.AvatarURL, &cr.OwnerID, &createdAt, &updatedAt); err != nil {
			return nil, errors.Wrap(err, "DB_SCAN_FAILED", "failed to scan chat row")
		}
		cr.CreatedAt = createdAt.Unix()
		cr.UpdatedAt = updatedAt.Unix()
		chats = append(chats, cr)
	}
	return chats, nil
}