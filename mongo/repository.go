package mongo

import (
	"context"
	"maps"
	"reflect"

	"go.mongodb.org/mongo-driver/v2/bson"
	mongov2 "go.mongodb.org/mongo-driver/v2/mongo"
)

type RepositoryOption func(*repositoryConfig)

type repositoryConfig struct {
	collectionName string
	softDelete     *bool
	timestamps     *bool
}

func WithCollectionName(name string) RepositoryOption {
	return func(c *repositoryConfig) { c.collectionName = name }
}

func WithSoftDelete(enabled bool) RepositoryOption {
	return func(c *repositoryConfig) { c.softDelete = &enabled }
}

func WithTimestamps(enabled bool) RepositoryOption {
	return func(c *repositoryConfig) { c.timestamps = &enabled }
}

type Repository[T any] struct {
	db         *mongov2.Database
	coll       *mongov2.Collection
	collName   string
	softDelete bool
	timestamps bool
	baseFilter bson.M
}

func NewRepository[T any](db *mongov2.Database, opts ...RepositoryOption) *Repository[T] {
	cfg := repositoryConfig{}
	for _, opt := range opts {
		opt(&cfg)
	}

	collName := cfg.collectionName
	if collName == "" {
		collName = resolveCollectionName[T]()
	}

	softDelete := isSoftDeletableType[T]()
	if cfg.softDelete != nil {
		softDelete = *cfg.softDelete
	}

	timestamps := isTimestamperType[T]()
	if cfg.timestamps != nil {
		timestamps = *cfg.timestamps
	}

	return &Repository[T]{
		db:         db,
		coll:       db.Collection(collName),
		collName:   collName,
		softDelete: softDelete,
		timestamps: timestamps,
	}
}

func resolveCollectionName[T any]() string {
	var zero T
	if c, ok := any(&zero).(Collectioner); ok {
		return c.Collection()
	}
	t := reflect.TypeOf(zero)
	return typeNameToCollection(t.Name())
}

// --- CRUD ---

func (r *Repository[T]) InsertOne(ctx context.Context, doc *T) (*mongov2.InsertOneResult, error) {
	return InsertOne[T](ctx, r.coll, doc)
}

func (r *Repository[T]) InsertMany(ctx context.Context, docs []*T) (*mongov2.InsertManyResult, error) {
	return InsertMany[T](ctx, r.coll, docs)
}

func (r *Repository[T]) FindOne(ctx context.Context, filter any) (T, error) {
	return FindOne[T](ctx, r.coll, r.applyBaseFilter(filter))
}

func (r *Repository[T]) FindByID(ctx context.Context, id bson.ObjectID) (T, error) {
	return FindByID[T](ctx, r.coll, id)
}

func (r *Repository[T]) FindMany(ctx context.Context, filter any) ([]T, error) {
	return FindMany[T](ctx, r.coll, r.applyBaseFilter(filter))
}

func (r *Repository[T]) FindWithPagination(ctx context.Context, filter any, page Page) (PageResult[T], error) {
	return FindWithPagination[T](ctx, r.coll, r.applyBaseFilter(filter), page)
}

func (r *Repository[T]) FindWithCursor(ctx context.Context, filter any, page CursorPage) (CursorResult[T], error) {
	return FindWithCursorPagination[T](ctx, r.coll, r.applyBaseFilter(filter), page)
}

func (r *Repository[T]) UpdateOne(ctx context.Context, filter any, update any) (*mongov2.UpdateResult, error) {
	return UpdateOne(ctx, r.coll, r.applyBaseFilter(filter), update)
}

func (r *Repository[T]) UpdateMany(ctx context.Context, filter any, update any) (*mongov2.UpdateResult, error) {
	return UpdateMany(ctx, r.coll, r.applyBaseFilter(filter), update)
}

func (r *Repository[T]) ReplaceOne(ctx context.Context, filter any, doc *T) (*mongov2.UpdateResult, error) {
	return ReplaceOne[T](ctx, r.coll, r.applyBaseFilter(filter), doc)
}

func (r *Repository[T]) Upsert(ctx context.Context, filter any, doc *T) (*mongov2.UpdateResult, error) {
	return Upsert[T](ctx, r.coll, r.applyBaseFilter(filter), doc)
}

