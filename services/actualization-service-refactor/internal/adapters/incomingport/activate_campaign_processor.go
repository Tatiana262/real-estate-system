package incomingport

import (
	"context"

	"github.com/google/uuid"
)

type ActivateCampaignProcessor interface {
	ActivateCampaign(ctx context.Context, id uuid.UUID, initiatorID uuid.UUID) error
}
