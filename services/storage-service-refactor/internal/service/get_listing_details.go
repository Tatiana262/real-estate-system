package service

import (
	"context"
	"fmt"

	"storage-service-refactor/internal/adapters/incomingport"
	"storage-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"
)

type GetListingService struct {
	repo outgoingport.SearchRepository
}

func NewGetListingService(repo outgoingport.SearchRepository) *GetListingService {
	return &GetListingService{repo: repo}
}

func (s *GetListingService) GetListingDetails(ctx context.Context, masterID uuid.UUID) (*incomingport.ListingDetails, error) {
	var bestItem *incomingport.DetailedItem
	var duplicates []incomingport.DuplicateItem

	g, ctx := errgroup.WithContext(ctx)

	// Запрос 1: Главное (Тяжелое) объявление
	g.Go(func() error {
		var err error
		bestItem, err = s.repo.GetBestItemDetails(ctx, masterID)
		return err
	})

	// Запрос 2: Карточки дубликатов (Легкие)
	g.Go(func() error {
		var err error
		duplicates, err = s.repo.GetDuplicateItems(ctx, masterID)
		return err
	})
	
	if err := g.Wait(); err != nil {
		return nil, fmt.Errorf("failed to fetch listing details: %w", err)
	}

	if bestItem == nil {
		return nil, outgoingport.ErrListingNotFound
	}

	return &incomingport.ListingDetails{
		MasterID:   masterID,
		BestItem:   *bestItem,
		Duplicates: duplicates,
	}, nil

}

// 2. Получение истории цен (Агрегировано за последний год)
func (s *GetListingService) GetPriceHistory(ctx context.Context, masterID uuid.UUID) (*incomingport.PriceHistoryResponse, error) {
	// Мы передаем интервал прямо в репозиторий
	history, err := s.repo.GetPriceHistory(ctx, masterID, "1 year")
	if err != nil {
		return nil, err
	}

	return &incomingport.PriceHistoryResponse{
		MasterID: masterID,
		History:  history,
	}, nil
}
