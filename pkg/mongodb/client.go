package mongodb

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Client struct {
	db     *mongo.Database
	client *mongo.Client
}

func NewClient(ctx context.Context, uri, dbName string) (*Client, error) {
	clientOptions := options.Client().ApplyURI(uri).
		SetMaxPoolSize(50).
		SetMinPoolSize(10).
		SetMaxConnIdleTime(5 * time.Minute)

	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, err
	}
	if err := client.Ping(ctx, nil); err != nil {
		return nil, err
	}
	return &Client{
		db:     client.Database(dbName),
		client: client,
	}, nil
}

func (c *Client) Database() *mongo.Database {
	return c.db
}

func (c *Client) Close(ctx context.Context) error {
	return c.client.Disconnect(ctx)
}

// // Insert — просто вставляет любой документ в любую коллекцию
// func (c *Client) Insert(ctx context.Context, collection string, doc interface{}) error {
// 	_, err := c.db.Collection(collection).InsertOne(ctx, doc)
// 	return err
// }

// // Upsert — обновляет по фильтру или вставляет
// func (c *Client) Upsert(ctx context.Context, collection string, filter interface{}, update interface{}) error {
// 	opts := options.Update().SetUpsert(true)
// 	_, err := c.db.Collection(collection).UpdateOne(ctx, filter, update, opts)
// 	return err
// }

// func (c *Client) Disconnect(ctx context.Context) error {
// 	return c.db.Client().Disconnect(ctx)
// }
