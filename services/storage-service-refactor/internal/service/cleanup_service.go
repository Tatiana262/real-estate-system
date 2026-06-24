package service

import (
	"context"

	"storage-service-refactor/internal/contextkeys"
	"storage-service-refactor/internal/service/outgoingport"
)

type CleanupService struct {
	repo          outgoingport.CleanupRepository
	retentionDays int
}

func NewCleanupService(repo outgoingport.CleanupRepository, retentionDays int) *CleanupService {
	return &CleanupService{
		repo:          repo,
		retentionDays: retentionDays,
	}
}

func (s *CleanupService) CleanOldArchivedListings(ctx context.Context) error {
	logger := contextkeys.LoggerFromContext(ctx)
	logger.Info(ctx, "Starting daily cleanup of old archived listings...", nil)

	deletedCount, err := s.repo.DeleteOldArchivedClusters(ctx, s.retentionDays)
	if err != nil {
		logger.Error(ctx, "Cleanup failed", err, nil)
		return err
	}

	logger.Info(ctx, "Cleanup finished successfully", outgoingport.Fields{
		"deleted_clusters_count": deletedCount,
		"retention_days":         s.retentionDays,
	})

	return nil
}