package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type healthResponse struct {
	Status string `json:"status"`
	Time   string `json:"time"`
}

type apiResponse struct {
	Message string `json:"message"`
}

// HandleHealth responds with the health status of the API
func HandleHealth(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, healthResponse{
		Status: "ok",
		Time:   time.Now().UTC().Format(time.RFC3339),
	})
}

// HandleRoot responds with the root API message
func HandleRoot(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, apiResponse{
		Message: "DineLocal API is running",
	})
}

func respondJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("encode error: %v", err)
	}
}