func (r *Repository[T]) DeleteOne(ctx context.Context, filter any) (*DeleteResult, error) {
	return DeleteOne[T](ctx, r.coll, r.applyBaseFilter(filter))
}

func (r *Repository[T]) DeleteMany(ctx context.Context, filter any) (*DeleteResult, error) {
	return DeleteMany[T](ctx, r.coll, r.applyBaseFilter(filter))
}

func (r *Repository[T]) DeleteByID(ctx context.Context, id bson.ObjectID) (*DeleteResult, error) {
	return DeleteByID[T](ctx, r.coll, id)
}

func (r *Repository[T]) HardDelete(ctx context.Context, filter any) (*mongov2.DeleteResult, error) {
	return HardDelete(ctx, r.coll, r.applyBaseFilter(filter))
}

func (r *Repository[T]) Count(ctx context.Context, filter any) (int64, error) {
	return Count(ctx, r.coll, r.applyBaseFilter(filter))
}

func (r *Repository[T]) Exists(ctx context.Context, filter any) (bool, error) {
	return Exists(ctx, r.coll, r.applyBaseFilter(filter))
}

func (r *Repository[T]) Distinct(ctx context.Context, field string, filter any) ([]any, error) {
	return Distinct[any](ctx, r.coll, field, r.applyBaseFilter(filter))
}

func (r *Repository[T]) Aggregate(ctx context.Context, pipeline mongov2.Pipeline) ([]T, error) {
	return Aggregate[T](ctx, r.coll, pipeline)
}

// --- Repository-Specific ---

// Where returns a scoped repository that always applies filter as a base filter.
func (r *Repository[T]) Where(filter bson.M) *Repository[T] {
	newRepo := *r
	newRepo.baseFilter = mergeFilters(r.baseFilter, filter)
	return &newRepo
}

// Restore unsets deleted_at on documents matching filter, reversing a soft delete.
func (r *Repository[T]) Restore(ctx context.Context, filter any) (*mongov2.UpdateResult, error) {
	return r.coll.UpdateMany(ctx, filter, bson.M{"$unset": bson.M{"deleted_at": ""}})
}

// FindDeleted returns only soft-deleted documents matching filter.
func (r *Repository[T]) FindDeleted(ctx context.Context, filter any) ([]T, error) {
	f := r.applyBaseFilter(filter)
	var deletedFilter bson.M
	switch ff := f.(type) {
	case bson.M:
		deletedFilter = maps.Clone(ff)
	default:
		deletedFilter = bson.M{}
	}
	deletedFilter["deleted_at"] = bson.M{"$ne": nil}
	return FindMany[T](IncludeDeleted(ctx), r.coll, deletedFilter)
}

// WithTransaction executes fn within a MongoDB transaction using the repository's database client.
func (r *Repository[T]) WithTransaction(ctx context.Context, fn func(context.Context) error) error {
	return WithTransaction(ctx, r.db.Client(), fn)
}

// --- Index ---

func (r *Repository[T]) CreateIndex(ctx context.Context, index Index) error {
	return CreateIndex(ctx, r.coll, index)
}

func (r *Repository[T]) CreateUniqueIndex(ctx context.Context, keys bson.D) error {
	return CreateIndex(ctx, r.coll, Index{Keys: keys, Unique: true})
}

func (r *Repository[T]) DropIndex(ctx context.Context, name string) error {
	return DropIndex(ctx, r.coll, name)
}

func (r *Repository[T]) ListIndexes(ctx context.Context) ([]IndexInfo, error) {
	return ListIndexes(ctx, r.coll)
}

// Raw returns the underlying *mongo.Collection for direct driver access.
func (r *Repository[T]) Raw() *mongov2.Collection {
	return r.coll
}

// --- Internal ---

func (r *Repository[T]) applyBaseFilter(filter any) any {
	if r.baseFilter == nil {
		return filter
	}
	switch f := filter.(type) {
	case bson.M:
		return mergeFilters(r.baseFilter, f)
	default:
		return bson.M{"$and": bson.A{r.baseFilter, filter}}
	}
}

func mergeFilters(base, overlay bson.M) bson.M {
	result := make(bson.M, len(base)+len(overlay))
	maps.Copy(result, base)
	maps.Copy(result, overlay)
	return result
}
