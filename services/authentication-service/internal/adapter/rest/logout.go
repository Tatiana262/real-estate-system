package rest


import (
	"authentication-service/internal/contextkeys"
	"authentication-service/internal/service/outgoingport"
	"net/http"
	"strings"
)

func (h *AuthHandlers) Logout(w http.ResponseWriter, r *http.Request) {
	logger := contextkeys.LoggerFromContext(r.Context()).WithFields(outgoingport.Fields{"method": "Logout"})

	var accessToken, refreshToken string

	// 1. Пытаемся достать Access Token из заголовка (для Blacklist'а)
	authHeader := r.Header.Get("Authorization")
	if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
		accessToken = strings.TrimPrefix(authHeader, "Bearer ")
	}

	// 2. Пытаемся достать Refresh Token из куки
	if cookie, err := r.Cookie(refreshTokenCookieName); err == nil {
		refreshToken = cookie.Value
	}

	// Если нет ни того, ни другого - юзер уже разлогинен
	if accessToken == "" && refreshToken == "" {
		logger.Debug(r.Context(), "Logout called but no tokens provided", nil)
		RespondWithJSON(w, http.StatusOK, map[string]string{"message": "Already logged out"})
		return
	}

	// 3. Вызываем Use Case
	if err := h.logoutSvc.Logout(r.Context(), accessToken, refreshToken); err != nil {
		handleServiceError(w, err)
		return
	}

	// 4. Очищаем куку на стороне клиента
	clearRefreshCookie(w)

	RespondWithJSON(w, http.StatusOK, map[string]string{"message": "Logged out successfully"})
}