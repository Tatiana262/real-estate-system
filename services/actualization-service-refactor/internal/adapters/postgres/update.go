package postgresadapter

import (
	"context"
	"fmt"

	"actualization-service-refactor/internal/domain/aggregate"
	"actualization-service-refactor/internal/service/outgoingport"
)

// Update обновляет динамические поля расписания
func (r *CampaignRepository) Update(ctx context.Context, campaign *aggregate.Campaign) error {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	query := `
		UPDATE parsing_campaigns
		SET interval_minutes = $1, 
		    batch_size = $2, 
		    is_active = $3, 
		    last_run_at = $4
		WHERE id = $5
	`

	tag, err := r.dbPool.Exec(ctx, query,
		campaign.IntervalMinutes(),
		campaign.BatchSize(),
		campaign.IsActive(),
		timeToPtr(campaign.LastRunAt()),
		campaign.ID(),
	)
	if err != nil {
		return fmt.Errorf("%w: %v", outgoingport.ErrDatabaseAccess, err)
	}

	if tag.RowsAffected() == 0 {
		return outgoingport.ErrNotFound
	}
	
	return nil
}
