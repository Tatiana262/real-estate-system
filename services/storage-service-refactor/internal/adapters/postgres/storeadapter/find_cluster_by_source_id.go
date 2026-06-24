package storeadapter

import (
	"context"
	"fmt"
	"time"

	"storage-service-refactor/internal/contextkeys"
	"storage-service-refactor/internal/domain/aggregate"
	"storage-service-refactor/internal/domain/entity"
	"storage-service-refactor/internal/domain/valueobject"
	"storage-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// FindClusterBySourceID находит полный агрегат по уникальному ключу публикации.
func (r *StoreAdapter) FindClusterBySourceID(ctx context.Context, category valueobject.Category, sourceID valueobject.AdID) (*aggregate.PropertyCluster, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"adapter":   "PostgresAdapter",
		"method":    "FindClusterBySourceID",
		"ad_id":     sourceID.SourceAdID,
		"ad_source": sourceID.Source,
	})
	
	catSQL := getCategorySQL(category)

	query := fmt.Sprintf( `
		SELECT 
			m.id AS master_id, 
			m.created_at,
			m.updated_at,
			gp.id AS pub_id, 
			gp.source, gp.source_ad_id, gp.status, gp.deal_type, 
			gp.price_usd AS p_price_usd, 
			gp.price_byn AS p_price_byn, 
			gp.currency,
			gp.price_type,
			ST_X(gp.coordinates::geometry) AS lon, ST_Y(gp.coordinates::geometry) AS lat,
			reg.sys_name AS region_sys_name, 
			gp.osm_district, gp.osm_locality, gp.osm_subdistrict, gp.osm_microdistrict,
			gp.listed_at,
			gp.parsed_at, 
			gp.archived_at,
			gp.ad_link, 
			gp.seller_type, 
			gp.seller_name, 
			gp.is_best_in_cluster, 
			gp.raw_payload,
			cat.sys_name AS category_sys_name
			%s
		FROM master_objects m
		JOIN general_properties gp ON gp.master_object_id = m.id
		JOIN dict_categories cat ON cat.id = gp.category_id
		LEFT JOIN dict_regions reg ON reg.id = gp.region_id 
		%s
		WHERE m.id = (
			SELECT master_object_id 
			FROM general_properties 
			WHERE source = $1::source_enum AND source_ad_id = $2
		)
	`, catSQL.SelectFields, catSQL.Joins)

	rows, err := r.pool.Query(ctx, query, sourceID.Source, sourceID.SourceAdID)
	if err != nil {
		logger.Error(ctx, "Failed to execute query for cluster by source ID", err, nil)
		return nil, fmt.Errorf("%w: failed to execute query for cluster by source ID: %v", outgoingport.ErrDatabaseAccess, err)
	}
	defer rows.Close()

	// Используем тот же механизм сборки, что и в FindNearestClusters
	var masterID uuid.UUID
	var mCreatedAt, mUpdatedAt time.Time
	var pubs []*entity.AdPublication

	hasRows := false
	for rows.Next() {
		hasRows = true

		pub, mData, err := scanFullRow(ctx, rows, category)
		if err != nil {
			logger.Error(ctx, "Failed to scan full row", err, nil)
			return nil, err
		}

		masterID = mData.ID
		mCreatedAt = mData.CreatedAt
		mUpdatedAt = mData.UpdatedAt
		
		pubs = append(pubs, pub)
	}

	if err := rows.Err(); err != nil {
		logger.Error(ctx, "Rows iteration error", err, nil)
		return nil, fmt.Errorf("%w: rows iteration error: %v", outgoingport.ErrDatabaseAccess, err)
	}

	// Если запрос не вернул ни одной строки, значит такого sourceID в базе нет.
	if !hasRows {
		logger.Info(ctx, "No such object in db", nil)
		return nil, nil // Это не ошибка, это просто "не найдено"
	}

	var bestPrice *valueobject.PriceInfo 
	for _, pub := range pubs {
		if pub.IsBestInCluster {
			price := pub.GetNormalizedTotalPrice() 
			bestPrice = &price
			break
		}
	}

	if bestPrice == nil && len(pubs) > 0 {
		price := pubs[0].GetNormalizedTotalPrice()
		bestPrice = &price 
	}

	var clusterPrice valueobject.PriceInfo
	if bestPrice != nil {
		clusterPrice = *bestPrice
	}

	
	cluster := aggregate.RestorePropertyCluster(
		masterID,
		clusterPrice,
		mCreatedAt,
		mUpdatedAt,
		pubs,
	)

	return cluster, nil
}

// masterData - временная структура для данных из таблицы master_objects
type masterData struct {
	ID        uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
}

