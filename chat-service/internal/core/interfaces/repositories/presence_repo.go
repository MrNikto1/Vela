package repositories

// PresenceRepository определяет интерфейс для работы с присутствием пользователей.
type PresenceRepository interface {
	// SetOnline устанавливает пользователя онлайн.
	SetOnline(userID string) error
	// SetOffline устанавливает пользователя оффлайн.
	SetOffline(userID string) error
	// SetTyping устанавливает статус "печатает".
	SetTyping(userID, chatID string) error
	// IsOnline проверяет, онлайн ли пользователь.
	IsOnline(userID string) (bool, error)
	// GetLastSeen возвращает время последней активности.
	GetLastSeen(userID string) (int64, error)
	// GetOnlineUsers возвращает список онлайн-пользователей.
	GetOnlineUsers() ([]string, error)
	// RegisterSession регистрирует WS-сессию пользователя.
	RegisterSession(userID, sessionID string) error
	// UnregisterSession 注销WS-сеcсии.
	UnregisterSession(userID, sessionID string) error
	// GetUserSessions возвращает активные сессии пользователя.
	GetUserSessions(userID string) ([]string, error)
}