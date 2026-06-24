package service

import (
	"context"
	"favorites-service-refactor/internal/contextkeys"
	"favorites-service-refactor/internal/domain/entity"
	"favorites-service-refactor/internal/service/outgoingport"
	"fmt"

	"github.com/google/uuid"
)

type GetUserFavoritesService struct {
	repo outgoingport.FavoritesRepository
	storageClient outgoingport.StorageClient
}

func NewGetUserFavoritesService(
	repo outgoingport.FavoritesRepository,
	storageClient outgoingport.StorageClient,
) *GetUserFavoritesService {
	return &GetUserFavoritesService{
		repo: repo,
		storageClient: storageClient,
	}
}

func (s *GetUserFavoritesService) GetFavorites(ctx context.Context, userID uuid.UUID, limit, offset int) (*entity.ListingCardsPage, error) {
	logger := contextkeys.LoggerFromContext(ctx)
	ucLogger := logger.WithFields(outgoingport.Fields{
		"component": "GetUserFavorites",
		"limit":    limit,
		"offset":   offset,
	})

	ucLogger.Debug(ctx, "Service started", nil)

	paginatedIds, err := s.repo.GetPaginatedIdsByUser(ctx, userID, limit, offset)
	if err != nil {
		ucLogger.Error(ctx, "Failed to get favorite IDs", err, nil)
		return nil, fmt.Errorf("failed to get favorite IDs: %w", err)
	}

	if len(paginatedIds.MasterObjectIDs) == 0 {
		// У пользователя нет избранных
		ucLogger.Info(ctx, "No favorites on page", outgoingport.Fields{
			"current_page": offset/limit + 1,
			"total_count": paginatedIds.TotalCount,
		})	
		return &entity.ListingCardsPage{
			Objects:      []entity.ListingCard{},
			TotalCount:   paginatedIds.TotalCount, 
		}, nil
	}

	ucLogger.Info(ctx, "User favorites found", outgoingport.Fields{
		"total_favorites": paginatedIds.TotalCount,
		"ids_on_page":     len(paginatedIds.MasterObjectIDs),
	})

	objects, err := s.storageClient.GetObjectsByMasterIDs(ctx, paginatedIds.MasterObjectIDs)
	if err != nil {
		ucLogger.Error(ctx, "Failed to get object details from storage service", err, nil)
		return nil, fmt.Errorf("failed to get object details from storage: %w", err)
	}

    
    objectMap := make(map[string]entity.ListingCard, len(objects))
    for _, obj := range objects {
        objectMap[obj.MasterID.String()] = obj
    }
    
    sortedObjects := make([]entity.ListingCard, 0, len(paginatedIds.MasterObjectIDs))
    for _, id := range paginatedIds.MasterObjectIDs {
        if obj, ok := objectMap[id.String()]; ok {
            sortedObjects = append(sortedObjects, obj)
        }
    }

	//Формируем финальный результат
	result := &entity.ListingCardsPage{
		Objects:      sortedObjects,
		TotalCount:   paginatedIds.TotalCount, 
	}

	ucLogger.Debug(ctx, "Service finished successfully", nil)
	return result, nil

}