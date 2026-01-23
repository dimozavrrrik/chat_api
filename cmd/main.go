package main

import (
	"chat_api/internal/config"
	"chat_api/internal/database"
	"chat_api/internal/handlers"
	"chat_api/internal/migrations"
	"chat_api/internal/repository"
	"chat_api/internal/router"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Ошибка загрузки конфига")
	}

	if err := database.Connect(cfg); err != nil {
		log.Fatalf("Ошибка подключения к базе: %v", err)
	}
	defer database.Close()

	if err := migrations.RunMigrations(cfg); err != nil {
		log.Fatalf("Ошибка миграции: %v", err)
	}

	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	chatRepo := repository.NewChatRepository(database.DB)
	messageRepo := repository.NewMessageRepository(database.DB)

	chatHandler := handlers.NewChatHandler(chatRepo)
	messageHandler := handlers.NewMessageHandler(messageRepo, chatRepo)

	router.SetupRoutes(r, chatHandler, messageHandler)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("Сервер запускается на порту %s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Ошибка старта сервера: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Выключение сервера")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Сервер выключен принудительно")
	}

	log.Println("Сервер выключен")

}
