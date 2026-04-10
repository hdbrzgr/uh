package mongo

import (
	"context"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestIncludeDeleted(t *testing.T) {
	ctx := context.Background()
	if isIncludeDeleted(ctx) {
		t.Fatal("default context should not include deleted")
	}
	ctx = IncludeDeleted(ctx)
	if !isIncludeDeleted(ctx) {
		t.Fatal("IncludeDeleted context should include deleted")
	}
}

func TestSoftDeleteFilter_Applied(t *testing.T) {
	ctx := context.Background()
	filter := bson.M{"name": "test"}
	result := applySoftDeleteFilter(ctx, filter, true)

	resultMap, ok := result.(bson.M)
	if !ok {
		t.Fatal("expected bson.M result")
	}
	if resultMap["deleted_at"] == nil {
		t.Fatal("expected deleted_at filter to be set")
	}
}

func TestSoftDeleteFilter_Bypassed(t *testing.T) {
	ctx := IncludeDeleted(context.Background())
	filter := bson.M{"name": "test"}
	result := applySoftDeleteFilter(ctx, filter, true)

	resultMap, ok := result.(bson.M)
	if !ok {
		t.Fatal("expected bson.M result")
	}
	if _, exists := resultMap["deleted_at"]; exists {
		t.Fatal("IncludeDeleted should bypass soft delete filter")
	}
}

func TestSoftDeleteFilter_NotSoftDeletable(t *testing.T) {
	ctx := context.Background()
	filter := bson.M{"name": "test"}
	result := applySoftDeleteFilter(ctx, filter, false)

	resultMap, ok := result.(bson.M)
	if !ok {
		t.Fatal("expected bson.M result")
	}
	if _, exists := resultMap["deleted_at"]; exists {
		t.Fatal("non-soft-deletable type should not get deleted_at filter")
	}
}
