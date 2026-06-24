package postgresadapter

import (
	"context"
	"fmt"
	"time"

	"actualization-service-refactor/internal/domain/aggregate"
	"actualization-service-refactor/internal/service/outgoingport"
)

// FindDueCampaigns находит кампании, готовые к выполнению (планировщик)
func (r *CampaignRepository) FindDueCampaigns(ctx context.Context, now time.Time) ([]*aggregate.Campaign, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	query := `
		SELECT 
        id, source_code, category_code, location_code, 
        strategy,
        interval_minutes, batch_size, is_active, last_run_at, created_by
		FROM parsing_campaigns
		WHERE is_active = true 
		AND (
			last_run_at IS NULL 
			OR 
			(last_run_at + (interval_minutes || ' minutes')::INTERVAL) <= $1
		)
		FOR UPDATE SKIP LOCKED
	`

	rows, err := r.dbPool.Query(ctx, query, now)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", outgoingport.ErrDatabaseAccess, err)
	}
	defer rows.Close()

	var campaigns []*aggregate.Campaign
	for rows.Next() {
		campaign, err := r.scanRowToDomain(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan due campaign: %w", err)
		}
		campaigns = append(campaigns, campaign)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error while rows iteration: %w: %v", outgoingport.ErrDatabaseAccess, err)
	}

	return campaigns, nil
}
