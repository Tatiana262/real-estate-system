package service

import (
	"context"

	"favorites-service-refactor/internal/contextkeys"
	"favorites-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

type GetUserFavoritesIdsService struct {
	repo outgoingport.FavoritesRepository
}

func NewGetUserFavoritesIdsService(repo outgoingport.FavoritesRepository) *GetUserFavoritesIdsService {
	return &GetUserFavoritesIdsService{repo: repo}
}

func (s *GetUserFavoritesIdsService) GetIds(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error) {
	logger := contextkeys.LoggerFromContext(ctx)
	ucLogger := logger.WithFields(outgoingport.Fields{
		"component": "AddToFavoritesService",
		"user_id":   userID,
	})

	ucLogger.Debug(ctx, "Service started", nil)

	ids, err := s.repo.GetFavoritesIdsByUser(ctx, userID)
	if err != nil {
		ucLogger.Error(ctx, "Fail to get favorite IDs", err, nil)
		return nil, err
	}

	ucLogger.Debug(ctx, "Service finished", nil)
	return ids, nil
}
