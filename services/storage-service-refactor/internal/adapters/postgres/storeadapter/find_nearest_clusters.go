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
	"github.com/pgvector/pgvector-go"
)

// FindNearestClusters ищет кластеры по вектору.
func (r *StoreAdapter) FindNearestClusters(ctx context.Context, category valueobject.Category, 
	embedding []float32, limit int, maxDistance float64) ([]*aggregate.PropertyCluster, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"adapter": "PostgresAdapter",
		"method":  "FindNearestClusters",
	})

	if len(embedding) == 0 {
		return nil, nil
	}

	// Преобразуем Go-слайс в тип для pgx
	queryVector := pgvector.NewVector(embedding)
	catSQL := getCategorySQL(category)

	// Оператор <=> вычисляет косинусное расстояние (Cosine Distance) в pgvector. , embedding <=> $1 AS distance
	// query := fmt.Sprintf(`
	// 	WITH closest_pubs AS (
	// 		SELECT master_object_id
	// 		FROM general_properties
	// 		WHERE 
	// 			embedding <=> $1 <= $2 
	// 			AND category_id = (SELECT id FROM dict_categories WHERE sys_name = $4::category_enum)
	// 		ORDER BY embedding <=> $1
	// 		LIMIT $3
	// 	),
	// 	matched_masters AS (
	// 		SELECT DISTINCT master_object_id FROM closest_pubs
	// 	)
	// 	SELECT 
	// 	m.id AS master_id, 
	// 	m.created_at, 
	// 	m.updated_at,
	// 	gp.id AS pub_id, 
	// 	gp.source, gp.source_ad_id, gp.status, gp.deal_type, 
	// 	gp.price_usd AS p_price_usd, 
	// 	gp.price_byn AS p_price_byn, 
	// 	gp.currency,
	// 	gp.price_type,
	// 	ST_X(gp.coordinates::geometry) AS lon, ST_Y(gp.coordinates::geometry) AS lat,
	// 	reg.sys_name AS region_sys_name, 
	// 	gp.osm_district, gp.osm_locality, gp.osm_subdistrict, gp.osm_microdistrict,
	// 	gp.listed_at, 
	// 	gp.parsed_at, 
	// 	gp.archived_at,
	// 	gp.ad_link, 
	// 	gp.seller_type, 
	// 	gp.seller_name, 
	// 	gp.is_best_in_cluster, 
	// 	gp.raw_payload,
	// 	cat.sys_name AS category_sys_name
	// 	%s 
	// 	FROM matched_masters mm
	// 	JOIN master_objects m ON m.id = mm.master_object_id
	// 	JOIN general_properties gp ON gp.master_object_id = m.id
	// 	JOIN dict_categories cat ON cat.id = gp.category_id
	// 	LEFT JOIN dict_regions reg ON reg.id = gp.region_id 
	// 	%s
	// `, catSQL.SelectFields, catSQL.Joins)

	query := fmt.Sprintf(`
		WITH closest_pubs AS (
            -- Находим минимальную дистанцию для каждого мастера
			SELECT master_object_id, MIN(embedding <=> $1) as min_distance
			FROM general_properties
			WHERE embedding <=> $1 <= $2 AND category_id = (SELECT id FROM dict_categories WHERE sys_name = $4::category_enum)
            GROUP BY master_object_id
			ORDER BY min_distance
			LIMIT $3
		)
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
		FROM closest_pubs mm -- <--- Используем напрямую closest_pubs
		JOIN master_objects m ON m.id = mm.master_object_id
		JOIN general_properties gp ON gp.master_object_id = m.id
		JOIN dict_categories cat ON cat.id = gp.category_id
		LEFT JOIN dict_regions reg ON reg.id = gp.region_id 
		%s
        ORDER BY mm.min_distance, m.id; 
	`, catSQL.SelectFields, catSQL.Joins)

	

	rows, err := r.pool.Query(ctx, query, queryVector, maxDistance, limit, category)
	if err != nil {
		logger.Error(ctx, "Failed to execute vector search", err, nil)
		return nil, fmt.Errorf("%w: failed to execute vector search: %v", outgoingport.ErrDatabaseAccess, err)
	}
	defer rows.Close()

	// Так как один Master имеет несколько Publications, SQL вернет несколько строк
	// для одного master_id. Мы сгруппируем их в памяти.

	type clusterData struct {
		CreatedAt   time.Time
		UpdatedAt   time.Time
		Pubs        []*entity.AdPublication
	}

	clustersMap := make(map[uuid.UUID]*clusterData)
	var orderedMasterIDs []uuid.UUID 

	for rows.Next() {
		pub, mData, err := scanFullRow(ctx, rows, category)
		if err != nil {
			return nil, err
		}

		// --- 4. Группируем в мапу мастеров ---
		cd, exists := clustersMap[mData.ID]
		if !exists {
			orderedMasterIDs = append(orderedMasterIDs, mData.ID)

			cd = &clusterData{
				CreatedAt:   mData.CreatedAt,
				UpdatedAt:   mData.UpdatedAt,
				Pubs:        make([]*entity.AdPublication, 0),
			}
			clustersMap[mData.ID] = cd
		}
		cd.Pubs = append(cd.Pubs, pub)
	}

	if err := rows.Err(); err != nil {
		logger.Error(ctx, "Rows iteration error", err, nil)
		return nil, fmt.Errorf("%w: rows iteration error: %v", outgoingport.ErrDatabaseAccess, err)
	}

	// --- 5. Собираем итоговые Агрегаты ---
	var result []*aggregate.PropertyCluster
	for _, masterID := range orderedMasterIDs {
		cd := clustersMap[masterID]

		var bestPrice *valueobject.PriceInfo
		for _, pub := range cd.Pubs {
			if pub.IsBestInCluster { // Вызов геттера со скобками
				price := pub.GetNormalizedTotalPrice() 
				bestPrice = &price
				break
			}
		}

		if bestPrice == nil && len(cd.Pubs) > 0 {
			price := cd.Pubs[0].GetNormalizedTotalPrice()
			bestPrice = &price
		}

		var clusterPrice valueobject.PriceInfo
		if bestPrice != nil {
			clusterPrice = *bestPrice
		}

		cluster := aggregate.RestorePropertyCluster(
			masterID,
			clusterPrice,
			cd.CreatedAt,
			cd.UpdatedAt,
			cd.Pubs,
		)
		result = append(result, cluster)
	}

	return result, nil
}
