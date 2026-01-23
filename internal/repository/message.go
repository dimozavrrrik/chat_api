package repository

import (
	"chat_api/internal/models"

	"gorm.io/gorm"
)

// MessageRepository - интерфейс репозитория для работы с сообщениями
type MessageRepository interface {
	Create(message *models.Message) error
	GetByID(id uint) (*models.Message, error)
}

// messageRepository - конкретная реализация интерфейса MessageRepository
type messageRepository struct {
	db *gorm.DB
}

// NewMessageRepository - конструктор для создания репозитория
func NewMessageRepository(db *gorm.DB) MessageRepository {
	return &messageRepository{db: db}
}

// Create - реализация метода создания сообщения
func (r *messageRepository) Create(message *models.Message) error {
	return r.db.Create(message).Error
}

// GetByID - реализация метода получения сообщения по ID
func (r *messageRepository) GetByID(id uint) (*models.Message, error) {
	var message models.Message
	if err := r.db.First(&message, id).Error; err != nil {
		return nil, err
	}

	return &message, nil
}
