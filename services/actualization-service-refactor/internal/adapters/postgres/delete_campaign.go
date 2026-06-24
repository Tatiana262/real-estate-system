package postgresadapter

import (
	"context"
	"fmt"

	"actualization-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

func (r *CampaignRepository) Delete(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	query := `
		DELETE FROM parsing_campaigns WHERE id=$1
	`

	tag, err := r.dbPool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("%w: %v", outgoingport.ErrDatabaseAccess, err)
	}

	if tag.RowsAffected() == 0 {
		return outgoingport.ErrNotFound 
	}

	return nil
}
