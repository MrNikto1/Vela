package handlers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vela-platform/chat-service/internal/application/dto"
	chatUC "github.com/vela-platform/chat-service/internal/application/usecases/chat"
	"github.com/vela-platform/chat-service/internal/core/entities"
)

// CreateChatUseCase — интерфейс use case создания чата.
type CreateChatUseCase interface {
	Execute(ctx context.Context, input chatUC.CreateChatInput) (*dto.ChatResponse, error)
}

// DeleteChatUseCase — интерфейс use case удаления чата.
type DeleteChatUseCase interface {
	Execute(ctx context.Context, chatID, requesterID string) error
}

// ChatMemberRemover — интерфейс удаления участника из чата.
type ChatMemberRemover interface {
	RemoveMember(chatID, userID string) error
}

// AddChatMemberUseCase — интерфейс добавления участника.
type AddChatMemberUseCase interface {
	Execute(ctx context.Context, chatID, userID, requesterID string, role int) (*dto.ChatResponse, error)
}

// ListChatsUseCase — интерфейс получения списка чатов пользователя.
type ListChatsUseCase interface {
	Execute(ctx context.Context, input chatUC.ListChatsInput) (*dto.ChatListResponse, error)
}

// ChatInfoProvider — интерфейс получения информации о чате.
type ChatInfoProvider interface {
	Execute(ctx context.Context, input chatUC.GetChatInfoInput) (*dto.ChatResponse, error)
}

// MembersProvider — интерфейс получения участников чата.
type MembersProvider interface {
	Execute(ctx context.Context, chatID string) ([]dto.Member, error)
}

// ChatHandler обрабатывает HTTP-запросы для чатов.
type ChatHandler struct {
	createChatUseCase     CreateChatUseCase
	listChatsUseCase      ListChatsUseCase
	getChatInfoUseCase    ChatInfoProvider
	addMemberUseCase      AddChatMemberUseCase
	getChatMembersUseCase MembersProvider
	deleteChatUseCase     DeleteChatUseCase
	chatMemberRemover     ChatMemberRemover
	logger interface {
		Debug(msg string, args ...interface{})
		Error(msg string, args ...interface{})
	}
}

// NewChatHandler создаёт новый ChatHandler.
func NewChatHandler(
	createChatUseCase CreateChatUseCase,
	listChatsUseCase ListChatsUseCase,
	getChatInfoUseCase ChatInfoProvider,
	addMemberUseCase AddChatMemberUseCase,
	getChatMembersUseCase MembersProvider,
	deleteChatUseCase DeleteChatUseCase,
	chatMemberRemover ChatMemberRemover,
	logger interface {
		Debug(msg string, args ...interface{})
		Error(msg string, args ...interface{})
	},
) *ChatHandler {
	return &ChatHandler{
		createChatUseCase:     createChatUseCase,
		listChatsUseCase:      listChatsUseCase,
		getChatInfoUseCase:    getChatInfoUseCase,
		addMemberUseCase:      addMemberUseCase,
		getChatMembersUseCase: getChatMembersUseCase,
		deleteChatUseCase:     deleteChatUseCase,
		chatMemberRemover:     chatMemberRemover,
		logger:                logger,
	}
}

// RegisterRoutes регистрирует маршруты чатов.
func (h *ChatHandler) RegisterRoutes(g *gin.RouterGroup) {
	g.GET("", h.listChats)
	g.POST("", h.createChat)
	g.GET("/:id", h.getChat)
	g.POST("/:id/members", h.addMember)
	g.DELETE("/:id/members/:memberID", h.removeMember)
	g.GET("/:id/members", h.listMembers)
	g.DELETE("/:id", h.deleteChat)
	g.POST("/:id/leave", h.leaveChat)
}

