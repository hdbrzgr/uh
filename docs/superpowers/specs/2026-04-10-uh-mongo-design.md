# uh/mongo — Design Spec

## Overview

`github.com/hdbrzgr/uh/mongo` is a dual-layer MongoDB helper package for Go 1.25, built on top of the official `go.mongodb.org/mongo-driver/v2`. It provides both low-level generic functions and a high-level Repository pattern to reduce boilerplate when working with MongoDB in Go.

**Module:** `github.com/hdbrzgr/uh`  
**Package:** `uh/mongo`  
**Go version:** 1.25  
**Driver:** `go.mongodb.org/mongo-driver/v2`  
**Note:** In driver v2, `primitive.ObjectID` is replaced by `bson.ObjectID`. All references to `primitive.ObjectID` in this spec should be read as `bson.ObjectID`.

## Architecture

Two independently useful layers:

1. **Low-level generic functions** — Stateless functions operating on `*mongo.Collection`. Zero abstraction cost, full driver access.
2. **Repository[T]** — Built on top of layer 1. Holds collection binding, soft delete config, timestamp management.

Connection helpers are separate from both layers.

```
┌──────────────────────────────────┐
│         User Code                │
├──────────┬───────────────────────┤
│ Repository[T]  │  Direct funcs   │
│ (high-level)   │  (low-level)    │
├──────────┴───────────────────────┤
│     Connection Layer             │
├──────────────────────────────────┤
│  go.mongodb.org/mongo-driver/v2  │
└──────────────────────────────────┘
```

## Package Structure

```
mongo/
├── client.go         — Connect, ConnectWithConfig, Config, options
├── model.go          — BaseModel, interfaces (Collectioner, Timestamper, SoftDeleter, IDSetter)
├── operations.go     — Low-level generic CRUD functions
├── filter.go         — Filter builder (fluent API)
├── aggregate.go      — Aggregation pipeline builder
├── repository.go     — Repository[T] struct and methods
├── index.go          — Index management helpers
├── transaction.go    — WithTransaction helper
├── bulk.go           — BulkWrite helpers
├── watch.go          — Change stream helpers
├── pagination.go     — Pagination types (offset + cursor)
```

## 1. Connection Layer

### Connect (quick)

```go
client, err := mongo.Connect(ctx, "mongodb://localhost:27017")
```

Returns a wrapped `Client` with sensible defaults (10s connect timeout, 30s server selection timeout). The wrapped client provides:
- `client.Database(name)` — shortcut to get a `*mongo.Database`
- `client.Ping(ctx)` — health check
- `client.Disconnect(ctx)` — clean shutdown
- `client.Raw()` — access underlying `*mongo.Client`

### Connect with functional options

```go
client, err := mongo.Connect(ctx, uri,
    mongo.WithTimeout(5 * time.Second),
    mongo.WithAuth("user", "pass"),
    mongo.WithReplicaSet("rs0"),
    mongo.WithMaxPoolSize(100),
    mongo.WithMinPoolSize(5),
    mongo.WithCompression(mongo.Zstd),
)
```

### ConnectWithConfig (complex setups)

```go
client, err := mongo.ConnectWithConfig(ctx, mongo.Config{
    URI:         "mongodb://localhost:27017",
    Database:    "myapp",
    Timeout:     5 * time.Second,
    MaxPoolSize: 100,
    MinPoolSize: 5,
    ReplicaSet:  "rs0",
    Auth:        &mongo.AuthConfig{Username: "u", Password: "p"},
    TLS:         &mongo.TLSConfig{CertFile: "cert.pem", KeyFile: "key.pem"},
})
```

### Config struct

```go
type Config struct {
    URI         string
    Database    string
    Timeout     time.Duration
    MaxPoolSize uint64
    MinPoolSize uint64
    ReplicaSet  string
    Auth        *AuthConfig
    TLS         *TLSConfig
}

type AuthConfig struct {
    Username   string
    Password   string
    AuthSource string
}

type TLSConfig struct {
    CertFile           string
    KeyFile            string
    CAFile             string
    InsecureSkipVerify bool
}
```

## 2. BaseModel & Interfaces

### BaseModel

Optional embeddable struct with common fields:

```go
type BaseModel struct {
    ID        primitive.ObjectID `bson:"_id,omitempty"`
    CreatedAt time.Time          `bson:"created_at,omitempty"`
    UpdatedAt time.Time          `bson:"updated_at,omitempty"`
    DeletedAt *time.Time         `bson:"deleted_at,omitempty"`
}
```

`BaseModel` implements all four interfaces below. Embedding it gives full automatic behavior.

### Interfaces

Behavior is opt-in via interface detection at runtime. Each interface activates a specific behavior:

