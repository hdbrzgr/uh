package mongo

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

type BulkBuilder struct {
	models []mongo.WriteModel
}

func NewBulk() *BulkBuilder {
	return &BulkBuilder{}
}

func (b *BulkBuilder) InsertOne(doc any) *BulkBuilder {
	b.models = append(b.models, &mongo.InsertOneModel{Document: doc})
	return b
}

func (b *BulkBuilder) UpdateOne(filter any, update any) *BulkBuilder {
	b.models = append(b.models, &mongo.UpdateOneModel{Filter: filter, Update: update})
	return b
}

func (b *BulkBuilder) UpdateMany(filter any, update any) *BulkBuilder {
	b.models = append(b.models, &mongo.UpdateManyModel{Filter: filter, Update: update})
	return b
}

func (b *BulkBuilder) ReplaceOne(filter any, doc any) *BulkBuilder {
	b.models = append(b.models, &mongo.ReplaceOneModel{Filter: filter, Replacement: doc})
	return b
}

func (b *BulkBuilder) DeleteOne(filter any) *BulkBuilder {
	b.models = append(b.models, &mongo.DeleteOneModel{Filter: filter})
	return b
}

func (b *BulkBuilder) DeleteMany(filter any) *BulkBuilder {
	b.models = append(b.models, &mongo.DeleteManyModel{Filter: filter})
	return b
}

func (b *BulkBuilder) Build() []mongo.WriteModel {
	if b.models == nil {
		return []mongo.WriteModel{}
	}
	return b.models
}

func BulkWrite(ctx context.Context, coll *mongo.Collection, models []mongo.WriteModel) (*mongo.BulkWriteResult, error) {
	return coll.BulkWrite(ctx, models)
}
