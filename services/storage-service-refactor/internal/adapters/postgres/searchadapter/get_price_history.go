package searchadapter

import (
	"context"
	"fmt"
	"storage-service-refactor/internal/adapters/incomingport"
	"storage-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *SearchAdapter) GetPriceHistory(ctx context.Context, masterID uuid.UUID, interval string) ([]incomingport.PriceHistoryPoint, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()
	
	// Агрегируем по дням и берем минимальную цену.
	// Фильтруем по master_id и временному интервалу.
	query := `
	SELECT 
		DISTINCT ON (DATE_TRUNC('day', changed_at)) 
		DATE_TRUNC('day', changed_at) AS day,
		price_usd AS min_usd,
		price_byn AS corresponding_byn
	FROM price_history
	WHERE master_object_id = $1 
	AND changed_at >= NOW() - $2::interval
	ORDER BY 
		DATE_TRUNC('day', changed_at) ASC, 
		price_usd ASC;
	`

	rows, err := r.pool.Query(ctx, query, masterID, interval)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to fetch aggregated price history: %v", outgoingport.ErrDatabaseAccess, err)
	}
	defer rows.Close()

	results, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (incomingport.PriceHistoryPoint, error) {
		var p incomingport.PriceHistoryPoint
		err := row.Scan(&p.Day, &p.MinPriceUSD, &p.MinPriceBYN)
		if err != nil {
			return p, fmt.Errorf("%w: %v", outgoingport.ErrDataUnprocessable, err)
		}
		return p, nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to scan price history results: %w", err)
	}

	return results, nil
}