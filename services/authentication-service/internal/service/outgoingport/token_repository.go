package outgoingport

import (
	"context"
	"time"
)

type TokenRepository interface {
	// Сохраняет Refresh токен (Whitelist). Значением будет UserID.
	StoreRefreshToken(ctx context.Context, refreshToken string, userID string, ttl time.Duration) error

	// Получает UserID по Refresh токену
	GetUserIDByRefreshToken(ctx context.Context, refreshToken string) (string, error)

	// Удаляет Refresh токен (при логауте или рефреше)
	DeleteRefreshToken(ctx context.Context, refreshToken string) error

	// Добавляет JTI Access токена в черный список (при логауте)
	BlacklistAccessToken(ctx context.Context, jti string, ttl time.Duration) error

	// Проверяет, есть ли JTI в черном списке
	IsAccessTokenBlacklisted(ctx context.Context, jti string) (bool, error)
}
