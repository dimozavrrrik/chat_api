package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"chat_api/internal/models"
	"chat_api/internal/repository"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

// Обрабатывает HTTP запросы для чатов
type ChatHandler struct {
	chatRepo repository.ChatRepository
}

// Создает новый экземпляр ChatHandler
func NewChatHandler(chatRepo repository.ChatRepository) *ChatHandler {
	return &ChatHandler{
		chatRepo: chatRepo,
	}
}

// Запрос на создание чата
type CreateChatRequest struct {
	Title string `json:"title"`
}

// Ответ с созданным чатом
type CreateChatResponse struct {
	ID        uint   `json:"id"`
	Title     string `json:"title"`
	CreatedAt string `json:"created_at"`
}

func (h *ChatHandler) CreateChat(w http.ResponseWriter, r *http.Request) {
	var req CreateChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responseErrorJSON(w, http.StatusBadRequest, "Неверное тело запроса")
		return
	}
	title := strings.TrimSpace(req.Title)
	if err := validateTitle(title); err != nil {
		responseErrorJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	chat := models.Chat{
		Title: title,
	}
	if err := h.chatRepo.Create(&chat); err != nil {
		log.Printf("Ошибка создания чата: %v", err)
		responseErrorJSON(w, http.StatusInternalServerError, "Ошибка создания чата")
		return
	}
	responseJSON(w, http.StatusCreated, CreateChatResponse{
		ID:        chat.ID,
		Title:     chat.Title,
		CreatedAt: chat.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}

func (h *ChatHandler) GetChat(w http.ResponseWriter, r *http.Request) {
	chatIDStr := chi.URLParam(r, "id")
	chatID, err := strconv.ParseUint(chatIDStr, 10, 32)
	if err != nil {
		responseErrorJSON(w, http.StatusBadRequest, "Неверный ID чата")
		return
	}

	limit := 20
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		parseLimit, err := strconv.Atoi(limitStr)
		if err == nil && parseLimit > 0 {
			if parseLimit > 100 {
				limit = 100
			} else {
				limit = parseLimit
			}
		}
	}

	chat, err := h.chatRepo.GetByIDWithMessages(uint(chatID), limit)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			responseErrorJSON(w, http.StatusNotFound, "Чат не найден")
			return
		}
		log.Printf("Ошибка поиска чата")
		responseErrorJSON(w, http.StatusInternalServerError, "Ошибка поиска чата")
		return
	}

	messages := make([]map[string]interface{}, len(chat.Messages))
	for i, msg := range chat.Messages {
		messages[i] = map[string]interface{}{
			"id":         msg.ID,
			"chat_id":    msg.ChatID,
			"text":       msg.Text,
			"created_at": msg.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
	}
	response := map[string]interface{}{
		"id":         chat.ID,
		"title":      chat.Title,
		"created_at": chat.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		"messages":   messages,
	}
	responseJSON(w, http.StatusOK, response)
}

func (h *ChatHandler) DeleteChat(w http.ResponseWriter, r *http.Request) {
	chatIDStr := chi.URLParam(r, "id")
	chatID, err := strconv.ParseUint(chatIDStr, 10, 32)
	if err != nil {
		responseErrorJSON(w, http.StatusBadRequest, "Неверный ID чата")
		return
	}

	if err := h.chatRepo.Delete(uint(chatID)); err != nil {
		if err == gorm.ErrRecordNotFound {
			responseErrorJSON(w, http.StatusNotFound, "Чат не найден")
			return
		}
		log.Printf("Ошибка удаления чата: %v", err)
		responseErrorJSON(w, http.StatusInternalServerError, "Ошибка удаления чата")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func validateTitle(title string) error {
	if title == "" {
		return fmt.Errorf("Title не может быть пустым")
	}
	if len(title) > 200 {
		return fmt.Errorf("Неверный размер Title")
	}
	return nil
}