```go
// Collectioner — auto-resolves collection name
type Collectioner interface {
    Collection() string
}

// Timestamper — auto-sets CreatedAt on insert, UpdatedAt on insert/update
type Timestamper interface {
    SetCreatedAt(time.Time)
    SetUpdatedAt(time.Time)
}

// SoftDeleter — marks as deleted instead of removing
type SoftDeleter interface {
    SetDeletedAt(time.Time)
    IsDeleted() bool
}

// IDSetter — auto-generates ObjectID on insert if zero value
type IDSetter interface {
    SetID(primitive.ObjectID)
    GetID() primitive.ObjectID
}
```

### Collection Name Resolution Order

When creating a Repository without an explicit collection name:
1. Model implements `Collectioner` — use `Collection()` return value
2. Name passed explicitly to `NewRepository[T](db, "name")` — use that
3. Neither — derive from type name (`User` -> `"users"`, lowercase + simple pluralize)

## 3. Low-Level Generic Functions

Stateless functions operating on `*mongo.Collection`. All respect interfaces when detected on the type.

### Insert

```go
func InsertOne[T any](ctx context.Context, coll *mongo.Collection, doc *T) (*mongo.InsertOneResult, error)
func InsertMany[T any](ctx context.Context, coll *mongo.Collection, docs []*T) (*mongo.InsertManyResult, error)
```

- If `T` implements `IDSetter` and ID is zero, generates a new ObjectID.
- If `T` implements `Timestamper`, sets `CreatedAt` and `UpdatedAt` to `time.Now()`.

### Find

```go
func FindOne[T any](ctx context.Context, coll *mongo.Collection, filter any) (T, error)
func FindByID[T any](ctx context.Context, coll *mongo.Collection, id primitive.ObjectID) (T, error)
func FindMany[T any](ctx context.Context, coll *mongo.Collection, filter any) ([]T, error)
```

- If `T` implements `SoftDeleter`, auto-excludes documents where `deleted_at` is set.
- Use `IncludeDeleted(ctx)` to bypass soft delete filtering.

### Update

```go
func UpdateOne(ctx context.Context, coll *mongo.Collection, filter any, update any) (*mongo.UpdateResult, error)
func UpdateMany(ctx context.Context, coll *mongo.Collection, filter any, update any) (*mongo.UpdateResult, error)
func ReplaceOne[T any](ctx context.Context, coll *mongo.Collection, filter any, doc *T) (*mongo.UpdateResult, error)
func Upsert[T any](ctx context.Context, coll *mongo.Collection, filter any, doc *T) (*mongo.UpdateResult, error)
```

- If `T` implements `Timestamper`, sets `UpdatedAt` to `time.Now()` on update/replace.

### Delete

```go
func DeleteOne[T any](ctx context.Context, coll *mongo.Collection, filter any) (*mongo.DeleteResult, error)
func DeleteMany[T any](ctx context.Context, coll *mongo.Collection, filter any) (*mongo.DeleteResult, error)
func DeleteByID[T any](ctx context.Context, coll *mongo.Collection, id primitive.ObjectID) (*mongo.DeleteResult, error)
func HardDelete(ctx context.Context, coll *mongo.Collection, filter any) (*mongo.DeleteResult, error)
```

- If `T` implements `SoftDeleter`, `DeleteOne`/`DeleteMany`/`DeleteByID` set `deleted_at` instead of removing.
- `HardDelete` always performs a real delete regardless of interfaces.

### Query Helpers

```go
func Count(ctx context.Context, coll *mongo.Collection, filter any) (int64, error)
func Exists(ctx context.Context, coll *mongo.Collection, filter any) (bool, error)
func Distinct[T any](ctx context.Context, coll *mongo.Collection, field string, filter any) ([]T, error)
```

### Pagination

```go
func FindWithPagination[T any](ctx context.Context, coll *mongo.Collection, filter any, page Page) (PageResult[T], error)
func FindWithCursor[T any](ctx context.Context, coll *mongo.Collection, filter any, fn func(T) error) error
func FindWithCursorPagination[T any](ctx context.Context, coll *mongo.Collection, filter any, page CursorPage) (CursorResult[T], error)
```

### Aggregation

```go
func Aggregate[T any](ctx context.Context, coll *mongo.Collection, pipeline mongo.Pipeline) ([]T, error)
```

### Soft Delete Context Modifier

```go
func IncludeDeleted(ctx context.Context) context.Context
```

Bypasses soft delete filtering for any query using this context.

## 4. Repository[T]

### Creation

```go
// Auto-resolve collection name (Collectioner interface or type name)
func NewRepository[T any](db *mongo.Database, opts ...RepositoryOption) *Repository[T]
```

