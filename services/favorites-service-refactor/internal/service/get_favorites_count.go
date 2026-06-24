package service

import (
	"context"
	"favorites-service-refactor/internal/service/outgoingport"
	"fmt"

	"github.com/google/uuid"
)

type GetFavoritesCountService struct {
	repo outgoingport.FavoritesRepository
}

func NewGetFavoritesCountService(repo outgoingport.FavoritesRepository) *GetFavoritesCountService {
	return &GetFavoritesCountService{repo: repo}
}

func (s *GetFavoritesCountService) GetCount(ctx context.Context, userID uuid.UUID) (uint64, error) {

	count, err := s.repo.GetFavoritesCount(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("database count failed: %w", err)
	}

	return count, nil
}