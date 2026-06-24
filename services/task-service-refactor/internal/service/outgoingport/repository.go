package outgoingport

import (
	"context"
	"time"

	"task-service-refactor/internal/domain/aggregate"

	"github.com/google/uuid"
)

type TaskRepository interface {
	Save(ctx context.Context, task *aggregate.Task) error
	Update(ctx context.Context, task *aggregate.Task) error
	GetByID(ctx context.Context, id uuid.UUID) (*aggregate.Task, error)
	
	GetUserTasks(ctx context.Context, userID uuid.UUID) ([]*aggregate.Task, error)
	GetByCampaignID(ctx context.Context, campaignID uuid.UUID) ([]*aggregate.Task, error)
	// FailStaleTasks(ctx context.Context, threshold time.Time) ([]*aggregate.Task, error)
	FindStaleTasks(ctx context.Context, threshold time.Time) ([]*aggregate.Task, error)

	DeleteById(ctx context.Context, id uuid.UUID) error
	DeleteByCampaignId(ctx context.Context, campId uuid.UUID) (int64, error)
}
