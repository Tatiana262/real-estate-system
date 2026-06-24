package incomingport

import (
	"context"

	"authentication-service/internal/domain/entity"
)

type ValidateTokenProcessor interface {
	Validate(ctx context.Context, tokenString string) (*entity.Claims, error)
}
