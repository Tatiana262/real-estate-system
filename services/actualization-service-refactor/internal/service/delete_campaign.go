package service

import (
	"context"

	"actualization-service-refactor/internal/contextkeys"
	"actualization-service-refactor/internal/domain/errorsx"
	"actualization-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

func (s *CampaignService) DeleteCampaign(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component":    "CampaignService",
		"method":       "DeleteCampaign",
		"campaign_id":  id.String(),
		"initiator_id": userID.String(),
	})

	campaign, err := s.repo.GetByID(ctx, id)
	if err != nil {
		logger.Error(ctx, "Failed to get campaign by id", err, nil)
		return err
	}

	if campaign.CreatedBy() != userID {
		return errorsx.ErrForbidden
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		logger.Error(ctx, "Failed to delete campaign by id", err, nil)
		return err
	}

	err = s.deletionPublisher.PublishDeletionCommand(ctx, id)
	if err != nil {
		logger.Error(ctx, "Failed to publish CampaignDeleted event, tasks might be orphaned", err, nil)
	}

	logger.Info(ctx, "Campaign deleted successfully", nil)

	return nil
}
