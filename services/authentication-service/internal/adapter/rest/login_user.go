package rest

import (
	"encoding/json"
	"net/http"

	"authentication-service/internal/contextkeys"
	"authentication-service/internal/service/outgoingport"
)

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}



// POST /login
func (h *AuthHandlers) Login(w http.ResponseWriter, r *http.Request) {
	logger := contextkeys.LoggerFromContext(r.Context()).WithFields(outgoingport.Fields{
		"component": "AuthHandlers",
		"method":    "Login",
	})

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error(r.Context(), "Failed to decode login request body", err, nil)
		WriteJSONError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	_, tokenPair, err := h.loginSvc.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	setRefreshCookie(w, tokenPair.RefreshToken)

	RespondWithJSON(w, http.StatusOK, AuthResponse{AccessToken: tokenPair.AccessToken})
}
