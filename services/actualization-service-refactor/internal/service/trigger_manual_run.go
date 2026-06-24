package service

import (
	"context"
	"fmt"
	"time"

	"actualization-service-refactor/internal/contextkeys"
	"actualization-service-refactor/internal/domain/errorsx"
	"actualization-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

func (s *CampaignService) TriggerManualRun(ctx context.Context, id uuid.UUID, initiatorID uuid.UUID) error {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"compaign_id": id.String(),
		"initiator_id": initiatorID.String(),
	})

	campaign, err := s.repo.GetByID(ctx, id)
	if err != nil {
		logger.Error(ctx, "Failed to get campaign by id", err, nil)
		return fmt.Errorf("failed to get campaign: %w", err)
	}

	if campaign.CreatedBy() != initiatorID {
		return errorsx.ErrForbidden
	}

	err = s.executeCampaign(ctx, campaign, time.Now().UTC(), true)
	if err != nil {
		logger.Error(ctx, "Failed to execute campaign manually", nil, nil)
		return err
	}

	logger.Info(ctx, "Campaign activated successfully", nil)

	return nil
}
