package searchadapter

import (
	"context"
	"encoding/json"
	"fmt"

	"storage-service-refactor/internal/adapters/incomingport"
	"storage-service-refactor/internal/service/outgoingport"

	"github.com/jackc/pgx/v5"
)

// SearchCount возвращает только количество (для динамического пересчета)
func (r *SearchAdapter) SearchCount(ctx context.Context, filters incomingport.SearchFilters) (uint64, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	// 1. Строим базовый запрос для COUNT
	queryBuilder := buildSearchQuery(filters, true)

	// 2. Конвертируем в SQL и аргументы
	sql, args, err := queryBuilder.ToSql()
	if err != nil {
		return 0, fmt.Errorf("%w: failed to build count sql: %v", outgoingport.ErrDataUnprocessable, err)
	}

	// 3. Выполняем запрос
	var count uint64
	err = r.pool.QueryRow(ctx, sql, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("%w: failed to execute count query: %v", outgoingport.ErrDatabaseAccess, err)
	}

	return count, nil
}

// SearchListings возвращает сырые данные для ленты
func (r *SearchAdapter) SearchListings(ctx context.Context, filters incomingport.SearchFilters) ([]incomingport.SearchItem, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	// 1. Строим базовый запрос для получения данных
	queryBuilder := buildSearchQuery(filters, false)

	// 2. Добавляем Сортировку
	switch filters.SortBy {
	case "price_asc":
		queryBuilder = queryBuilder.OrderBy("gp.price_usd ASC")
	case "price_desc":
		queryBuilder = queryBuilder.OrderBy("gp.price_usd DESC")
	default:
		// По умолчанию - самые свежие объявления на источнике
		queryBuilder = queryBuilder.OrderBy("gp.listed_at DESC NULLS LAST")
	}

	// 3. Добавляем Пагинацию
	if filters.Limit > 0 {
		queryBuilder = queryBuilder.Limit(filters.Limit)
	}
	if filters.Offset > 0 {
		queryBuilder = queryBuilder.Offset(filters.Offset)
	}

	// 4. Конвертируем билдер в SQL и аргументы
	sql, args, err := queryBuilder.ToSql()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to build search sql: %v", outgoingport.ErrDataUnprocessable, err)
	}

	// 5. Выполняем запрос
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to execute search query: %v", outgoingport.ErrDatabaseAccess, err)
	}
	defer rows.Close()

	// 6. Сканируем результаты
	// Используем `pgx.CollectRows` для эффективного сбора результатов
	// (или можно в цикле, как я писал ранее)
	results, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (incomingport.SearchItem, error) {
		var item incomingport.SearchItem
		var address, title *string
		var imagesBytes []byte

		// Сканируем master_id и payload
		err := row.Scan(&item.MasterID, &item.DuplicatesCount, &item.PriceUSD, &item.PriceBYN, &item.PriceType,
			&address, &title, &item.ParsedAt, &imagesBytes)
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
		return nil, fmt.Errorf("failed to scan search results: %w", err)
	}

	return results, nil
}


