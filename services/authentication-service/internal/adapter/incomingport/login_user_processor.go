package incomingport

import (
	"context"

	"authentication-service/internal/domain/entity"
)

type LoginUserProcessor interface {
	Login(ctx context.Context, email, password string) (*entity.User, *entity.TokenPair, error)
}
