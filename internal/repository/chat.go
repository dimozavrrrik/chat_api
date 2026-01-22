package repository

import (
	"chat_api/internal/models"

	"gorm.io/gorm"
)

type ChatRepository interface {
	Create(chat *models.Chat) error
	GetByID(id uint) (*models.Chat, error)
	GetByIDWithMessages(id uint, limit int) (*models.Chat, error)
	Delete(id uint) error
}

type chatRepository struct {
	db *gorm.DB
}

func NewChatRepository(db *gorm.DB) chatRepository {
	return chatRepository{db: db}
}
func (r *chatRepository) Create(chat *models.Chat) error {
	return r.db.Create(chat).Error
}

func (r *chatRepository) GetByID(id uint) (*models.Chat, error) {
	var chat models.Chat
	if err := r.db.First(&chat, id).Error; err != nil {
		return nil, err
	}
	return &chat, nil
}

func (r *chatRepository) GetByIDWithMessages(id uint, limit int) (*models.Chat, error) {
	var chat models.Chat
	if err := r.db.Preload("Messages", func(db *gorm.DB) *gorm.DB {
		return db.Order("created_at DESC").Limit(limit)
	}).First(&chat, id).Error; err != nil {
		return nil, err
	}
	return &chat, nil
}

func (r *chatRepository) Delete(id uint) error {
	var chat models.Chat
	if err := r.db.First(&chat, id).Error; err != nil {
		return err
	}
	return r.db.Delete(&chat).Error
}
