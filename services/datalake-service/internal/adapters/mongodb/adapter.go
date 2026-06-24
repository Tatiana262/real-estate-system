package mongodbadapter

import (
	"context"
	"fmt"
	"real-estate-system/pkg/mongodb"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type MongoAdapter struct {
	col *mongo.Collection
}

func NewMongoAdapter(client *mongodb.Client, collectionName string) (*MongoAdapter, error) {
	col := client.Database().Collection(collectionName)

	repo := &MongoAdapter{col: col}
	
	if err := repo.createIndexes(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to create mongo indexes: %w", err)
	}

	return repo, nil
}

func (r *MongoAdapter) createIndexes(ctx context.Context) error {
	// Создаем составной индекс: Source + SourceAdID + FirstSeenAt (по убыванию)
	// Это критически важно для быстрой работы FindLatestVersions
	indexModel := mongo.IndexModel{
		Keys: bson.D{
			{Key: "source", Value: 1},
			{Key: "source_ad_id", Value: 1},
			{Key: "first_seen_at", Value: -1}, // -1 значит сортировка по убыванию времени
		},
	}

	_, err := r.col.Indexes().CreateOne(ctx, indexModel)
	return err
}