Explicit collection name is passed via option:
```go
repo := mongo.NewRepository[User](db, mongo.WithCollectionName("app_users"))
```

### Repository Options

```go
func WithCollectionName(name string) RepositoryOption
func WithSoftDelete(enabled bool) RepositoryOption
func WithTimestamps(enabled bool) RepositoryOption
```

### Methods

All methods from the low-level functions, but collection-bound:

```go
func (r *Repository[T]) FindOne(ctx context.Context, filter any) (T, error)
func (r *Repository[T]) FindByID(ctx context.Context, id primitive.ObjectID) (T, error)
func (r *Repository[T]) FindMany(ctx context.Context, filter any) ([]T, error)
func (r *Repository[T]) FindWithPagination(ctx context.Context, filter any, page Page) (PageResult[T], error)
func (r *Repository[T]) FindWithCursor(ctx context.Context, filter any, page CursorPage) (CursorResult[T], error)

func (r *Repository[T]) InsertOne(ctx context.Context, doc *T) (*mongo.InsertOneResult, error)
func (r *Repository[T]) InsertMany(ctx context.Context, docs []*T) (*mongo.InsertManyResult, error)

func (r *Repository[T]) UpdateOne(ctx context.Context, filter any, update any) (*mongo.UpdateResult, error)
func (r *Repository[T]) UpdateMany(ctx context.Context, filter any, update any) (*mongo.UpdateResult, error)
func (r *Repository[T]) ReplaceOne(ctx context.Context, filter any, doc *T) (*mongo.UpdateResult, error)
func (r *Repository[T]) Upsert(ctx context.Context, filter any, doc *T) (*mongo.UpdateResult, error)

func (r *Repository[T]) DeleteOne(ctx context.Context, filter any) (*mongo.DeleteResult, error)
func (r *Repository[T]) DeleteMany(ctx context.Context, filter any) (*mongo.DeleteResult, error)
func (r *Repository[T]) DeleteByID(ctx context.Context, id primitive.ObjectID) (*mongo.DeleteResult, error)
func (r *Repository[T]) HardDelete(ctx context.Context, filter any) (*mongo.DeleteResult, error)

func (r *Repository[T]) Count(ctx context.Context, filter any) (int64, error)
func (r *Repository[T]) Exists(ctx context.Context, filter any) (bool, error)
func (r *Repository[T]) Distinct(ctx context.Context, field string, filter any) ([]any, error)

func (r *Repository[T]) Aggregate(ctx context.Context, pipeline mongo.Pipeline) ([]T, error)
```

### Repository-Specific Features

```go
// Scoped queries — returns new repo with base filter applied
func (r *Repository[T]) Where(filter any) *Repository[T]

// Soft delete extras
func (r *Repository[T]) Restore(ctx context.Context, filter any) (*mongo.UpdateResult, error)
func (r *Repository[T]) FindDeleted(ctx context.Context, filter any) ([]T, error)

// Transaction
func (r *Repository[T]) WithTransaction(ctx context.Context, fn func(context.Context) error) error

// Index management
func (r *Repository[T]) CreateIndex(ctx context.Context, index Index) error
func (r *Repository[T]) CreateUniqueIndex(ctx context.Context, keys bson.D) error
func (r *Repository[T]) DropIndex(ctx context.Context, name string) error
func (r *Repository[T]) ListIndexes(ctx context.Context) ([]IndexInfo, error)

// Escape hatch
func (r *Repository[T]) Raw() *mongo.Collection
```

## 5. Filter Builder

Fluent API as alternative to raw `bson.M`:

```go
type FilterBuilder struct { /* ... */ }

func Filter() *FilterBuilder

func (f *FilterBuilder) Eq(field string, value any) *FilterBuilder
func (f *FilterBuilder) Ne(field string, value any) *FilterBuilder
func (f *FilterBuilder) Gt(field string, value any) *FilterBuilder
func (f *FilterBuilder) Gte(field string, value any) *FilterBuilder
func (f *FilterBuilder) Lt(field string, value any) *FilterBuilder
func (f *FilterBuilder) Lte(field string, value any) *FilterBuilder
func (f *FilterBuilder) In(field string, values ...any) *FilterBuilder
func (f *FilterBuilder) Nin(field string, values ...any) *FilterBuilder
func (f *FilterBuilder) Regex(field string, pattern string) *FilterBuilder
func (f *FilterBuilder) Exists(field string, exists bool) *FilterBuilder
func (f *FilterBuilder) And(filters ...*FilterBuilder) *FilterBuilder
func (f *FilterBuilder) Or(filters ...*FilterBuilder) *FilterBuilder
func (f *FilterBuilder) Not(filter *FilterBuilder) *FilterBuilder
func (f *FilterBuilder) ElemMatch(field string, filter *FilterBuilder) *FilterBuilder
func (f *FilterBuilder) Size(field string, size int) *FilterBuilder
func (f *FilterBuilder) Type(field string, t string) *FilterBuilder

func (f *FilterBuilder) Build() bson.D
```

