package rest

import (
	"encoding/json"
	"net/http"

	"authentication-service/internal/contextkeys"
	"authentication-service/internal/service/outgoingport"
)

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	IsAdmin  bool   `json:"is_admin"`
}


// POST /register
func (h *AuthHandlers) Register(w http.ResponseWriter, r *http.Request) {
	logger := contextkeys.LoggerFromContext(r.Context()).WithFields(outgoingport.Fields{
		"component": "AuthHandlers",
		"method":    "Register",
	})

	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error(r.Context(), "Failed to decode register request body", err, nil)
		WriteJSONError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Простая валидация
	if req.Email == "" || req.Password == "" {
		logger.Warn(r.Context(), "Email and password are required", nil)
		WriteJSONError(w, http.StatusBadRequest, "Email and password are required")
		return
	}

	_, tokenPair, err := h.registerSvc.Register(r.Context(), req.Email, req.Password, req.IsAdmin)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	setRefreshCookie(w, tokenPair.RefreshToken)

	RespondWithJSON(w, http.StatusCreated, AuthResponse{AccessToken: tokenPair.AccessToken})
}
