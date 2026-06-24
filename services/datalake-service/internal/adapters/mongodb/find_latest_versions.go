package mongodbadapter

import (
	"context"
	"datalake-service/internal/contextkeys"
	"datalake-service/internal/domain/entity"
	"datalake-service/internal/domain/valueobject"
	"datalake-service/internal/service/outgoingport"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func (r *MongoAdapter) FindLatestVersions(ctx context.Context, ids []valueobject.AdID) (map[valueobject.AdID]*entity.ListingVersion, []valueobject.AdID, error) {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"adapter":     "MongoAdapter",
		"method":      "FindLatestVersions",
	})
	
	resultMap := make(map[valueobject.AdID]*entity.ListingVersion)
	var corruptAdIDs []valueobject.AdID

	if len(ids) == 0 {
		return resultMap, nil, nil
	}

	orConditions := bson.A{}
	for _, id := range ids {
		orConditions = append(orConditions, bson.M{
			"source":       id.Source.String(),
			"source_ad_id": id.SourceAdID,
		})
	}

	// 2. Строим Aggregation Pipeline
	pipeline := mongo.Pipeline{
		// Шаг 1: Оставляем только нужные объявления
		bson.D{bson.E{Key: "$match", Value: bson.D{bson.E{Key: "$or", Value: orConditions}}}},

		// Шаг 2: Сортируем так, чтобы самые новые (по дате добавления) были сверху
		bson.D{bson.E{Key: "$sort", Value: bson.D{bson.E{Key: "first_seen_at", Value: -1}}}},

		// Шаг 3: Группируем по (Source, SourceAdID) и берем ПЕРВЫЙ документ из группы ($$ROOT)
		bson.D{bson.E{Key: "$group", Value: bson.D{
			bson.E{Key: "_id", Value: bson.D{
				bson.E{Key: "source", Value: "$source"},
				bson.E{Key: "source_ad_id", Value: "$source_ad_id"},
			}},
			bson.E{Key: "latest_doc", Value: bson.D{
				bson.E{Key: "$first", Value: "$$ROOT"},
			}},
		}}},
	}

	// 3. Выполняем запрос
	cursor, err := r.col.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: mongo aggregation failed: %v", outgoingport.ErrDatabaseAccess, err)
	}
	defer cursor.Close(ctx)

	// 4. Читаем результаты и мапим в Domain Entity
	for cursor.Next(ctx) {
		var aggResult AggregationResult
		if err := cursor.Decode(&aggResult); err != nil {
			return nil, nil, fmt.Errorf("%w: failed to decode aggregation result: %v", outgoingport.ErrDataUnprocessable, err)
		}
		
		// Маппинг BSON -> Value Objects
		doc := aggResult.LatestDoc
		adID, err := valueobject.NewAdID(doc.Source, doc.SourceAdID)
		if err != nil {
			logger.Error(ctx, "Corrupted data in DB: invalid source or ad_id, skipping", err, outgoingport.Fields{"db_id": doc.ID})
			continue
		}
		rawData, err := valueobject.NewRawData(doc.RawData)
		if err != nil {
			logger.Error(ctx, "Failed to create raw data", err, outgoingport.Fields{
				"source": doc.Source,
				"source_ad_id": doc.SourceAdID,
			})
			corruptAdIDs = append(corruptAdIDs, adID)
			continue
		}

		status, err := valueobject.NewStatus(doc.Status)
		if err != nil {
			logger.Error(ctx, "Failed to create status", err, outgoingport.Fields{ "status": doc.Status })
			corruptAdIDs = append(corruptAdIDs, adID)
			continue
		}

		// Восстанавливаем сущность из БД
		latestVersion, err := entity.RestoreListingVersion(
			doc.ID,
			doc.Category,
			doc.FirstSeenAt,
			doc.LastSeenAt,
			doc.ContentHash,
			doc.SemanticHash,
			rawData,
			status,
		)
		if err != nil {
			logger.Error(ctx, "Failed to restore listing version", err, outgoingport.Fields{ "id": doc.ID })
			corruptAdIDs = append(corruptAdIDs, adID)
			continue
		}

		resultMap[adID] = latestVersion
	}

	if err := cursor.Err(); err != nil {
		return nil, nil, fmt.Errorf("%w: iteration error: %v", outgoingport.ErrDatabaseAccess, err)
	}

	return resultMap, corruptAdIDs, nil
}