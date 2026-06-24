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

func (r *SearchAdapter) GetBestItemDetails(ctx context.Context, masterID uuid.UUID) (*incomingport.DetailedItem, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	// Извлекаем только то, что помечено как is_best_in_cluster
	query := `
		SELECT 
			master_object_id, 
			status, 
			source, 
			ad_link, 
			price_usd, 
			price_byn, 
			currency, 
			price_type, 
			parsed_at, 
			archived_at, 
			raw_payload
		FROM general_properties 
		WHERE master_object_id = $1 AND is_best_in_cluster = true
		LIMIT 1
	`
	var item incomingport.DetailedItem
	var payload []byte
	var dbCurrency *string // Указатель для безопасного чтения NULL

	err := r.pool.QueryRow(ctx, query, masterID).Scan(
		&item.MasterID, 
		&item.Status, 
		&item.Source, 
		&item.AdLink, 
		&item.PriceUSD, 
		&item.PriceBYN, 
		&dbCurrency, // Сканируем в указатель
		&item.PriceType, 
		&item.ParsedAt, 
		&item.ArchivedAt, // pgx сам запишет сюда nil или дату
		&payload,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, outgoingport.ErrListingNotFound // Кластер не найден
		}
		return nil, fmt.Errorf("%w: %v", outgoingport.ErrDatabaseAccess, err)
	}

	if dbCurrency != nil {
		item.Currency = *dbCurrency
	}

	item.Payload = json.RawMessage(payload)
	return &item, nil
}

func (r *SearchAdapter) GetDuplicateItems(ctx context.Context, masterID uuid.UUID) ([]incomingport.DuplicateItem, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	// Исключаем "лучший" кластер (is_best_in_cluster = false).
	// Вытаскиваем нужные поля прямо из сырого JSONB!
	query := `
		SELECT 
			gp.master_object_id, 
			gp.source,         
			gp.ad_link,        
			gp.status, 
			gp.price_usd, 
			gp.price_byn,
			gp.price_type,
			gp.parsed_at,
			gp.raw_payload ->> 'address' AS address,
			gp.raw_payload ->> 'title' AS title,
			gp.raw_payload -> 'images' AS images_json
		FROM general_properties gp
		WHERE gp.master_object_id = $1 AND gp.is_best_in_cluster = false
		ORDER BY gp.listed_at DESC NULLS LAST
	`

	rows, err := r.pool.Query(ctx, query, masterID)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", outgoingport.ErrDatabaseAccess, err)
	}
	defer rows.Close()

	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (incomingport.DuplicateItem, error) {
		var item incomingport.DuplicateItem
		var address, title *string
		var imagesBytes []byte

		err := row.Scan(
			&item.MasterID, 
			&item.Source,      // <--- ДОБАВИЛИ
			&item.AdLink,      // <--- ДОБАВИЛИ
			&item.Status, 
			&item.PriceUSD, 
			&item.PriceBYN, 
			&item.PriceType,
			&item.ParsedAt,
			&address, 
			&title, 
			&imagesBytes,
		)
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

		// if item.Images == nil {
		// 	item.Images = []string{}
		// }

		return item, nil
	})
}

// func (r *SearchAdapter) GetClusterItems(ctx context.Context, masterID uuid.UUID) ([]incomingport.SearchItem, []incomingport.SearchItem, error) {
// 	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
// 	defer cancel()

// 	// Выбираем только активные объявления этого кластера.
// 	// Сначала те, что помечены как лучшие, затем по дате обновления.
// 	query := `
// 		SELECT
// 			master_object_id,
// 			status,
// 			raw_payload,
// 			is_best_in_cluster
// 		FROM general_properties
// 		WHERE master_object_id = $1
// 		ORDER BY is_best_in_cluster DESC, listed_at DESC
// 	` // AND status = 'active'

// 	rows, err := r.pool.Query(ctx, query, masterID)
// 	if err != nil {
// 		log.Println(err)
// 		return nil, nil, fmt.Errorf("%w: %v", outgoingport.ErrDatabaseAccess, err)
// 	}
// 	defer rows.Close()

// 	var best []incomingport.SearchItem
// 	var duplicates []incomingport.SearchItem

// 	for rows.Next() {
// 		var item incomingport.SearchItem
// 		var payload []byte
// 		var isBest bool

// 		if err := rows.Scan(&item.MasterID, &item.Status, &payload, &isBest); err != nil {
// 			return nil, nil, fmt.Errorf("%w: %v", outgoingport.ErrDataUnprocessable, err)
// 		}
// 		item.Payload = json.RawMessage(payload)

// 		if isBest {
// 			best = append(best, item)
// 		} else {
// 			duplicates = append(duplicates, item)
// 		}
// 	}

// 	return best, duplicates, nil
// }
