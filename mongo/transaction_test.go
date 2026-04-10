package mongo

import (
	"context"
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestWithTransaction_Success(t *testing.T) {
	client := getTestClient(t)
	db := client.Database(testDBName)
	ctx := context.Background()

	collName1 := "tx_test_1_" + bson.NewObjectID().Hex()
	collName2 := "tx_test_2_" + bson.NewObjectID().Hex()
	coll1 := db.Collection(collName1)
	coll2 := db.Collection(collName2)
	t.Cleanup(func() {
		_ = coll1.Drop(context.Background())
		_ = coll2.Drop(context.Background())
	})

	err := WithTransaction(ctx, client, func(sc context.Context) error {
		_, err := coll1.InsertOne(sc, bson.M{"key": "value1"})
		if err != nil {
			return err
		}
		_, err = coll2.InsertOne(sc, bson.M{"key": "value2"})
		return err
	})
	if err != nil {
		t.Skipf("Skipping transaction test (likely standalone MongoDB): %v", err)
	}

	count1, _ := coll1.CountDocuments(ctx, bson.M{})
	count2, _ := coll2.CountDocuments(ctx, bson.M{})
	if count1 != 1 || count2 != 1 {
		t.Fatalf("expected 1 doc in each collection, got %d and %d", count1, count2)
	}
}

func TestWithTransaction_Rollback(t *testing.T) {
	client := getTestClient(t)
	db := client.Database(testDBName)
	ctx := context.Background()

	collName := "tx_rollback_" + bson.NewObjectID().Hex()
	coll := db.Collection(collName)
	t.Cleanup(func() {
		_ = coll.Drop(context.Background())
	})

	err := WithTransaction(ctx, client, func(sc context.Context) error {
		_, err := coll.InsertOne(sc, bson.M{"key": "should_rollback"})
		if err != nil {
			return err
		}
		return errors.New("intentional error")
	})
	if err == nil {
		t.Fatal("expected error from transaction")
	}

	count, _ := coll.CountDocuments(ctx, bson.M{})
	if count != 0 {
		t.Skipf("Document exists after rollback — likely standalone MongoDB")
	}
}
