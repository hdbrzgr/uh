package mongo

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// Index holds configuration for creating a MongoDB index.
type Index struct {
	Keys        bson.D
	Unique      bool
	Sparse      bool
	Name        string
	ExpireAfter time.Duration
}

// IndexInfo holds information about an existing MongoDB index.
type IndexInfo struct {
	Name   string
	Keys   bson.D
	Unique bool
}

// CreateIndex creates a single index on the collection using the provided Index configuration.
func CreateIndex(ctx context.Context, coll *mongo.Collection, index Index) error {
	idxModel := mongo.IndexModel{Keys: index.Keys}
	opts := options.Index()
	if index.Unique {
		opts.SetUnique(true)
	}
	if index.Sparse {
		opts.SetSparse(true)
	}
	if index.Name != "" {
		opts.SetName(index.Name)
	}
	if index.ExpireAfter > 0 {
		opts.SetExpireAfterSeconds(int32(index.ExpireAfter.Seconds()))
	}
	idxModel.Options = opts
	_, err := coll.Indexes().CreateOne(ctx, idxModel)
	return err
}

// CreateCompoundIndex creates a compound index on the collection using the given key specification.
func CreateCompoundIndex(ctx context.Context, coll *mongo.Collection, keys bson.D) error {
	return CreateIndex(ctx, coll, Index{Keys: keys})
}

// CreateTTLIndex creates a TTL index on the given field with the specified expiry duration.
func CreateTTLIndex(ctx context.Context, coll *mongo.Collection, field string, expiry time.Duration) error {
	return CreateIndex(ctx, coll, Index{
		Keys:        bson.D{{Key: field, Value: 1}},
		ExpireAfter: expiry,
	})
}

// DropIndex drops the named index from the collection.
func DropIndex(ctx context.Context, coll *mongo.Collection, name string) error {
	return coll.Indexes().DropOne(ctx, name)
}

// ListIndexes returns information about all indexes on the collection.
func ListIndexes(ctx context.Context, coll *mongo.Collection) ([]IndexInfo, error) {
	cursor, err := coll.Indexes().List(ctx)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var rawIndexes []bson.M
	if err := cursor.All(ctx, &rawIndexes); err != nil {
		return nil, err
	}
	indexes := make([]IndexInfo, 0, len(rawIndexes))
	for _, raw := range rawIndexes {
		info := IndexInfo{}
		if name, ok := raw["name"].(string); ok {
			info.Name = name
		}
		if unique, ok := raw["unique"].(bool); ok {
			info.Unique = unique
		}
		if keyDoc, ok := raw["key"].(bson.D); ok {
			info.Keys = keyDoc
		}
		indexes = append(indexes, info)
	}
	return indexes, nil
}
