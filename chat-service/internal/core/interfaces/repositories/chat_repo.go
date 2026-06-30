package repositories

// ChatRepository определяет интерфейс для работы с хранилищем чатов.
type ChatRepository interface {
	// Create создаёт новый чат.
	Create(chatID, name, description, ownerID string, chatType int) error
	// GetByID возвращает чат по ID.
	GetByID(chatID string) (*ChatRow, error)
	// GetMembers возвращает участников чата.
	GetMembers(chatID string) ([]MemberRow, error)
	// AddMember добавляет участника в чат.
	AddMember(chatID, userID string, role int) error
	// RemoveMember удаляет участника из чата.
	RemoveMember(chatID, userID string) error
	// Update обновляет метаданные чата.
	Update(chatID, name, description string) error
	// Delete помечает чат как удалённый.
	Delete(chatID string) error
	// GetUserChats возвращает список чатов пользователя.
	GetUserChats(userID string, limit, offset int) ([]ChatRow, error)
}

// ChatRow — проекция чата из БД.
type ChatRow struct {
	ID          string
	Name        string
	Description string
	ChatType    int
	AvatarURL   string
	OwnerID     string
	CreatedAt   int64
	UpdatedAt   int64
}

// MemberRow — проекция участника чата из БД.
type MemberRow struct {
	UserID    string
	Role      int
	JoinedAt  int64
	LeftAt    *int64
}