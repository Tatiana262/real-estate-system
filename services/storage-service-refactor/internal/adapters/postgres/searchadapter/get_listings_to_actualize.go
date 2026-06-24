package searchadapter

import (
	"context"
	"fmt"

	"storage-service-refactor/internal/adapters/incomingport"
	"storage-service-refactor/internal/domain/valueobject"
	"storage-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *SearchAdapter) GetListingsByStatus(ctx context.Context, status valueobject.Status, limit int,
	category, location, source string,
) ([]incomingport.ActualizationListing, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	query := `
		SELECT source_ad_id, source, ad_link 
		FROM general_properties 
		WHERE status = $1::status_enum AND
			category_id = (SELECT id FROM dict_categories WHERE sys_name = $2) AND
			region_id = (SELECT id FROM dict_regions WHERE sys_name = $3) AND
			source = $4::source_enum
		ORDER BY parsed_at ASC 
		LIMIT $5
	`

	rows, err := r.pool.Query(ctx, query, status, category, location, source, limit)
	if err != nil {
		return nil, fmt.Errorf("query listings by status failed: %w", err)
	}
	defer rows.Close()

	results, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (incomingport.ActualizationListing, error) {
		var l incomingport.ActualizationListing
		err := row.Scan(&l.SourceID, &l.Source, &l.AdLink)
		if err != nil {
			return l, fmt.Errorf("%w: %v", outgoingport.ErrDataUnprocessable, err)
		}
		return l, nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to scan listings for actualization results: %w", err)
	}

	return results, nil
}

func (r *SearchAdapter) GetListingsByMasterID(ctx context.Context, masterID uuid.UUID) ([]incomingport.ActualizationListing, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()
	
	query := `
		SELECT source_ad_id, source, ad_link 
		FROM general_properties 
		WHERE master_object_id = $1
	`

	rows, err := r.pool.Query(ctx, query, masterID)
	if err != nil {
		return nil, fmt.Errorf("query listings by master_id failed: %w", err)
	}
	defer rows.Close()

	results, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (incomingport.ActualizationListing, error) {
		var l incomingport.ActualizationListing
		err := row.Scan(&l.SourceID, &l.Source, &l.AdLink)
		if err != nil {
			return l, fmt.Errorf("%w: %v", outgoingport.ErrDataUnprocessable, err)
		}
		return l, nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to scan listings for actualization results: %w", err)
	}

	return results, nil
}
