package migrations

import (
	"database/sql"
	"fmt"
	"log"

	"chat_api/internal/config"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// RunMigrations выполняет миграции базы данных
func RunMigrations(cfg *config.Config) error {
	db, err := sql.Open("pgx", cfg.DSN())
	if err != nil {
		return fmt.Errorf("Не удалось открыть базу данных: %w", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		return fmt.Errorf("Ошибка связи с базой данных: %w", err)
	}
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("Ошибка установки диалекта: %w", err)
	}

	if err := goose.Up(db, "migrations"); err != nil {
		return fmt.Errorf("ошибка миграции: %w", err)
	}

	log.Println("Миграция успешно выполнена")
	return nil
}
