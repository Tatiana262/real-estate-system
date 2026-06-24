package postgresadapter

import (
	"context"
	"errors"
	"fmt"

	"actualization-service-refactor/internal/domain/aggregate"
	"actualization-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// GetByID извлекает кампанию по UUID
func (r *CampaignRepository) GetByID(ctx context.Context, id uuid.UUID) (*aggregate.Campaign, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	query := `
		SELECT 
			id, source_code, category_code, location_code, 
			strategy, 
			interval_minutes, batch_size, is_active, last_run_at, created_by
		FROM parsing_campaigns
		WHERE id = $1
	`

	row := r.dbPool.QueryRow(ctx, query, id)
	campaign, err := r.scanRowToDomain(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: %v", outgoingport.ErrNotFound, err)
		}
		return nil, fmt.Errorf("%w: %v", outgoingport.ErrDatabaseAccess, err)
	}

	return campaign, nil
}
