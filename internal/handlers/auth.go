package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"dinelocal-api/internal/models"
)

// In-memory storage (replace with database later)
var (
	userStore = make(map[string]*models.User)
	emailIndex = make(map[string]string) // email -> userID
	storeMutex sync.RWMutex
)

type errorResponse struct {
	Error string `json:"error"`
}

// HandleSignup creates a new user account
func HandleSignup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req models.SignupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate input
	if req.Email == "" || req.Password == "" || req.Name == "" {
		respondError(w, http.StatusBadRequest, "Name, email and password are required")
		return
	}

	if len(req.Password) < 8 {
		respondError(w, http.StatusBadRequest, "Password must be at least 8 characters")
		return
	}

	// Check if user already exists
	storeMutex.RLock()
	_, exists := emailIndex[req.Email]
	storeMutex.RUnlock()

	if exists {
		respondError(w, http.StatusConflict, "User with this email already exists")
		return
	}

	// Hash password
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("Password hashing error: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to process request")
		return
	}

	// Create user
	user := &models.User{
		ID:           uuid.New().String(),
		Email:        req.Email,
		Name:         req.Name,
		PasswordHash: string(passwordHash),
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}

	// Store user
	storeMutex.Lock()
	userStore[user.ID] = user
	emailIndex[user.Email] = user.ID
	storeMutex.Unlock()

	// Generate token
	token := generateToken()

	// Respond
	respondJSON(w, http.StatusCreated, models.AuthResponse{
		User: models.UserResponse{
			ID:        user.ID,
			Email:     user.Email,
			Name:      user.Name,
			CreatedAt: user.CreatedAt,
		},
		Token: token,
	})
}

// HandleLogin authenticates a user and returns a token
func HandleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate input
	if req.Email == "" || req.Password == "" {
		respondError(w, http.StatusBadRequest, "Email and password are required")
		return
	}

	// Find user
	storeMutex.RLock()
	userID, exists := emailIndex[req.Email]
	var user *models.User
	if exists {
		user = userStore[userID]
	}
	storeMutex.RUnlock()

	if !exists {
		respondError(w, http.StatusUnauthorized, "Invalid email or password")
		return
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		respondError(w, http.StatusUnauthorized, "Invalid email or password")
		return
	}

	// Generate token
	token := generateToken()

	// Respond
	respondJSON(w, http.StatusOK, models.AuthResponse{
		User: models.UserResponse{
			ID:        user.ID,
			Email:     user.Email,
			Name:      user.Name,
			CreatedAt: user.CreatedAt,
		},
		Token: token,
	})
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, errorResponse{Error: message})
}

func generateToken() string {
	// Generate a random token (in production, use JWT or similar)
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		log.Printf("Token generation error: %v", err)
		return ""
	}
	return hex.EncodeToString(b)
}
