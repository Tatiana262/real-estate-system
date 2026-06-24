package searchadapter

import (
	"context"
	"fmt"
	"storage-service-refactor/internal/adapters/incomingport"
	"storage-service-refactor/internal/service/outgoingport"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

func (r *SearchAdapter) GetDictCategories(ctx context.Context) ([]incomingport.DictionaryItem, error) {
	return r.getGenericDict(ctx, "dict_categories")
}

func (r *SearchAdapter) GetDictRegions(ctx context.Context) ([]incomingport.DictionaryItem, error) {
	return r.getGenericDict(ctx, "dict_regions")
}

func (r *SearchAdapter) GetDictRepairTypes(ctx context.Context) ([]incomingport.DictionaryItem, error) {
	return r.getGenericDict(ctx, "dict_repair_types")
}

func (r *SearchAdapter) GetDictBathroomTypes(ctx context.Context) ([]incomingport.DictionaryItem, error) {
	return r.getGenericDict(ctx, "dict_bathroom_types")
}
	
func (r *SearchAdapter) GetDictBalconyTypes(ctx context.Context) ([]incomingport.DictionaryItem, error) {
	return r.getGenericDict(ctx, "dict_balcony_types")
}
	
func (r *SearchAdapter) GetDictWallMaterials(ctx context.Context) ([]incomingport.DictionaryItem, error) {
	return r.getGenericDict(ctx, "dict_wall_materials")
}


func (r *SearchAdapter) GetDictHouseTypes(ctx context.Context) ([]incomingport.DictionaryItem, error) {
	return r.getGenericDict(ctx, "dict_house_types")
}

func (r *SearchAdapter) GetDictRoofMaterials(ctx context.Context) ([]incomingport.DictionaryItem, error) {
	return r.getGenericDict(ctx, "dict_roof_materials")
}

func (r *SearchAdapter) GetDictWaterTypes(ctx context.Context) ([]incomingport.DictionaryItem, error) {
	return r.getGenericDict(ctx, "dict_water_types")
}

func (r *SearchAdapter) GetDictHeatingTypes(ctx context.Context) ([]incomingport.DictionaryItem, error) {
	return r.getGenericDict(ctx, "dict_heating_types")
}

func (r *SearchAdapter) GetDictSewageTypes(ctx context.Context) ([]incomingport.DictionaryItem, error) {
	return r.getGenericDict(ctx, "dict_sewage_types")
}

func (r *SearchAdapter) GetDictGasTypes(ctx context.Context) ([]incomingport.DictionaryItem, error) {
	return r.getGenericDict(ctx, "dict_gas_types")
}

func (r *SearchAdapter) GetDictLandRights(ctx context.Context) ([]incomingport.DictionaryItem, error) {
	return r.getGenericDict(ctx, "dict_land_rights")
}

func (r *SearchAdapter) GetCommercialTypes(ctx context.Context) ([]incomingport.DictionaryItem, error) {
	return r.getGenericDict(ctx, "dict_commercial_types")
}

func (r *SearchAdapter) GetGarageTypes(ctx context.Context) ([]incomingport.DictionaryItem, error) {
	return r.getGenericDict(ctx, "dict_garage_types")
}

func (r *SearchAdapter) GetParkingTypes(ctx context.Context) ([]incomingport.DictionaryItem, error) {
	return r.getGenericDict(ctx, "dict_parking_types")
}

func (r *SearchAdapter) GetHotelTypes(ctx context.Context) ([]incomingport.DictionaryItem, error) {
	return r.getGenericDict(ctx, "dict_hotel_types")
}

func (r *SearchAdapter) getGenericDict(ctx context.Context, tableName string) ([]incomingport.DictionaryItem, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	query := fmt.Sprintf("SELECT sys_name, title_ru FROM %s ORDER BY title_ru ASC", tableName)
	
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", outgoingport.ErrDatabaseAccess, err)
	}
	defer rows.Close()

	results, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (incomingport.DictionaryItem, error) {
		var item incomingport.DictionaryItem
		err := row.Scan(&item.SysName, &item.TitleRu)
		if err != nil {
			return item, fmt.Errorf("%w: %v", outgoingport.ErrDataUnprocessable, err)
		}
		return item, err
	})
	if err != nil {
		return nil, fmt.Errorf("failed to scan dict %s results: %w", tableName, err)
	}

	return results, nil
}


