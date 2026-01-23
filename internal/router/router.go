package router

import (
	"chat_api/internal/handlers"

	"github.com/go-chi/chi/v5"
)

// SetupRoutes - функция для настройки всех маршрутов приложения
func SetupRoutes(r *chi.Mux, chatHandler *handlers.ChatHandler, messageHandler *handlers.MessageHandler) {
	r.Route("/chats", func(r chi.Router) {
		r.Post("/", chatHandler.CreateChat)
		r.Get("/{id}", chatHandler.GetChat)
		r.Delete("/{id}", chatHandler.DeleteChat)
		r.Post("/{id}/messages/", messageHandler.CreateMessage)
	})
}
