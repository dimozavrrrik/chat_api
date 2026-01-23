package database

import (
	"fmt"
	"log"

	"chat_api/internal/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Глобальная переменная для подключения к БД
var DB *gorm.DB

// Connect подключается к базе данных
func Connect(cfg *config.Config) error {
	var err error

	DB, err = gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		return fmt.Errorf("Ошибка подключения к базе данных: %w", err)
	}

	log.Println("Установленно подключение к базе данных")
	return nil
}

// Close закрывает подключение к БД
func Close() error {
	if DB != nil {
		sqlDB, err := DB.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}
	return nil
}
