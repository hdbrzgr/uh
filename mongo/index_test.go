package mongo

import (
	"context"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestCreateIndex(t *testing.T) {
	coll := getTestCollection(t)
	ctx := context.Background()
	err := CreateIndex(ctx, coll, Index{Keys: bson.D{{Key: "email", Value: 1}}})
	if err != nil {
		t.Fatalf("CreateIndex failed: %v", err)
	}
	indexes, err := ListIndexes(ctx, coll)
	if err != nil {
		t.Fatalf("ListIndexes failed: %v", err)
	}
	if len(indexes) < 2 {
		t.Fatalf("expected at least 2 indexes, got %d", len(indexes))
	}
}

func TestCreateUniqueIndex(t *testing.T) {
	coll := getTestCollection(t)
	ctx := context.Background()
	err := CreateIndex(ctx, coll, Index{Keys: bson.D{{Key: "email", Value: 1}}, Unique: true})
	if err != nil {
		t.Fatalf("CreateIndex (unique) failed: %v", err)
	}
	_, _ = InsertOne(ctx, coll, &testUser{Email: "dup@test.com"})
	_, err = InsertOne(ctx, coll, &testUser{Email: "dup@test.com"})
	if err == nil {
		t.Fatal("expected duplicate key error")
	}
}

func TestCreateCompoundIndex(t *testing.T) {
	coll := getTestCollection(t)
	ctx := context.Background()
	err := CreateCompoundIndex(ctx, coll, bson.D{{Key: "name", Value: 1}, {Key: "age", Value: -1}})
	if err != nil {
		t.Fatalf("CreateCompoundIndex failed: %v", err)
	}
}

func TestCreateTTLIndex(t *testing.T) {
	coll := getTestCollection(t)
	ctx := context.Background()
	err := CreateTTLIndex(ctx, coll, "expires_at", 24*time.Hour)
	if err != nil {
		t.Fatalf("CreateTTLIndex failed: %v", err)
	}
}

func TestDropIndex(t *testing.T) {
	coll := getTestCollection(t)
	ctx := context.Background()
	_ = CreateIndex(ctx, coll, Index{Keys: bson.D{{Key: "name", Value: 1}}, Name: "name_1"})
	err := DropIndex(ctx, coll, "name_1")
	if err != nil {
		t.Fatalf("DropIndex failed: %v", err)
	}
}
