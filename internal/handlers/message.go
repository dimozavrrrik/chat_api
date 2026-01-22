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

type MessageHandler struct {
	messageRepo repository.MessageRepository
	chatRepo    repository.ChatRepository
}

func NewMessageHandler(messageRepo repository.MessageRepository, chatRepo repository.ChatRepository) *MessageHandler {
	return &MessageHandler{
		messageRepo: messageRepo,
		chatRepo:    chatRepo,
	}
}

type CreateMessageRequest struct {
	Text string `json:"text"`
}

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

	responseJSON(w, http.StatusCreated, message)
}

func validateText(text string) error {
	if text == "" {
		return fmt.Errorf("Сообщение не может быть пустым")
	}
	if len(text) < 1 || len(text) > 5000 {
		return fmt.Errorf("Неверная длинна текста")
	}
	return nil
}
