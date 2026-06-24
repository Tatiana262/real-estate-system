package service

import (
	"context"

	"storage-service-refactor/internal/adapters/incomingport"
	"storage-service-refactor/internal/contextkeys"
	"storage-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

type FavoritesService struct {
	repo outgoingport.FavoritesRepository
}

func NewFavoritesService(repo outgoingport.FavoritesRepository) *FavoritesService {
	return &FavoritesService{repo: repo}
}

func (s *FavoritesService) GetListingsByMasterIDs(ctx context.Context, ids []uuid.UUID) ([]incomingport.SearchItem, error) {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"service": "FavoritesService",
	})

	items, err := s.repo.GetBestListingsByMasterIDs(ctx, ids)
	if err != nil {
		logger.Error(ctx, "Get best listings by master ids failed", err, nil)
		return nil, err
	}

	return items, nil
}
