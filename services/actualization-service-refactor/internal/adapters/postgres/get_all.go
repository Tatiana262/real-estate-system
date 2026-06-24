package postgresadapter

import (
	"context"
	"fmt"

	"actualization-service-refactor/internal/domain/aggregate"
	"actualization-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

// GetAll для вывода списка в UI
func (r *CampaignRepository) GetAll(ctx context.Context, userID uuid.UUID) ([]*aggregate.Campaign, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	query := `
		SELECT 
			id, source_code, category_code, location_code, 
			strategy,
			interval_minutes, batch_size, is_active, last_run_at, created_by
		FROM parsing_campaigns
		WHERE created_by = $1
		ORDER BY id
	`

	rows, err := r.dbPool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", outgoingport.ErrDatabaseAccess, err)
	}
	defer rows.Close()

	var campaigns []*aggregate.Campaign
	for rows.Next() {
		campaign, err := r.scanRowToDomain(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan campaign: %w", err)
		}
		campaigns = append(campaigns, campaign)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error while rows iteration: %w: %v", outgoingport.ErrDatabaseAccess, err)
	}

	return campaigns, nil
}
