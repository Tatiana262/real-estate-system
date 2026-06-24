package incomingport

import (
	"authentication-service/internal/domain/entity"
	"context"
)

type RefreshSessionProcessor interface {
	Refresh(ctx context.Context, oldRefreshToken string) (*entity.TokenPair, error) 
}
