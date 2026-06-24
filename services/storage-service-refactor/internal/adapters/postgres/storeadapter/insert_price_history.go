package storeadapter

import (
	"context"
	"fmt"

	"storage-service-refactor/internal/contextkeys"
	"storage-service-refactor/internal/service/outgoingport"

	"github.com/jackc/pgx/v5"
)

func (r *StoreAdapter) BulkInsertPriceHistory(ctx context.Context, records []outgoingport.PriceHistoryRecord) error {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()
	
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"adapter": "PostgresAdapter",
		"method":  "BulkInsertPriceHistory",
	})

	if len(records) == 0 {
		logger.Debug(ctx, "No price history records", nil)
		return nil
	}

	batch := &pgx.Batch{}

	for _, record := range records {
		batch.Queue(`
			INSERT INTO price_history (master_object_id, price_usd, price_byn)
			VALUES ($1, $2, $3)
		`, record.MasterID, record.Price.USD, record.Price.BYN)
	}

	br := r.pool.SendBatch(ctx, batch)
	defer br.Close()

	for i := 0; i < batch.Len(); i++ {
		_, err := br.Exec()
		if err != nil {
			logger.Error(ctx, "Failed to insert price history at index", err, outgoingport.Fields{
				"master_object_id": records[i].MasterID.String(),
			})
			return fmt.Errorf("%w: failed to insert price history for master_object_id %s: %v", 
				outgoingport.ErrDatabaseAccess, records[i].MasterID.String(), err)
		}
	}

	return nil
}
