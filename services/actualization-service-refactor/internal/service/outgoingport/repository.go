package outgoingport

import (
	"context"
	"time"

	"actualization-service-refactor/internal/domain/aggregate"

	"github.com/google/uuid"
)

// CampaignRepository отвечает за работу с базой данных (Postgres)
type CampaignRepository interface {
	Save(ctx context.Context, campaign *aggregate.Campaign) error
	Update(ctx context.Context, campaign *aggregate.Campaign) error
	GetByID(ctx context.Context, id uuid.UUID) (*aggregate.Campaign, error)

	// FindDueCampaigns находит кампании, которым пора запускаться (для крона)
	FindDueCampaigns(ctx context.Context, now time.Time) ([]*aggregate.Campaign, error)

	// GetAll используется для фронтенда (админки)
	GetAll(ctx context.Context, userID uuid.UUID) ([]*aggregate.Campaign, error)

	Delete(ctx context.Context, id uuid.UUID) error 
}
