package rest

import (
	"net/http"

	"authentication-service/internal/contextkeys"
	"authentication-service/internal/service/outgoingport"
)

func (h *AuthHandlers) Refresh(w http.ResponseWriter, r *http.Request) {
	logger := contextkeys.LoggerFromContext(r.Context()).WithFields(outgoingport.Fields{"method": "Refresh"})

	// 1. Достаем старый Refresh-токен из куки
	cookie, err := r.Cookie(refreshTokenCookieName)
	if err != nil {
		logger.Warn(r.Context(), "Refresh token cookie missing", nil)
		WriteJSONError(w, http.StatusUnauthorized, "Refresh token is required")
		return
	}

	// 2. Отдаем его в Use Case
	tokenPair, err := h.refreshSvc.Refresh(r.Context(), cookie.Value)
	if err != nil {
		// ВАЖНО: Если токен невалиден (или хакер его украл),
		// мы обязаны затереть куку у клиента!
		clearRefreshCookie(w)
		handleServiceError(w, err)
		return
	}

	// 3. Выдаем новые токены
	setRefreshCookie(w, tokenPair.RefreshToken)
	RespondWithJSON(w, http.StatusOK, AuthResponse{AccessToken: tokenPair.AccessToken})
}
