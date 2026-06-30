package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/vela-platform/chat-service/internal/application/dto"
	chatUC "github.com/vela-platform/chat-service/internal/application/usecases/chat"
)

type mockLogger struct {
	debugFn func(msg string, args ...interface{})
	errorFn func(msg string, args ...interface{})
}

func (m *mockLogger) Debug(msg string, args ...interface{}) { m.debugFn(msg, args...) }
func (m *mockLogger) Error(msg string, args ...interface{}) { m.errorFn(msg, args...) }

type mockCreateChat struct {
	executeFn func(ctx context.Context, input chatUC.CreateChatInput) (*dto.ChatResponse, error)
}

func (m *mockCreateChat) Execute(ctx context.Context, input chatUC.CreateChatInput) (*dto.ChatResponse, error) {
	return m.executeFn(ctx, input)
}

func setupTest() (*gin.Engine, *mockCreateChat) {
	gin.SetMode(gin.TestMode)
	logger := &mockLogger{
		debugFn: func(msg string, args ...interface{}) {},
		errorFn: func(msg string, args ...interface{}) {},
	}
	mockUC := &mockCreateChat{}
	handler := NewChatHandler(mockUC, nil, nil, nil, logger)
	r := gin.New()
	api := r.Group("/api/v1")
	api.Use(func(c *gin.Context) {
		c.Set("userID", "user-1")
		c.Next()
	})
	handler.RegisterRoutes(api)
	return r, mockUC
}

func TestCreateChat_ValidationError(t *testing.T) {
	r, _ := setupTest()
	w := httptest.NewRecorder()
	body := strings.NewReader(`{"type":"invalid"}`)
	req, _ := http.NewRequest("POST", "/api/v1/chats", body)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestCreateChat_UseCaseError(t *testing.T) {
	r, mockUC := setupTest()
	mockUC.executeFn = func(_ context.Context, _ chatUC.CreateChatInput) (*dto.ChatResponse, error) {
		return nil, errors.New("validation failed")
	}
	w := httptest.NewRecorder()
	body := strings.NewReader(`{"type":"group","name":"test","members":["user-2"]}`)
	req, _ := http.NewRequest("POST", "/api/v1/chats", body)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestCreateChat_Success(t *testing.T) {
	r, mockUC := setupTest()
	mockUC.executeFn = func(_ context.Context, input chatUC.CreateChatInput) (*dto.ChatResponse, error) {
		return &dto.ChatResponse{
			ID:   "chat-new",
			Name: input.Name,
		}, nil
	}
	w := httptest.NewRecorder()
	body := strings.NewReader(`{"type":"group","name":"test-group","members":["user-2"]}`)
	req, _ := http.NewRequest("POST", "/api/v1/chats", body)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", w.Code)
	}
	var resp dto.ChatResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if resp.ID != "chat-new" {
		t.Fatalf("expected chat-new, got %s", resp.ID)
	}
	if resp.Name != "test-group" {
		t.Fatalf("expected test-group, got %s", resp.Name)
	}
}
