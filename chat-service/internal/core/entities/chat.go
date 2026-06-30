package entities

import (
	"time"

	"github.com/google/uuid"
)

// ChatType определяет тип чата.
type ChatType int

const (
	ChatTypeDirect   ChatType = iota // Личная переписка (1-on-1)
	ChatTypeGroup                     // Групповой чат
	ChatTypeChannel                   // Канал (вещание)
)

// Chat представляет сущность чата.
type Chat struct {
	id          string
	name        string
	description string
	chatType    ChatType
	avatarURL   string
	ownerID     string
	members     []Participant
	createdAt   time.Time
	updatedAt   time.Time
}

// Participant — участник чата.
type Participant struct {
	userID    string
	role      ParticipantRole
	joinedAt  time.Time
	leftAt    *time.Time
}

// ParticipantRole определяет роль участника.
type ParticipantRole int

const (
	RoleMember  ParticipantRole = iota // Обычный участник
	RoleAdmin                          // Администратор
	RoleOwner                          // Владелец
	RoleMuted                          // Замьюченный
	RoleBanned                         // Забаненный
)

// NewChat создаёт новый чат.
func NewChat(params ChatParams) (*Chat, error) {
	if params.OwnerID == "" {
		return nil, ErrEmptyOwnerID
	}
	if params.ChatType == ChatTypeDirect && len(params.MemberIDs) != 2 {
		return nil, ErrDirectChatRequiresTwoMembers
	}

	chat := &Chat{
		id:          uuid.New().String(),
		name:        params.Name,
		description: params.Description,
		chatType:    params.ChatType,
		avatarURL:   params.AvatarURL,
		ownerID:     params.OwnerID,
		createdAt:   time.Now().UTC(),
		updatedAt:   time.Now().UTC(),
	}

	// Добавляем участников
	for _, memberID := range params.MemberIDs {
		chat.members = append(chat.members, Participant{
			userID:   memberID,
			role:     RoleMember,
			joinedAt: time.Now().UTC(),
		})
	}

	// Владелец всегда первый участник с ролью Owner
	chat.members = append([]Participant{{
		userID:   params.OwnerID,
		role:     RoleOwner,
		joinedAt: time.Now().UTC(),
	}}, chat.members...)

	return chat, nil
}

// AddMember добавляет участника в чат.
func (c *Chat) AddMember(userID string) error {
	if c.isMember(userID) {
		return ErrAlreadyMember
	}
	c.members = append(c.members, Participant{
		userID:   userID,
		role:     RoleMember,
		joinedAt: time.Now().UTC(),
	})
	c.updatedAt = time.Now().UTC()
	return nil
}

// RemoveMember удаляет участника из чата.
func (c *Chat) RemoveMember(userID string) error {
	for i, m := range c.members {
		if m.userID == userID {
			now := time.Now().UTC()
			c.members[i].leftAt = &now
			c.updatedAt = now
			return nil
		}
	}
	return ErrMemberNotFound
}

// GetMembers возвращает активных участников.
func (c *Chat) GetMembers() []Participant {
	var active []Participant
	for _, m := range c.members {
		if m.leftAt == nil {
			active = append(active, m)
		}
	}
	return active
}

// GetID возвращает ID чата.
func (c *Chat) GetID() string { return c.id }

// GetName возвращает имя чата.
func (c *Chat) GetName() string { return c.name }

// GetOwnerID возвращает ID владельца.
func (c *Chat) GetOwnerID() string { return c.ownerID }

// GetChatType возвращает тип чата.
func (c *Chat) GetChatType() ChatType { return c.chatType }

// IsMember проверяет, является ли пользователь участником.
// GetDescription — заглушка (поле description не экспортируется).
func (c *Chat) GetDescription() string { return c.description }

// GetAvatarURL returns the chat's avatar URL.
func (c *Chat) GetAvatarURL() string { return c.avatarURL }

// GetCreatedAt returns the chat's creation time.
func (c *Chat) GetCreatedAt() time.Time { return c.createdAt }

// GetUpdatedAt returns the chat's last update time.
func (c *Chat) GetUpdatedAt() time.Time { return c.updatedAt }

// GetUserID возвращает ID участника.
func (p Participant) GetUserID() string { return p.userID }

// GetRole возвращает роль участника.
func (p Participant) GetRole() ParticipantRole { return p.role }

// GetJoinedAt возвращает время присоединения.
func (p Participant) GetJoinedAt() time.Time { return p.joinedAt }

func (c *Chat) isMember(userID string) bool {
	for _, m := range c.members {
		if m.userID == userID && m.leftAt == nil {
			return true
		}
	}
	return false
}

// --- Params & Errors ---

type ChatParams struct {
	Name        string
	Description string
	ChatType    ChatType
	AvatarURL   string
	OwnerID     string
	MemberIDs   []string
}

var (
	ErrEmptyOwnerID              = entitiesError("owner ID cannot be empty")
	ErrDirectChatRequiresTwoMembers = entitiesError("direct chat requires exactly 2 members")
	ErrAlreadyMember             = entitiesError("user is already a member")
	ErrMemberNotFound            = entitiesError("member not found in chat")
)

func entitiesError(msg string) error {
	return &entityError{msg: msg}
}

type entityError struct {
	msg string
}

func (e *entityError) Error() string {
	return e.msg
}