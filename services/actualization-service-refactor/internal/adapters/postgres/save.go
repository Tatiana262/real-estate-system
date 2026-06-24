package postgresadapter

import (
	"context"
	"errors"
	"fmt"

	"actualization-service-refactor/internal/domain/aggregate"
	"actualization-service-refactor/internal/service/outgoingport"

	"github.com/jackc/pgx/v5/pgconn"
)

const uniqueViolationCode = "23505"

// Save создает новую запись
func (r *CampaignRepository) Save(ctx context.Context, campaign *aggregate.Campaign) error {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	query := `
		INSERT INTO parsing_campaigns 
			(id, source_code, category_code, location_code, strategy, interval_minutes, batch_size, is_active, last_run_at, created_by)
		VALUES 
			($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	target := campaign.Target()
	_, err := r.dbPool.Exec(ctx, query,
		campaign.ID(),
		target.Source(),
		target.Category(),
		target.Location(),
		campaign.Strategy().String(),
		campaign.IntervalMinutes(),
		campaign.BatchSize(),
		campaign.IsActive(),
		timeToPtr(campaign.LastRunAt()), // nil будет записан как NULL
		campaign.CreatedBy(),
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == uniqueViolationCode {
				return outgoingport.ErrCampaignAlreadyExists
			}
		}

		return fmt.Errorf("%w: %v", outgoingport.ErrDatabaseAccess, err)
	}
	return nil
}
