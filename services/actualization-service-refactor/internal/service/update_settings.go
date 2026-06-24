package service

import (
	"context"

	"actualization-service-refactor/internal/contextkeys"
	"actualization-service-refactor/internal/domain/errorsx"
	"actualization-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

func (s *CampaignService) UpdateSettings(ctx context.Context, id uuid.UUID, newIntervalMinutes int, newBatchSize int, initiatorID uuid.UUID) error {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component":    "CampaignService",
		"method":       "UpdateSettings",
		"campaign_id":  id.String(),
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

	var isChanged bool

	// 3. Пытаемся обновить интервал (если он передан)
	if newIntervalMinutes > 0 {
		if err := campaign.UpdateInterval(newIntervalMinutes); err != nil {
			logger.Error(ctx, "Failed to update campaign interval", err, nil)
			return err
		}
		isChanged = true
	}

	if newBatchSize > 0 {
		if err := campaign.UpdateBatchSize(newBatchSize); err != nil {
			logger.Error(ctx, "Failed to update campaign batch size", err, nil)
			return err
		}
		isChanged = true
	}

	if !isChanged {
		return nil
	}

	if err := s.repo.Update(ctx, campaign); err != nil {
		logger.Error(ctx, "Failed to update campaign settings", err, nil)
		return err
	}

	logger.Info(ctx, "Campaign settings updated successfully", nil)

	return nil
}
