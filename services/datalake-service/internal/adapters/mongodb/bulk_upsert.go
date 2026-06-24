package mongodbadapter

import (
	"context"
	"fmt"

	"datalake-service/internal/domain/aggregate"
	"datalake-service/internal/service/outgoingport"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (r *MongoAdapter) BulkUpsert(ctx context.Context, results []*aggregate.Listing) error {
	if len(results) == 0 {
		return nil 
	}

	var models []mongo.WriteModel

	for _, res := range results {
		if res.IsNewVersion() {
			// 1. ЭТО НОВАЯ ВЕРСИЯ. Делаем тяжелый Insert.
			doc := mapVersionToDoc(res)
			models = append(models, mongo.NewInsertOneModel().SetDocument(doc))

		} else {
			// 2. ЭТО ПИНГ. Делаем супер-легкий UpdateOne ($set).
			filter := bson.M{"_id": res.LatestVersion().ID()} // Ищем по нашему UUID v5
			update := bson.M{"$set": bson.M{
				"last_seen_at": res.LatestVersion().LastSeenAt(),
				"raw_data":     res.LatestVersion().RawData().GetPayload(),
			}}

			models = append(models, mongo.NewUpdateOneModel().SetFilter(filter).SetUpdate(update))
		}
	}

	// Отправляем все операции одним сетевым пакетом!
	_, err := r.col.BulkWrite(ctx, models, options.BulkWrite().SetOrdered(false))
	if err != nil {
		return fmt.Errorf("%w: failed to bulk write listings: %v", outgoingport.ErrDatabaseAccess, err)
	}
	return nil
}
