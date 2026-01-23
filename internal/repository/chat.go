package repository

import (
	"chat_api/internal/models"

	"gorm.io/gorm"
)

// ChatRepository - интерфейс репозитория для работы с чатами
// Определяет контракт, который должна реализовать структура репозитория
type ChatRepository interface {
	Create(chat *models.Chat) error
	GetByID(id uint) (*models.Chat, error)
	GetByIDWithMessages(id uint, limit int) (*models.Chat, error)
	Delete(id uint) error
}

// chatRepository - реализация интерфейса ChatRepository
type chatRepository struct {
	db *gorm.DB
}

// NewChatRepository - конструктор репозитория
func NewChatRepository(db *gorm.DB) ChatRepository {
	return &chatRepository{db: db}
}

// Create - реализация метода создания чата
func (r *chatRepository) Create(chat *models.Chat) error {
	return r.db.Create(chat).Error
}

// GetByID - реализация метода получения чата по ID
func (r *chatRepository) GetByID(id uint) (*models.Chat, error) {
	var chat models.Chat
	if err := r.db.First(&chat, id).Error; err != nil {
		return nil, err
	}
	return &chat, nil
}

// GetByIDWithMessages - получение чата с последними сообщениями
func (r *chatRepository) GetByIDWithMessages(id uint, limit int) (*models.Chat, error) {
	var chat models.Chat
	if err := r.db.First(&chat, id).Error; err != nil {
		return nil, err
	}

	var messages []models.Message
	if err := r.db.Where("chat_id = ?", id).
		Order("created_at DESC").
		Limit(limit).
		Find(&messages).Error; err != nil {
		return nil, err
	}

	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	chat.Messages = messages
	return &chat, nil
}

// Delete - реализация метода удаления чата
func (r *chatRepository) Delete(id uint) error {
	var chat models.Chat
	if err := r.db.First(&chat, id).Error; err != nil {
		return err
	}
	return r.db.Delete(&chat).Error
}