// scanFullRow инкапсулирует логику сканирования одной строки из нашего большого JOIN'а.
// Эта функция будет использоваться и в FindNearestClusters, и в FindClusterBySourceID.
func scanFullRow(ctx context.Context, row pgx.Row, category valueobject.Category) (*entity.AdPublication, masterData, error) {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"adapter": "PostgresAdapter",
		"method":  "scanFullRow",
	})

	var mData masterData

	// Переменные для публикации
	var pubID uuid.UUID
	var source, sourceAdID, status, dealType, categorySysName, adLink, sellerType, priceType, regionSysName  string
	var currency *string
	var pPriceUSD, pPriceBYN, lon, lat float64
	var parsedAt, listedAt time.Time
	var archivedAt *time.Time
	var isBestInCluster bool
	var rawPayload []byte
	
	var osmDistrict, osmLocality, osmSubdistrict, osmMicrodistrict *string
	var sellerName *string


	baseScanArgs := []any{
		&mData.ID, &mData.CreatedAt, &mData.UpdatedAt,
		&pubID, &source, &sourceAdID, &status, &dealType,
		&pPriceUSD, &pPriceBYN, &currency, &priceType,
		&lon, &lat,
		&regionSysName, &osmDistrict, &osmLocality, &osmSubdistrict, &osmMicrodistrict,
		&listedAt, &parsedAt, &archivedAt, &adLink,
		&sellerType, &sellerName, &isBestInCluster, &rawPayload,
		&categorySysName,
	}

	catSQL := getCategorySQL(category)
	specificScanArgs, buildSpecificAttrs := catSQL.GetScanArgs()

	totalScanArgs := append(baseScanArgs, specificScanArgs...)


	err := row.Scan(totalScanArgs...)
	if err != nil {
		logger.Error(ctx, "Failed to scan row", err, nil)
		return nil, masterData{}, fmt.Errorf("%w: failed to scan row: %v", outgoingport.ErrDataUnprocessable, err)
	}

	// --- 1. Восстанавливаем Value Objects ---
	adID, err := valueobject.NewAdID(source, sourceAdID)
	if err != nil {
		return nil, masterData{}, fmt.Errorf("failed to create ad id: %w", err)
	}
	originalCurrency := "" 
	if currency != nil {
		originalCurrency = *currency
	}

	pubPriceType, err := valueobject.NewPriceType(priceType)
	if err != nil {
		return nil, masterData{}, fmt.Errorf("failed to create publication price type: %w", err)
	}

	pubPrice, err := valueobject.NewPriceInfo(pPriceUSD, pPriceBYN, originalCurrency, pubPriceType)
	if err != nil {
		return nil, masterData{}, fmt.Errorf("failed to create publication price: %w", err)
	}
	pubLoc, err := valueobject.NewCoordinate(lon, lat)
	if err != nil {
		return nil, masterData{}, fmt.Errorf("failed to create publication location: %w", err)
	}
	pubStatus, err := valueobject.NewStatus(status)
	if err != nil {
		return nil, masterData{}, fmt.Errorf("failed to create publication status: %w", err)
	}
	pubDealType, err := valueobject.NewDealType(dealType)
	if err != nil {
		return nil, masterData{}, fmt.Errorf("failed to create publication deal type: %w", err)
	}
	pubCategory, err := valueobject.NewCategory(categorySysName)
	if err != nil {
		return nil, masterData{}, fmt.Errorf("failed to create publication category: %w", err)
	}
	pubSellerType, err := valueobject.NewSellerType(sellerType)
	if err != nil {
		return nil, masterData{}, fmt.Errorf("failed to create publication seller type: %w", err)
	}

	region, err := valueobject.NewRegion(regionSysName)
	if err != nil {
		return nil, masterData{}, fmt.Errorf("%w: corrupted DB data: invalid region '%s': %v", outgoingport.ErrDataUnprocessable, regionSysName, err)
	}
	osmAddress := valueobject.NewOSMAddress(region, osmDistrict, osmLocality, osmSubdistrict, osmMicrodistrict)

	attributes := buildSpecificAttrs()

	// --- 3. Создаем Сущность Публикации ---
	// Обратите внимание: мы передаем nil вместо эмбеддинга,
	// чтобы не гонять по сети 3 килобайта флоатов на каждую публикацию!
	// Домену вектор уже не нужен, поиск завершен.
	pub := entity.RestoreAdPublication(
		pubID, adID, pubStatus, pubCategory, pubDealType, pubPrice, pubLoc,
		osmAddress, listedAt, parsedAt, archivedAt, adLink, pubSellerType, sellerName,
		nil, // embedding!
		attributes, isBestInCluster, rawPayload,
	)

	return pub, mData, nil
}
