package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"chat_api/internal/models"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type mockChatRepo struct {
	createFn              func(chat *models.Chat) error
	getByIDFn             func(id uint) (*models.Chat, error)
	getByIDWithMessagesFn func(id uint, limit int) (*models.Chat, error)
	deleteFn              func(id uint) error
}

func (m *mockChatRepo) Create(chat *models.Chat) error {
	return m.createFn(chat)
}
func (m *mockChatRepo) GetByID(id uint) (*models.Chat, error) {
	return m.getByIDFn(id)
}
func (m *mockChatRepo) GetByIDWithMessages(id uint, limit int) (*models.Chat, error) {
	return m.getByIDWithMessagesFn(id, limit)
}
func (m *mockChatRepo) Delete(id uint) error {
	return m.deleteFn(id)
}

func TestChatHandler_CreateChat_Success(t *testing.T) {
	repo := &mockChatRepo{
		createFn: func(chat *models.Chat) error {
			chat.ID = 1
			chat.CreatedAt = time.Date(2026, 1, 23, 12, 0, 0, 0, time.UTC)
			return nil
		},
	}
	h := NewChatHandler(repo)

	body, _ := json.Marshal(map[string]string{"title": " General "})
	req := httptest.NewRequest(http.MethodPost, "/chats/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Post("/chats/", h.CreateChat)
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusCreated, rec.Code, rec.Body.String())
	}

	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response: %v, body=%s", err, rec.Body.String())
	}
	if got["id"] != float64(1) {
		t.Fatalf("expected id=1, got=%v", got["id"])
	}
	if got["title"] != "General" {
		t.Fatalf("expected title=General, got=%v", got["title"])
	}
}

func TestChatHandler_GetChat_Success(t *testing.T) {
	repo := &mockChatRepo{
		getByIDWithMessagesFn: func(id uint, limit int) (*models.Chat, error) {
			if id != 7 {
				t.Fatalf("expected id=7, got=%d", id)
			}
			if limit != 10 {
				t.Fatalf("expected limit=10, got=%d", limit)
			}
			return &models.Chat{
				ID:        7,
				Title:     "A",
				CreatedAt: time.Date(2026, 1, 23, 12, 0, 0, 0, time.UTC),
				Messages: []models.Message{
					{ID: 1, ChatID: 7, Text: "hi", CreatedAt: time.Date(2026, 1, 23, 12, 1, 0, 0, time.UTC)},
				},
			}, nil
		},
	}
	h := NewChatHandler(repo)

	req := httptest.NewRequest(http.MethodGet, "/chats/7?limit=10", nil)
	rec := httptest.NewRecorder()

	r := chi.NewRouter()
	r.Get("/chats/{id}", h.GetChat)
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}
}
