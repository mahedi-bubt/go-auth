package handlers

import (
	"encoding/json"
	"net/http"
	"go-auth/models"
	"go-auth/service"
	"go-auth/utils"
)

const methodNotAllowedMsg = "Method not allowed"

type AuthHandler struct {
    authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
    return &AuthHandler{authService: authService}
}

// Register handles user registration requests
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, methodNotAllowedMsg, http.StatusMethodNotAllowed)
        return
    }

    var req models.UserRegister
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    _, err := h.authService.Register(&req)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    utils.SuccessResponse(w, "Registration successful", nil)
    // w.Header().Set("Content-Type", "application/json")
    // json.NewEncoder(w).Encode(user)
}

// Login handles user login requests
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        utils.ErrorResponse(w, http.StatusMethodNotAllowed, methodNotAllowedMsg)
        return
    }

    var req models.UserLogin
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        utils.ErrorResponse(w, http.StatusBadRequest, "Invalid request body", err.Error())
        return
    }

    response, err := h.authService.Login(&req)
    if err != nil {
        utils.ErrorResponse(w, http.StatusUnauthorized, "Authentication failed", err.Error())
        return
    }

    utils.SuccessResponse(w, "Login successful", response)
}

func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        utils.ErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
        return
    }

    var req struct {
        RefreshToken string `json:"refreshToken"`
    }
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        utils.ErrorResponse(w, http.StatusBadRequest, "Invalid request body", err.Error())
        return
    }

    response, err := h.authService.RefreshToken(req.RefreshToken)
    if err != nil {
        utils.ErrorResponse(w, http.StatusUnauthorized, "Token refresh failed", err.Error())
        return
    }

    utils.SuccessResponse(w, "Token refreshed successfully", response)
}