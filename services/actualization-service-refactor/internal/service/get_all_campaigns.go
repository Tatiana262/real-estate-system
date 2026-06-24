package service

import (
	"context"

	"actualization-service-refactor/internal/contextkeys"
	"actualization-service-refactor/internal/domain/aggregate"
	"actualization-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

func (s *CampaignService) GetAll(ctx context.Context, userID uuid.UUID) ([]*aggregate.Campaign, error) {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component": "CampaignService",
		"method":    "GetAll",
		"user_id":   userID.String(),
	})

	campaigns, err := s.repo.GetAll(ctx, userID)
	if err != nil {
		logger.Error(ctx, "Failed to get campaigns for user", err, nil)
		return nil, err
	}

	logger.Info(ctx, "Get campaigns for user successfully", nil)

	return campaigns, nil
}
