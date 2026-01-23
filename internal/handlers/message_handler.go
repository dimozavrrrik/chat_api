package handlers

import (
	"chat_api/internal/models"
	"chat_api/internal/repository"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

// MessageHandler - обработчик HTTP запросов
type MessageHandler struct {
	messageRepo repository.MessageRepository
	chatRepo    repository.ChatRepository
}

// NewMessageHandler - контсруктор для создания экземпляра MessageHandler
func NewMessageHandler(messageRepo repository.MessageRepository, chatRepo repository.ChatRepository) *MessageHandler {
	return &MessageHandler{
		messageRepo: messageRepo,
		chatRepo:    chatRepo,
	}
}

// CreateMessageRequest - структура для парсинга JSON тела запроса при создании сообщения
type CreateMessageRequest struct {
	Text string `json:"text"`
}

// CreateMEssage ручка для создания нового сообщения
func (h *MessageHandler) CreateMessage(w http.ResponseWriter, r *http.Request) {
	chatIDStr := chi.URLParam(r, "id")
	chatID, err := strconv.ParseUint(chatIDStr, 10, 32)
	if err != nil {
		responseErrorJSON(w, http.StatusBadRequest, "Неверный ID чата")
		return
	}

	// Проверяем существование чата
	_, err = h.chatRepo.GetByID(uint(chatID))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			responseErrorJSON(w, http.StatusNotFound, "Chat not found")
			return
		}
		log.Printf("Ошибка поиска чата: %v", err)
		responseErrorJSON(w, http.StatusInternalServerError, "Failed to create message")
		return
	}

	var req CreateMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responseErrorJSON(w, http.StatusBadRequest, "Неверное тело запроса")
		return
	}

	text := strings.TrimSpace(req.Text)
	if err := validateText(text); err != nil {
		responseErrorJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	message := models.Message{
		ChatID: uint(chatID),
		Text:   text,
	}

	if err := h.messageRepo.Create(&message); err != nil {
		log.Printf("Ошибка создания сообщения: %v", err)
		responseErrorJSON(w, http.StatusInternalServerError, "Ошибка создания сообщения")
		return
	}

	response := map[string]interface{}{
		"id":         message.ID,
		"chat_id":    message.ChatID,
		"text":       message.Text,
		"created_at": message.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	responseJSON(w, http.StatusCreated, response)

}

// validateText вспомогательная функция для проверки текста сообщения
func validateText(text string) error {
	if text == "" {
		return fmt.Errorf("Сообщение не может быть пустым")
	}
	if len(text) > 5000 {
		return fmt.Errorf("Неверная длинна текста")
	}
	return nil
}