// listChats обработчик списка чатов пользователя.
func (h *ChatHandler) listChats(c *gin.Context) {
	userID := c.GetString("userID")

	if h.listChatsUseCase == nil {
		h.logger.Error("listChatsUseCase is not configured")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "use case not configured"})
		return
	}

	result, err := h.listChatsUseCase.Execute(c.Request.Context(), chatUC.ListChatsInput{
		UserID: userID,
	})
	if err != nil {
		h.logger.Error("failed to list chats", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// createChat обработчик создания чата.
func (h *ChatHandler) createChat(c *gin.Context) {
	userID := c.GetString("userID")

	var req struct {
		Type        string   `json:"type" binding:"required,oneof=direct group channel"`
		Name        string   `json:"name"`
		Description string   `json:"description"`
		Members     []string `json:"members"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var chatType entities.ChatType
	switch req.Type {
	case "direct":
		chatType = entities.ChatTypeDirect
	case "group":
		chatType = entities.ChatTypeGroup
	case "channel":
		chatType = entities.ChatTypeChannel
	default:
		chatType = entities.ChatTypeGroup
	}

	if h.createChatUseCase == nil {
		h.logger.Error("createChatUseCase is not configured")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "use case not configured"})
		return
	}

	result, err := h.createChatUseCase.Execute(c.Request.Context(), chatUC.CreateChatInput{
		Type:        chatType,
		Name:        req.Name,
		Description: req.Description,
		OwnerID:     userID,
		MemberIDs:   append([]string{userID}, req.Members...),
	})
	if err != nil {
		h.logger.Error("failed to create chat", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, result)
}

// getChat обработчик получения информации о чате.
func (h *ChatHandler) getChat(c *gin.Context) {
	chatID := c.Param("id")

	if h.getChatInfoUseCase == nil {
		h.logger.Error("getChatInfoUseCase is not configured")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "use case not configured"})
		return
	}

	result, err := h.getChatInfoUseCase.Execute(c.Request.Context(), chatUC.GetChatInfoInput{
		ChatID: chatID,
	})
	if err != nil {
		h.logger.Error("failed to get chat", "error", err)
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// addMember обработчик добавления участника.
func (h *ChatHandler) addMember(c *gin.Context) {
	chatID := c.Param("id")
	userID := c.GetString("userID")

	var req struct {
		UserID string `json:"user_id" binding:"required"`
		Role   string `json:"role"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	role := 0
	if h.addMemberUseCase == nil {
		h.logger.Error("addMemberUseCase is not configured")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "use case not configured"})
		return
	}

	result, err := h.addMemberUseCase.Execute(c.Request.Context(), chatID, req.UserID, userID, role)
	if err != nil {
		h.logger.Error("failed to add member", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// removeMember обработчик удаления участника.
func (h *ChatHandler) removeMember(c *gin.Context) {
	chatID := c.Param("id")
	memberID := c.Param("memberID")

	if h.chatMemberRemover == nil {
		h.logger.Error("chatMemberRemover is not configured")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	if err := h.chatMemberRemover.RemoveMember(chatID, memberID); err != nil {
		h.logger.Error("failed to remove member", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// listMembers обработчик списка участников.
func (h *ChatHandler) listMembers(c *gin.Context) {
	chatID := c.Param("id")

	if h.getChatMembersUseCase == nil {
		h.logger.Error("getChatMembersUseCase is not configured")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "use case not configured"})
		return
	}

	members, err := h.getChatMembersUseCase.Execute(c.Request.Context(), chatID)
	if err != nil {
		h.logger.Error("failed to list members", "error", err)
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"members": members})
}

// deleteChat обработчик удаления чата (для всех).
func (h *ChatHandler) deleteChat(c *gin.Context) {
	chatID := c.Param("id")
	userID := c.GetString("userID")

	if h.deleteChatUseCase == nil {
		h.logger.Error("deleteChatUseCase is not configured")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "use case not configured"})
		return
	}

	if err := h.deleteChatUseCase.Execute(c.Request.Context(), chatID, userID); err != nil {
		h.logger.Error("failed to delete chat", "error", err)
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// leaveChat обработчик выхода из чата (удалить у себя).
func (h *ChatHandler) leaveChat(c *gin.Context) {
	chatID := c.Param("id")
	userID := c.GetString("userID")

	if h.chatMemberRemover == nil {
		h.logger.Error("chatMemberRemover is not configured")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	if err := h.chatMemberRemover.RemoveMember(chatID, userID); err != nil {
		h.logger.Error("failed to leave chat", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
