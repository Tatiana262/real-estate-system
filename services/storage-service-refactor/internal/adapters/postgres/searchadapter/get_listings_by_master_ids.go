package searchadapter

import (
	"context"
	"encoding/json"
	"fmt"

	"storage-service-refactor/internal/adapters/incomingport"
	"storage-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *SearchAdapter) GetBestListingsByMasterIDs(ctx context.Context, masterIDs []uuid.UUID) ([]incomingport.SearchItem, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	if len(masterIDs) == 0 {
		return nil, nil
	}

	query := `
		SELECT 
			gp.master_object_id, 
			m.duplicates_count, 
			gp.price_usd,
			gp.price_byn,
			gp.price_type,	
			gp.raw_payload ->> 'address' AS address,
			gp.raw_payload ->> 'title' AS title,
			gp.parsed_at,

			gp.status,

			gp.raw_payload -> 'images' AS images_json
			
		FROM general_properties gp
		JOIN master_objects m ON m.id = gp.master_object_id
		WHERE gp.master_object_id = ANY($1) 
		  AND gp.is_best_in_cluster = true  
		
	` // 	  AND status = 'active'

	rows, err := r.pool.Query(ctx, query, masterIDs)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to execute query for favorites: %v", outgoingport.ErrDatabaseAccess, err)
	}
	defer rows.Close()

	results, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (incomingport.SearchItem, error) {
		var item incomingport.SearchItem
		var address, title *string
		var imagesBytes []byte

		err := row.Scan(&item.MasterID, &item.DuplicatesCount, &item.PriceUSD, &item.PriceBYN, &item.PriceType,
			&address, &title, &item.ParsedAt, &item.Status, &imagesBytes)
		if err != nil {
			return item, fmt.Errorf("%w: %v", outgoingport.ErrDataUnprocessable, err)
		}

		if address != nil {
			item.Address = *address
		}
		if title != nil {
			item.Title = *title
		}

		if len(imagesBytes) > 0 && string(imagesBytes) != "null" {
			if err := json.Unmarshal(imagesBytes, &item.Images); err != nil {
				return item, fmt.Errorf("failed to unmarshal images: %w", err)
			}
		}

		return item, nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to scan listings by master ids results: %w", err)
	}

	return results, nil
}
