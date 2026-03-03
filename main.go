package main

import (
	"log"
	"net/http"
	"time"

	"dinelocal-api/internal/config"
	"dinelocal-api/internal/handlers"
	"dinelocal-api/internal/middleware"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Setup router
	mux := http.NewServeMux()

	// Health check
	mux.HandleFunc("/healthz", handlers.HandleHealth)
	
	// API routes
	mux.HandleFunc("/api/v1", handlers.HandleRoot)
	mux.HandleFunc("/api/v1/auth/signup", handlers.HandleSignup)
	mux.HandleFunc("/api/v1/auth/login", handlers.HandleLogin)

	// Apply middleware
	handler := middleware.CORS(middleware.Logging(mux))

	// Create server
	server := &http.Server{
		Addr:              cfg.APIAddr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	log.Printf("🚀 DineLocal API server listening on %s", cfg.APIAddr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
