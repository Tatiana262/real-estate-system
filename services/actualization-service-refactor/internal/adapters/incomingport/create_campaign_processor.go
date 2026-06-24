package incomingport

import (
	"context"

	"github.com/google/uuid"
)

type CreateCampaignProcessor interface {
	CreateCampaign(
		ctx context.Context,
		source, category, location, strategyCode string,
		minutes, batchSize int,
		userID uuid.UUID,
	) (uuid.UUID, error)
}
