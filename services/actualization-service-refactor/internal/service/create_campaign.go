package service

import (
	"context"

	"actualization-service-refactor/internal/contextkeys"
	"actualization-service-refactor/internal/domain/aggregate"
	"actualization-service-refactor/internal/domain/valueobject"
	"actualization-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

func (s *CampaignService) CreateCampaign(
	ctx context.Context,
	source, category, location, strategyCode string,
	minutes, batchSize int,
	userID uuid.UUID,
) (uuid.UUID, error) {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component": "CampaignService",
		"method":    "CreateCampaign",
		"category":  category,
		"location":  location,
		"source":    source,
		"strategy":  strategyCode,
		"user_id":   userID.String(),
	})

	target, err := valueobject.NewTarget(source, category, location)
	if err != nil {
		logger.Error(ctx, "Failed to create target", err, nil)
		return uuid.Nil, err
	}

	strategy, err := valueobject.NewStrategy(strategyCode)
	if err != nil {
		logger.Error(ctx, "Failed to create strategy", err, nil)
		return uuid.Nil, err
	}

	campaign, err := aggregate.NewCampaign(
		uuid.New(),
		target,
		strategy,
		minutes,
		batchSize,
		userID,
	)
	if err != nil {
		logger.Error(ctx, "Failed to create campaign", err, nil)
		return uuid.Nil, err
	}

	if err := s.repo.Save(ctx, campaign); err != nil {
		logger.Error(ctx, "Failed to save campaign", err, nil)
		return uuid.Nil, err
	}

	logger.Info(ctx, "Campaign created successfully", outgoingport.Fields{
		"campaign_id": campaign.ID(),
	})

	return campaign.ID(), nil
}
