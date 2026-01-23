package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"chat_api/internal/models"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

type mockMessageRepo struct {
	createFn  func(message *models.Message) error
	getByIDFn func(id uint) (*models.Message, error)
}

func (m *mockMessageRepo) Create(message *models.Message) error {
	return m.createFn(message)
}
func (m *mockMessageRepo) GetByID(id uint) (*models.Message, error) {
	return m.getByIDFn(id)
}

func TestMessageHandler_CreateMessage_ChatNotFound(t *testing.T) {
	chatRepo := &mockChatRepo{
		getByIDFn: func(id uint) (*models.Chat, error) {
			return nil, gorm.ErrRecordNotFound
		},
	}
	msgRepo := &mockMessageRepo{
		createFn: func(message *models.Message) error {
			t.Fatalf("Create should not be called when chat not found")
			return nil
		},
	}

	h := NewMessageHandler(msgRepo, chatRepo)

	body, _ := json.Marshal(map[string]string{"text": "Hello"})
	req := httptest.NewRequest(http.MethodPost, "/chats/123/messages/", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	r := chi.NewRouter()
	r.Post("/chats/{id}/messages/", h.CreateMessage)
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusNotFound, rec.Code, rec.Body.String())
	}
}

func TestMessageHandler_CreateMessage_Success(t *testing.T) {
	chatRepo := &mockChatRepo{
		getByIDFn: func(id uint) (*models.Chat, error) {
			return &models.Chat{ID: id, Title: "ok"}, nil
		},
	}
	msgRepo := &mockMessageRepo{
		createFn: func(message *models.Message) error {
			if message.ChatID != 7 {
				return errors.New("wrong chat_id")
			}
			if message.Text != "Hi" {
				return errors.New("wrong text")
			}
			message.ID = 55
			message.CreatedAt = time.Date(2026, 1, 23, 12, 0, 0, 0, time.UTC)
			return nil
		},
	}

	h := NewMessageHandler(msgRepo, chatRepo)

	body, _ := json.Marshal(map[string]string{"text": " Hi "})
	req := httptest.NewRequest(http.MethodPost, "/chats/7/messages/", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	r := chi.NewRouter()
	r.Post("/chats/{id}/messages/", h.CreateMessage)
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusCreated, rec.Code, rec.Body.String())
	}

	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response: %v, body=%s", err, rec.Body.String())
	}
	if got["id"] != float64(55) {
		t.Fatalf("expected id=55, got=%v", got["id"])
	}
	if got["chat_id"] != float64(7) {
		t.Fatalf("expected chat_id=7, got=%v", got["chat_id"])
	}
	if got["text"] != "Hi" {
		t.Fatalf("expected text=Hi, got=%v", got["text"])
	}
}