func (r *SearchAdapter) GetDealTypes(ctx context.Context) ([]incomingport.DictionaryItem, error) {
	
	query := `
		SELECT unnest(enum_range(NULL::deal_type_enum))::text AS sys_name;
	`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", outgoingport.ErrDatabaseAccess, err)
	}
	defer rows.Close()

	
	dealTypeTitles := map[string]string{
		"sale":       "Продажа",
		"rent":       "Аренда",
		"daily_rent": "Посуточная аренда",
	}

	results, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (incomingport.DictionaryItem, error) {
		var sysName string
		err := row.Scan(&sysName)
		if err != nil {
			return incomingport.DictionaryItem{}, fmt.Errorf("%w: %v", outgoingport.ErrDataUnprocessable, err)
		}
		return incomingport.DictionaryItem{
			SysName: sysName,
			TitleRu: dealTypeTitles[sysName], // Подставляем русский перевод
		}, nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to scan dict deal_types results: %w", err)
	}

	return results, nil
}

func (r *SearchAdapter) GetSellerTypes(ctx context.Context) ([]incomingport.DictionaryItem, error) {
	// Вытаскиваем все значения ENUM
	// query := `
	// 	SELECT unnest(enum_range(NULL::seller_type_enum))::text AS sys_name;
	// `
	// rows, err := r.pool.Query(ctx, query)
	// if err != nil {
	// 	return nil, fmt.Errorf("%w: %v", outgoingport.ErrDatabaseAccess, err)
	// }
	// defer rows.Close()

	// // Ручной маппинг на русский язык
	sellerTypeTitles := map[string]string{
		"owner":     "Собственник",
		"agency":    "Агентство",
	}

	var items []incomingport.DictionaryItem
	// for rows.Next() {
	// 	var sysName string
	// 	if err := rows.Scan(&sysName); err != nil {
	// 		return nil, err
	// 	}

	// 	if sysName == "unknown" {
	// 		continue 
	// 	}

	// 	items = append(items, incomingport.DictionaryItem{
	// 		SysName: sysName,
	// 		TitleRu: sellerTypeTitles[sysName],
	// 	})
	// }

	for sysName, title := range sellerTypeTitles {
		items = append(items, incomingport.DictionaryItem{
			SysName: sysName,
			TitleRu: title,
		})
	}

	// if err := rows.Err(); err != nil {
	// 	return nil, fmt.Errorf("%w: rows iteration error: %v", outgoingport.ErrDatabaseAccess, err)
	// }

	return items, nil
}



func (r *SearchAdapter) GetFilteredOSMValues(ctx context.Context, columnName string, filters incomingport.LocationDictFilters) ([]string, error) {
	// Базовый запрос
	queryBuilder := psql.Select(columnName).
		Distinct().
		From("general_properties").
		Where(fmt.Sprintf("%s IS NOT NULL AND %s != ''", columnName, columnName))

	// КАСКАДНЫЕ ФИЛЬТРЫ: Применяем только те, что "выше" по иерархии
	queryBuilder = queryBuilder.Where(fmt.Sprintf("%s NOT LIKE '%%сельский Совет%%'", columnName))
	
	// Если пользователь уже выбрал регион
	if filters.RegionSysName != nil && *filters.RegionSysName != "" {
		queryBuilder = queryBuilder.Where(
			"region_id = (SELECT id FROM dict_regions WHERE sys_name = ?)", 
			*filters.RegionSysName,
		)
	}

	// Если пользователь уже выбрал район
	if filters.District != nil && *filters.District != "" {
		queryBuilder = queryBuilder.Where(sq.Eq{"osm_district": *filters.District})
	}

	// Если пользователь уже выбрал населенный пункт (критично для микрорайонов!)
	if filters.Locality != nil && *filters.Locality != "" {
		
		queryBuilder = queryBuilder.Where(sq.Eq{"osm_locality": *filters.Locality})
	}

	if filters.Subdistrict != nil && *filters.Subdistrict != "" {
		queryBuilder = queryBuilder.Where(sq.Eq{"osm_subdistrict": *filters.Subdistrict})
	}

	queryBuilder = queryBuilder.OrderBy(fmt.Sprintf("%s ASC", columnName))

	sql, args, err := queryBuilder.ToSql()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to build dict query: %v", outgoingport.ErrDataUnprocessable, err)
	}

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to execute location dicts query: %v", outgoingport.ErrDatabaseAccess, err)
	}
	defer rows.Close()

	results, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (string, error) {
		var val string
		err := row.Scan(&val)
		if err != nil {
			return "", fmt.Errorf("%w: %v", outgoingport.ErrDataUnprocessable, err)
		}
		return val, nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to scan location dicts results: %w", err)
	}

	return results, nil

}