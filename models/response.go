package models

import (
    "time"
)

// Standard API response structure
type ApiResponse struct {
    Success    bool        `json:"success"`
    StatusCode int         `json:"statusCode"`
    Message    string      `json:"message"`
    Data       interface{} `json:"data,omitempty"`
    Errors     []string    `json:"errors,omitempty"`
    Timestamp  time.Time   `json:"timestamp"`
}

// Login response with tokens
type LoginResponse struct {
    AccessToken  string `json:"accessToken"`
    RefreshToken string `json:"refreshToken"`
    // User         UserResponse `json:"user"`
    ID        int       `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`

}

// Refresh token model for database
type RefreshToken struct {
    ID        int       `json:"id"`
    UserID    int       `json:"userId"`
    Token     string    `json:"token"`
    ExpiresAt time.Time `json:"expiresAt"`
    CreatedAt time.Time `json:"createdAt"`
}