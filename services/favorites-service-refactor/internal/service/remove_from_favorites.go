package service

import (
	"context"

	"favorites-service-refactor/internal/contextkeys"
	"favorites-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

type RemoveFromFavoritesService struct {
	repo outgoingport.FavoritesRepository
}

func NewRemoveFromFavoritesService(repo outgoingport.FavoritesRepository) *RemoveFromFavoritesService {
	return &RemoveFromFavoritesService{repo: repo}
}

func (s *RemoveFromFavoritesService) Remove(ctx context.Context, userID, objectID uuid.UUID) error {
	logger := contextkeys.LoggerFromContext(ctx)
	ucLogger := logger.WithFields(outgoingport.Fields{
		"component":        "RemoveFromFavoritesService",
		"user_id":          userID,
		"master_object_id": objectID,
	})

	ucLogger.Debug(ctx, "Service started", nil)

	err := s.repo.Remove(ctx, userID, objectID)
	if err != nil {
		ucLogger.Error(ctx, "Fail to remove from favorites", err, nil)
		return err
	}

	ucLogger.Debug(ctx, "Service finished", nil)
	return nil
}
