package handlers

import (
	"encoding/json"
	"log"
	"net/http"
)

func responseJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Ошибка кодирования JSON ответа: %v", err)
	}
}

func responseErrorJSON(w http.ResponseWriter, status int, message string) {
	responseJSON(w, status, map[string]string{"error": message})
}
