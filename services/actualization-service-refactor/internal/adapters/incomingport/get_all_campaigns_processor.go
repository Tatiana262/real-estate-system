package incomingport

import (
	"context"

	"actualization-service-refactor/internal/domain/aggregate"

	"github.com/google/uuid"
)

type GetAllCampaignsProcessor interface {
	GetAll(ctx context.Context, userID uuid.UUID) ([]*aggregate.Campaign, error)
}