## 6. Aggregation Pipeline Builder

Helper functions that return `bson.D` stages:

```go
func Match(filter any) bson.D
func Group(id any, accumulators bson.M) bson.D
func Sort(sort bson.D) bson.D
func Limit(n int64) bson.D
func Skip(n int64) bson.D
func Project(projection bson.M) bson.D
func Unwind(path string) bson.D
func Lookup(from, localField, foreignField, as string) bson.D
func AddFields(fields bson.M) bson.D
func CountStage(field string) bson.D
func Out(collection string) bson.D
func Merge(into string) bson.D

// Combine stages into a pipeline
func Pipeline(stages ...bson.D) mongo.Pipeline
```

## 7. Index Management

Standalone functions and types:

```go
type Index struct {
    Keys       bson.D
    Unique     bool
    Sparse     bool
    Background bool
    Name       string
    ExpireAfter time.Duration // for TTL indexes
}

type IndexInfo struct {
    Name   string
    Keys   bson.D
    Unique bool
}

func CreateIndex(ctx context.Context, coll *mongo.Collection, index Index) error
func CreateCompoundIndex(ctx context.Context, coll *mongo.Collection, keys bson.D) error
func CreateTTLIndex(ctx context.Context, coll *mongo.Collection, field string, expiry time.Duration) error
func DropIndex(ctx context.Context, coll *mongo.Collection, name string) error
func ListIndexes(ctx context.Context, coll *mongo.Collection) ([]IndexInfo, error)
```

## 8. Bulk Operations

```go
type BulkBuilder struct { /* ... */ }

func Bulk() *BulkBuilder
func (b *BulkBuilder) InsertOne(doc any) *BulkBuilder
func (b *BulkBuilder) UpdateOne(filter any, update any) *BulkBuilder
func (b *BulkBuilder) UpdateMany(filter any, update any) *BulkBuilder
func (b *BulkBuilder) ReplaceOne(filter any, doc any) *BulkBuilder
func (b *BulkBuilder) DeleteOne(filter any) *BulkBuilder
func (b *BulkBuilder) DeleteMany(filter any) *BulkBuilder
func (b *BulkBuilder) Build() []mongo.WriteModel

func BulkWrite(ctx context.Context, coll *mongo.Collection, models []mongo.WriteModel) (*mongo.BulkWriteResult, error)
```

## 9. Change Streams

```go
type ChangeEvent[T any] struct {
    OperationType string
    Document      *T
    DocumentKey   bson.M
    UpdateDesc    *UpdateDescription
    ClusterTime   primitive.Timestamp
}

type UpdateDescription struct {
    UpdatedFields bson.M
    RemovedFields []string
}

type WatchOptions struct {
    FullDocument bool
    Pipeline     mongo.Pipeline
}

func Watch[T any](ctx context.Context, coll *mongo.Collection, fn func(ChangeEvent[T]) error, opts ...WatchOptions) error
```

## 10. Transaction Helper

```go
func WithTransaction(ctx context.Context, client *Client, fn func(context.Context) error) error
```

Handles session creation, commit, abort, and automatic retry on transient transaction errors.

## 11. Pagination Types

### Offset-based

```go
type Page struct {
    Number int    // 1-based
    Size   int    // items per page
    Sort   bson.D // sort order
}

type PageResult[T any] struct {
    Items      []T
    Total      int64
    Page       int
    Size       int
    TotalPages int
    HasNext    bool
    HasPrev    bool
}
```

### Cursor-based

```go
type CursorPage struct {
    Size   int
    After  primitive.ObjectID
    Before primitive.ObjectID
    Sort   bson.D
}

type CursorResult[T any] struct {
    Items  []T
    NextID *primitive.ObjectID
    PrevID *primitive.ObjectID
    HasNext bool
    HasPrev bool
}
```

## Design Principles

1. **Zero magic by default** — behavior only activates when types implement specific interfaces
2. **Escape hatches everywhere** — `.Raw()` on Client and Repository to access underlying driver types
3. **Layers are independent** — low-level functions work without Repository; Repository delegates to low-level functions
4. **Generics throughout** — type-safe operations, no `any` returns where avoidable
5. **Context-driven** — all operations take `context.Context`, soft delete bypass via context modifier
6. **Driver-compatible** — uses driver types (`bson.D`, `bson.M`, `primitive.ObjectID`) directly, no wrapping
