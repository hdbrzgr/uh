package mongo

import (
	"context"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestBulkBuilder_InsertOne(t *testing.T) {
	models := NewBulk().
		InsertOne(&testRawDoc{Key: "a", Value: "1"}).
		InsertOne(&testRawDoc{Key: "b", Value: "2"}).
		Build()
	if len(models) != 2 {
		t.Fatalf("expected 2 models, got %d", len(models))
	}
}

func TestBulkBuilder_Mixed(t *testing.T) {
	models := NewBulk().
		InsertOne(&testRawDoc{Key: "a", Value: "1"}).
		UpdateOne(bson.M{"key": "a"}, bson.M{"$set": bson.M{"value": "updated"}}).
		DeleteOne(bson.M{"key": "b"}).
		Build()
	if len(models) != 3 {
		t.Fatalf("expected 3 models, got %d", len(models))
	}
}

func TestBulkWrite_Integration(t *testing.T) {
	coll := getTestCollection(t)
	ctx := context.Background()
	_, _ = InsertOne(ctx, coll, &testRawDoc{Key: "existing", Value: "old"})
	models := NewBulk().
		InsertOne(&testRawDoc{Key: "new1", Value: "v1"}).
		InsertOne(&testRawDoc{Key: "new2", Value: "v2"}).
		UpdateOne(bson.M{"key": "existing"}, bson.M{"$set": bson.M{"value": "new"}}).
		Build()
	result, err := BulkWrite(ctx, coll, models)
	if err != nil {
		t.Fatalf("BulkWrite failed: %v", err)
	}
	if result.InsertedCount != 2 {
		t.Fatalf("expected 2 inserted, got %d", result.InsertedCount)
	}
	if result.ModifiedCount != 1 {
		t.Fatalf("expected 1 modified, got %d", result.ModifiedCount)
	}
}

func TestBulkBuilder_Empty(t *testing.T) {
	models := NewBulk().Build()
	if len(models) != 0 {
		t.Fatalf("expected 0 models, got %d", len(models))
	}
}
