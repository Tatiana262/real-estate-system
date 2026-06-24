package incomingport

import (
	"context"

	"github.com/google/uuid"
)

type PauseCampaignProcessor interface {
	PauseCampaign(ctx context.Context, id uuid.UUID, initiatorID uuid.UUID) error
}