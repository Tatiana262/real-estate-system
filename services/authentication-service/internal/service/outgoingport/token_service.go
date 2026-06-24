package outgoingport

import (
	"context"
	"time"

	"authentication-service/internal/domain/entity"
)

type TokenService interface {
	// GenerateToken(ctx context.Context, user *entity.User, ttl time.Duration) (string, error)

	GenerateAccessToken(ctx context.Context, user *entity.User, ttl time.Duration) (string, error)
	GenerateRefreshToken() (string, error)
	ValidateToken(ctx context.Context, tokenString string) (*entity.Claims, error)
}
