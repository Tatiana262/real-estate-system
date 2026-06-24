package service

import (
	"context"

	"favorites-service-refactor/internal/contextkeys"
	"favorites-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

type AddToFavoritesService struct {
	repo outgoingport.FavoritesRepository
}

func NewAddToFavoritesService(repo outgoingport.FavoritesRepository) *AddToFavoritesService {
	return &AddToFavoritesService{repo: repo}
}

func (s *AddToFavoritesService) Add(ctx context.Context, userID, objectID uuid.UUID) error {

	logger := contextkeys.LoggerFromContext(ctx)
	ucLogger := logger.WithFields(outgoingport.Fields{
		"component":         "AddToFavoritesService",
		"user_id":          userID,
		"master_object_id": objectID,
	})
	
	ucLogger.Debug(ctx, "Service started", nil)

	err := s.repo.Add(ctx, userID, objectID)
	if err != nil {
		ucLogger.Error(ctx, "Fail to add to favorites", err, nil)
		return err 
	}

	ucLogger.Debug(ctx, "Service finished", nil)
	return nil
	
}
