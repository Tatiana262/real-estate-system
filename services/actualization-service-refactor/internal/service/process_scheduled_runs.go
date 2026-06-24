package service

import (
	"context"
	"sync"
	"time"

	"actualization-service-refactor/internal/contextkeys"
	"actualization-service-refactor/internal/domain/aggregate"
	"actualization-service-refactor/internal/service/outgoingport"
)

const concurrencyLimit = 10

func (s *CampaignService) ProcessScheduledRuns(ctx context.Context) error {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component": "CampaignService",
		"method":    "ProcessScheduledRuns",
	})
	now := time.Now().UTC()

	campaigns, err := s.repo.FindDueCampaigns(ctx, now)
	if err != nil {
		logger.Error(ctx, "Failed to get due campaigns", err, nil)
		return err
	}

	if len(campaigns) == 0 {
		logger.Debug(ctx, "No compaigns ready to execute", nil)
		return nil
	}

	logger.Info(ctx, "Starting scheduled campaigns processing", outgoingport.Fields{
		"campaigns_count": len(campaigns),
	})

	var wg sync.WaitGroup
	semaphore := make(chan struct{}, concurrencyLimit)

	for _, campaign := range campaigns {
		wg.Add(1)

		go func(c *aggregate.Campaign) {
			defer wg.Done()

			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			err := s.executeCampaign(ctx, c, now, false)
			if err != nil {
				logger.Error(ctx, "Failed to execute scheduled campaign", nil, outgoingport.Fields{
					"campaign_id": c.ID().String(),
				})
			}
		}(campaign)
	}

	wg.Wait()

	logger.Info(ctx, "Finished processing all scheduled campaigns", nil)

	return nil
}
