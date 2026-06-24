package rest

import (
	"net/http"
	"time"
)

const (
	refreshTokenCookieName = "refresh_token"
	refreshTokenTTL        = 30 * 24 * time.Hour // Должно совпадать с TTL сессии в Redis
)

// setRefreshCookie склеивает SessionID и RefreshToken и кладет их в защищенную куку
func setRefreshCookie(w http.ResponseWriter, refreshToken string) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshTokenCookieName,
		Value:    refreshToken,
		HttpOnly: true,           // Защита от XSS (JS не может прочитать куку)
		Secure:   false,          // Передавать только по HTTPS (включи на проде)
		Path:     "/auth", // Кука будет отправляться только на роуты авторизации
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(refreshTokenTTL),
	})
}

// clearRefreshCookie удаляет куку при логауте
func clearRefreshCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshTokenCookieName,
		Value:    "",
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
		Path:     "/auth",
		MaxAge:   -1, // Мгновенное удаление
	})
}
