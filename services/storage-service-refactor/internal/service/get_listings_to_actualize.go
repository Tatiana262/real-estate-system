package service

import (
	"context"

	"storage-service-refactor/internal/adapters/incomingport"
	"storage-service-refactor/internal/contextkeys"
	"storage-service-refactor/internal/domain/valueobject"
	"storage-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

type ActualizationService struct {
	repo outgoingport.ActualizationRepository
}

func NewActualizationService(repo outgoingport.ActualizationRepository) *ActualizationService {
	return &ActualizationService{repo: repo}
}

func (s *ActualizationService) GetOldest(ctx context.Context, status string, limit int, category string, location string, source string) ([]incomingport.ActualizationListing, error) {
	st, err := valueobject.NewStatus(status)
	if err != nil {
		return nil, err
	}
	return s.repo.GetListingsByStatus(ctx, st, limit, category, location, source)
}

func (s *ActualizationService) GetClusterLinks(ctx context.Context, masterID uuid.UUID) ([]incomingport.ActualizationListing, error) {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"master_id": masterID.String(),
	})
	logger.Info(ctx, "Getting cluster items to actualize", nil)
	return s.repo.GetListingsByMasterID(ctx, masterID)
}
