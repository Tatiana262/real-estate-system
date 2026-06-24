package storeadapter

import (
	"context"
	"fmt"

	"storage-service-refactor/internal/contextkeys"
	"storage-service-refactor/internal/domain/valueobject"
	"storage-service-refactor/internal/service/outgoingport"

	"github.com/jackc/pgx/v5"
)

func (r *StoreAdapter) BulkPing(ctx context.Context, pings []valueobject.PingTask) error {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()
	
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"adapter": "PostgresAdapter",
		"method":  "BulkPing",
	})
	
	if len(pings) == 0 {
		return nil
	}

	batch := &pgx.Batch{}

	for _, p := range pings {
		batch.Queue(`
			UPDATE general_properties 
			SET 
				parsed_at = $1,
				listed_at = $2
			WHERE source = $3::source_enum AND source_ad_id = $4
		`, p.ParsedAt, p.UpdatedAt, p.SourceID.Source, p.SourceID.SourceAdID)
	}

	br := r.pool.SendBatch(ctx, batch)
	defer br.Close()

	for i := 0; i < batch.Len(); i++ {
		_, err := br.Exec()
		if err != nil {
			logger.Error(ctx, "Ping failed for record", err, outgoingport.Fields{
				"ad_id": pings[i].SourceID.SourceAdID,
				"ad_source": pings[i].SourceID.Source,
			})
			return fmt.Errorf("%w: ping failed for record with ad_id %s: %v", outgoingport.ErrDatabaseAccess, pings[i].SourceID.SourceAdID, err)
		}
	}

	return nil
}




