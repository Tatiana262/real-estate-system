package postgresadapter

import (
	"context"
	"fmt"
	"time"

	"realt-parser-service-refactor/internal/contextkeys"
	"realt-parser-service-refactor/internal/domain/valueobject"
	"realt-parser-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

func (r *PostgresAdapter) UpdateSourceProgress(ctx context.Context, criteriaID uuid.UUID, sourceType valueobject.SourceType, lastRunTime time.Time) error {
	dbCtx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"adapter":     "PostgresAdapter",
		"method":      "UpdateSourceProgress",
		"criteria_id": criteriaID,
		"source_type": sourceType,
		"new_time":    lastRunTime.String(),
	})

	query := `
		INSERT INTO search_progress (criteria_id, source_id, last_ad_time, updated_at)
		VALUES (
			$1, 
			(SELECT id FROM fetch_sources WHERE code = $2), 
			$3, 
			NOW()
		)
		ON CONFLICT (criteria_id, source_id) 
		DO UPDATE SET 
			last_ad_time = GREATEST(search_progress.last_ad_time, EXCLUDED.last_ad_time),
			updated_at = NOW();
	`

	_, err := r.dbPool.Exec(dbCtx, query, criteriaID, string(sourceType), lastRunTime)
	if err != nil {
		logger.Error(ctx, "Failed to update progress in database", err, nil)
		return fmt.Errorf("%w: exec failed: %v", outgoingport.ErrDatabaseAccess, err)
	}

	return nil
}
