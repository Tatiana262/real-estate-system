package rest

import (
	"encoding/json"
	"errors"
	"net/http"

	"authentication-service/internal/adapter/incomingport"
	"authentication-service/internal/domain/errorsx"
	"authentication-service/internal/service/outgoingport"
	// "log"
)

type AuthHandlers struct {
	registerSvc incomingport.RegisterUserProcessor
	loginSvc    incomingport.LoginUserProcessor
	validateSvc incomingport.ValidateTokenProcessor
	refreshSvc  incomingport.RefreshSessionProcessor 
	logoutSvc   incomingport.LogoutProcessor         
}

func NewAuthHandlers(
	registerSvc incomingport.RegisterUserProcessor,
	loginSvc incomingport.LoginUserProcessor,
	validateSvc incomingport.ValidateTokenProcessor,
	refreshSvc incomingport.RefreshSessionProcessor,
	logoutSvc incomingport.LogoutProcessor,
) *AuthHandlers {
	return &AuthHandlers{
		registerSvc: registerSvc,
		loginSvc:    loginSvc,
		validateSvc: validateSvc,
		refreshSvc:  refreshSvc,
		logoutSvc:   logoutSvc,
	}
}

type AuthResponse struct {
	AccessToken string `json:"access_token"`
}

// handleServiceError мапит доменные и инфраструктурные ошибки в HTTP-ответы
func handleServiceError(w http.ResponseWriter, err error) {
	switch {

	case errors.Is(err, errorsx.ErrInvalidCredentials) || errors.Is(err, outgoingport.ErrNotFound):
		WriteJSONError(w, http.StatusUnauthorized, "Invalid email or password")

	case errors.Is(err, errorsx.ErrEmailInUse):
		WriteJSONError(w, http.StatusConflict, "Email is already registered")

	case errors.Is(err, outgoingport.ErrTokenInvalid) || errors.Is(err, errorsx.ErrTokenConflict):
		WriteJSONError(w, http.StatusUnauthorized, "Invalid, expired, or revoked token")

	case errors.Is(err, outgoingport.ErrDatabaseAccess):
		WriteJSONError(w, http.StatusInternalServerError, "An internal server error occurred")

	case errors.Is(err, outgoingport.ErrTokenCreation):
		WriteJSONError(w, http.StatusInternalServerError, "Failed to generate authorization token")

	default:
		WriteJSONError(w, http.StatusInternalServerError, "An unexpected error occurred")
	}
}

// writeJSONError отправляет JSON-ответ с полем "error" и заданным статусом
func WriteJSONError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)

	// формируем объект ошибки
	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}

// RespondWithJSON отправляет JSON-ответ
func RespondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		http.Error(w, "Failed to marshal JSON response", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}
