package service

import (
	"context"
	"fmt"

	"kufar-parser-service-refactor/internal/contextkeys"
	"kufar-parser-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

type ProcessLinkService struct {
	fetcher     outgoingport.Fetcher
	queueSender outgoingport.ListingPublisher
}

func NewProcessLinkService(
	fetcher outgoingport.Fetcher,
	queueSender outgoingport.ListingPublisher,
) *ProcessLinkService {
	return &ProcessLinkService{
		fetcher:     fetcher,
		queueSender: queueSender,
	}
}

func (s *ProcessLinkService) Fetch(ctx context.Context, adId int64, taskId uuid.UUID) error {
	svcLogger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"service": "ProcessLinkService",
		"ad_id":   adId,
	})

	svcLogger.Debug(ctx, "processing link", nil)

	listing, fetchErr := s.fetcher.FetchDetails(ctx, adId)
	if fetchErr != nil {
		svcLogger.Error(ctx, "failed to fetch details", fetchErr, nil)
		return fmt.Errorf("failed to fetch details for %d: %w", adId, fetchErr)
	}

	if err := s.queueSender.PublishListing(ctx, listing, taskId); err != nil {
		svcLogger.Error(ctx, "failed to enqueue processed listing", err, nil)
		return fmt.Errorf("%w for ad %d: %v", outgoingport.ErrQueuePublishFailure, adId, err)
	}

	svcLogger.Info(ctx, "successfully processed link", nil)
	return nil
}
