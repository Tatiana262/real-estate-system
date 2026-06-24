package incomingport

import (
	"context"

	"authentication-service/internal/domain/entity"
)

type RegisterUserProcessor interface {
	Register(ctx context.Context, email, password string, isAdmin bool) (*entity.User, *entity.TokenPair, error)
}
