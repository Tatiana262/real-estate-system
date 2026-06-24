package rest

import (
	"authentication-service/internal/contextkeys"
	"authentication-service/internal/service/outgoingport"
	"net/http"
	"strings"
)


type ValidateTokenRequest struct {
	Token string `json:"token"`
}

type ValidateTokenResponse struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"` 
}

func (h *AuthHandlers) ValidateToken(w http.ResponseWriter, r *http.Request) {
	logger := contextkeys.LoggerFromContext(r.Context()).WithFields(outgoingport.Fields{
		"component": "AuthHandlers",
		"method":    "ValidateToken",
	})
	
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		logger.Warn(r.Context(), "Missing Authorization header", nil)
		WriteJSONError(w, http.StatusUnauthorized, "Missing Authorization header")
		return
	}

	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	if tokenString == authHeader { // Если префикса не было
		logger.Warn(r.Context(), "Invalid Authorization header format", nil)
		WriteJSONError(w, http.StatusUnauthorized, "Invalid token format")
		return
	}

	tokenString = strings.TrimSpace(tokenString)
	claims, err := h.validateSvc.Validate(r.Context(), tokenString)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	RespondWithJSON(w, http.StatusOK, ValidateTokenResponse{
		UserID: claims.UserID.String(),
		Email:  claims.Email,
		Role:   claims.Role,
	})
}