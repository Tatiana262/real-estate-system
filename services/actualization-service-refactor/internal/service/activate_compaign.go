package service

import (
	"context"

	"actualization-service-refactor/internal/contextkeys"
	"actualization-service-refactor/internal/domain/errorsx"
	"actualization-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

func (s *CampaignService) ActivateCampaign(ctx context.Context, id uuid.UUID, initiatorID uuid.UUID) error {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component": "CampaignService",
		"method":    "ActivateCampaign",
		"campaign_id": id.String(),
		"initiator_id": initiatorID.String(),
	})
	campaign, err := s.repo.GetByID(ctx, id)
	if err != nil {
		logger.Error(ctx, "Failed to get campaign by id", err, nil)
		return err
	}

	if campaign.CreatedBy() != initiatorID {
		return errorsx.ErrForbidden
	}

	campaign.Activate()

	if err := s.repo.Update(ctx, campaign); err != nil {
		logger.Error(ctx, "Failed to update campaign status", err, nil)
		return err
	}

	logger.Info(ctx, "Campaign activated successfully", nil)

	return nil
}
