package incomingport

import (
	"context"

	"github.com/google/uuid"
)

type DeleteCampaignProcessor interface {
	DeleteCampaign(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
}
