package service

import (
	"context"
	"fmt"
	"sync"

	"storage-service-refactor/internal/adapters/incomingport"
	"storage-service-refactor/internal/contextkeys"
	"storage-service-refactor/internal/domain/errorsx"
	"storage-service-refactor/internal/service/outgoingport"
)

type SearchService struct {
	repo outgoingport.SearchRepository
}

func NewSearchService(repo outgoingport.SearchRepository) *SearchService {
	return &SearchService{repo: repo}
}

const (
	filtersLimitMin = 0
	filtersLimitMax = 100

	filtersDefaultLimit = 20
	filtersDefaultSort = "date_desc"
)

// GetListings выполняет поиск и возвращает результаты.
// Если фронтенду нужно еще и количество (total_count), он делает это параллельно.
func (s *SearchService) GetListings(ctx context.Context, filters incomingport.SearchFilters) (*incomingport.SearchResult, error) {
	logger := contextkeys.LoggerFromContext(ctx)

	// 1. БИЗНЕС-ВАЛИДАЦИЯ ФИЛЬТРОВ
	if err := validateSearchFilters(&filters); err != nil {
		logger.Warn(ctx, "Business validation failed for filters", outgoingport.Fields{"error": err.Error()})
		// Это ошибка клиента (Bad Request), мы не должны логировать ее как Error
		return nil, fmt.Errorf("%w: %v", errorsx.ErrFiltersValidation, err)
	}

	// 2. УСТАНАВЛИВАЕМ ЗНАЧЕНИЯ ПО УМОЛЧАНИЮ (Дефолты)
	if filters.Limit == filtersLimitMin || filters.Limit > filtersLimitMax {
		filters.Limit = filtersDefaultLimit // Ограничиваем максимальную выдачу
	}
	if filters.SortBy == "" {
		filters.SortBy = filtersDefaultSort
	}

	logger.Debug(ctx, "Executing search query", outgoingport.Fields{"limit": filters.Limit, "category": filters.Category})

	// 3. ВЫПОЛНЯЕМ ЗАПРОС К БД (АДАПТЕРУ)
	// 2 горутины: одну для данных, другую для COUNT.
	var items []incomingport.SearchItem
	var totalCount uint64
	var searchErr, countErr error

	// Используем WaitGroup для ожидания обоих запросов
	var wg sync.WaitGroup
	wg.Add(2)

	// Горутина для получения самих данных
	go func() {
		defer wg.Done()
		items, searchErr = s.repo.SearchListings(ctx, filters)
	}()

	// Горутина для подсчета общего количества
	go func() {
		defer wg.Done()
		totalCount, countErr = s.repo.SearchCount(ctx, filters)
	}()

	wg.Wait() // Ждем, пока оба запроса выполнятся

	// Проверяем ошибки
	if searchErr != nil {
		return nil, fmt.Errorf("failed to search listings: %w", searchErr)
	}
	if countErr != nil {
		return nil, fmt.Errorf("failed to count listings: %w", countErr)
	}

	return &incomingport.SearchResult{
		Items:      items,
		TotalCount: totalCount,
	}, nil
}

// GetListingsCount - отдельный метод для обновления цифры на кнопке "Показать 1450 объявлений"
func (s *SearchService) GetListingsCount(ctx context.Context, filters incomingport.SearchFilters) (uint64, error) {
	logger := contextkeys.LoggerFromContext(ctx)

	if err := validateSearchFilters(&filters); err != nil {
		logger.Error(ctx, "Validate search filters error", err, nil)
		return 0, fmt.Errorf("invalid filters: %w", err)
	}

	count, err := s.repo.SearchCount(ctx, filters)
	if err != nil {
		logger.Error(ctx, "Count error", err, nil)
		return 0, fmt.Errorf("database count failed: %w", err)
	}

	return count, nil
}
