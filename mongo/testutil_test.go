package mongo

import (
	"context"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var (
	testClient *mongo.Client
	testOnce   sync.Once
	testDBName = "uh_test"
)

func testMongoURI() string {
	if uri := os.Getenv("MONGO_URI"); uri != "" {
		return uri
	}
	return "mongodb://localhost:27017"
}

func getTestClient(t *testing.T) *mongo.Client {
	t.Helper()
	testOnce.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		client, err := mongo.Connect(options.Client().ApplyURI(testMongoURI()))
		if err != nil {
			return
		}
		if err := client.Ping(ctx, nil); err != nil {
			_ = client.Disconnect(ctx)
			return
		}
		testClient = client
	})
	if testClient == nil {
		t.Skip("MongoDB not available, skipping integration test")
	}
	return testClient
}

func getTestCollection(t *testing.T) *mongo.Collection {
	t.Helper()
	client := getTestClient(t)
	collName := fmt.Sprintf("test_%s_%d", t.Name(), time.Now().UnixNano())
	coll := client.Database(testDBName).Collection(collName)
	t.Cleanup(func() {
		_ = coll.Drop(context.Background())
	})
	return coll
}

func getTestDB(t *testing.T) *mongo.Database {
	t.Helper()
	client := getTestClient(t)
	return client.Database(testDBName)
}

// testUser is a model with BaseModel for integration testing.
type testUser struct {
	BaseModel `bson:",inline"`
	Name      string `bson:"name"`
	Email     string `bson:"email"`
	Age       int    `bson:"age"`
}

func (u testUser) Collection() string {
	return "test_users"
}

// testRawDoc is a model without BaseModel for testing non-interface behavior.
type testRawDoc struct {
	ID    bson.ObjectID `bson:"_id,omitempty"`
	Key   string        `bson:"key"`
	Value string        `bson:"value"`
}
