# uh — Ultimate Helper for Go

A Go helper library providing generic utilities to write less code. Built with Go 1.25 and generics.

## Packages

### `uh/mongo`

A dual-layer MongoDB helper package built on the official [Go driver v2](https://pkg.go.dev/go.mongodb.org/mongo-driver/v2).

**Two layers, pick what fits:**
- **Low-level generic functions** — stateless operations on `*mongo.Collection`, zero abstraction cost
- **Repository[T]** — collection-bound, configurable, with scoping, soft delete, and more

## Installation

```bash
go get github.com/hdbrzgr/uh
```

## Quick Start

### Connect

```go
import "github.com/hdbrzgr/uh/mongo"

// Simple
client, err := mongo.Connect(ctx, "mongodb://localhost:27017")

// With options
client, err := mongo.Connect(ctx, uri,
    mongo.WithTimeout(5 * time.Second),
    mongo.WithMaxPoolSize(100),
)

// With full config
client, err := mongo.ConnectWithConfig(ctx, mongo.Config{
    URI:      "mongodb://localhost:27017",
    Database: "myapp",
    Timeout:  5 * time.Second,
    Auth:     &mongo.AuthConfig{Username: "user", Password: "pass"},
})

defer client.Disconnect(ctx)
```

### Define a Model

```go
type User struct {
    mongo.BaseModel `bson:",inline"` // adds ID, CreatedAt, UpdatedAt, DeletedAt
    Name  string `bson:"name"`
    Email string `bson:"email"`
    Age   int    `bson:"age"`
}

func (u User) Collection() string { return "users" }
```

Embedding `BaseModel` is optional. It gives you automatic ID generation, timestamps, and soft delete. You can implement any subset of the interfaces (`IDSetter`, `Timestamper`, `SoftDeleter`, `Collectioner`) on your own types, or none at all.

### Using the Repository

```go
db := client.Database("myapp")
repo := mongo.NewRepository[User](db)

// Insert
user := &User{Name: "John", Email: "john@example.com", Age: 30}
_, err := repo.InsertOne(ctx, user)
// user.ID, user.CreatedAt, user.UpdatedAt are auto-set

// Find
found, err := repo.FindByID(ctx, user.GetID())
users, err := repo.FindMany(ctx, bson.M{"age": bson.M{"$gte": 18}})

// Pagination
page, err := repo.FindWithPagination(ctx, bson.M{}, mongo.Page{
    Number: 1,
    Size:   20,
    Sort:   bson.D{{Key: "created_at", Value: -1}},
})
// page.Items, page.Total, page.TotalPages, page.HasNext, page.HasPrev

// Update
_, err = repo.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": bson.M{"age": 31}})

// Soft delete (auto when model implements SoftDeleter)
_, err = repo.DeleteByID(ctx, user.GetID())

// Restore soft-deleted documents
_, err = repo.Restore(ctx, bson.M{"_id": user.GetID()})

// Query only soft-deleted documents
deleted, err := repo.FindDeleted(ctx, bson.M{})

// Scoped queries
activeRepo := repo.Where(bson.M{"active": true})
activeUsers, err := activeRepo.FindMany(ctx, bson.M{})
```

### Using Low-Level Functions

```go
coll := client.Database("myapp").Collection("users")

user := &User{Name: "Jane", Email: "jane@example.com"}
_, err := mongo.InsertOne(ctx, coll, user)

found, err := mongo.FindOne[User](ctx, coll, bson.M{"email": "jane@example.com"})
users, err := mongo.FindMany[User](ctx, coll, bson.M{"age": bson.M{"$gt": 18}})

_, err = mongo.DeleteOne[User](ctx, coll, bson.M{"email": "jane@example.com"})

// Bypass soft delete filtering
all, err := mongo.FindMany[User](mongo.IncludeDeleted(ctx), coll, bson.M{})
```

### Filter Builder

```go
filter := mongo.NewFilter().
    Eq("status", "active").
    Gte("age", 18).
    In("role", "admin", "moderator").
    Build()

users, err := repo.FindMany(ctx, filter)
```

### Aggregation Pipeline

```go
results, err := mongo.Aggregate[SalesReport](ctx, coll, mongo.BuildPipeline(
    mongo.Match(bson.M{"status": "completed"}),
    mongo.Group("$category", bson.M{"total": bson.M{"$sum": "$amount"}}),
    mongo.SortStage(bson.D{{Key: "total", Value: -1}}),
    mongo.LimitStage(10),
))
```

### Index Management

```go
// On repository
err := repo.CreateIndex(ctx, mongo.Index{
    Keys:   bson.D{{Key: "email", Value: 1}},
    Unique: true,
})

// Standalone
mongo.CreateTTLIndex(ctx, coll, "expires_at", 24*time.Hour)
mongo.CreateCompoundIndex(ctx, coll, bson.D{{Key: "tenant_id", Value: 1}, {Key: "created_at", Value: -1}})
```

### Bulk Operations

```go
result, err := mongo.BulkWrite(ctx, coll, mongo.NewBulk().
    InsertOne(&user1).
    InsertOne(&user2).
    UpdateOne(bson.M{"name": "old"}, bson.M{"$set": bson.M{"name": "new"}}).
    DeleteOne(bson.M{"status": "inactive"}).
    Build(),
)
```

### Transactions

```go
// Standalone
err := mongo.WithTransaction(ctx, client.Raw(), func(sc context.Context) error {
    _, err := mongo.InsertOne(sc, usersColl, &user)
    if err != nil { return err }
    _, err = mongo.UpdateOne(sc, walletsColl, filter, update)
    return err
})

// On repository
err := repo.WithTransaction(ctx, func(sc context.Context) error {
    return repo.InsertOne(sc, &user)
})
```

### Change Streams

```go
err := mongo.Watch[User](ctx, coll, func(event mongo.ChangeEvent[User]) error {
    fmt.Println(event.OperationType, event.Document.Name)
    return nil
}, mongo.WatchOptions{FullDocument: true})
```

## Feature Summary

| Feature | Low-Level Functions | Repository[T] |
|---|---|---|
| Insert (one/many) | `InsertOne`, `InsertMany` | `repo.InsertOne`, `repo.InsertMany` |
| Find (one/many/byID) | `FindOne`, `FindMany`, `FindByID` | `repo.FindOne`, `repo.FindMany`, `repo.FindByID` |
| Update (one/many) | `UpdateOne`, `UpdateMany` | `repo.UpdateOne`, `repo.UpdateMany` |
| Replace / Upsert | `ReplaceOne`, `Upsert` | `repo.ReplaceOne`, `repo.Upsert` |
| Delete (soft/hard) | `DeleteOne`, `DeleteMany`, `HardDelete` | `repo.DeleteOne`, `repo.DeleteMany`, `repo.HardDelete` |
| Restore soft-deleted | — | `repo.Restore`, `repo.FindDeleted` |
| Query helpers | `Count`, `Exists`, `Distinct` | `repo.Count`, `repo.Exists`, `repo.Distinct` |
| Pagination | `FindWithPagination`, `FindWithCursorPagination` | `repo.FindWithPagination`, `repo.FindWithCursor` |
| Aggregation | `Aggregate` | `repo.Aggregate` |
| Filter builder | `NewFilter().Eq(...).Build()` | same |
| Index management | `CreateIndex`, `DropIndex`, `ListIndexes` | `repo.CreateIndex`, `repo.DropIndex`, `repo.ListIndexes` |
| Bulk operations | `NewBulk().InsertOne(...).Build()` | — |
| Transactions | `WithTransaction` | `repo.WithTransaction` |
| Change streams | `Watch[T]` | — |
| Scoped queries | — | `repo.Where(filter)` |

## License

[MIT](LICENSE)
