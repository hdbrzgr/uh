package mongo

import (
	"context"
	"maps"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// InsertOne inserts a single document. Applies ID generation and timestamps if T implements the interfaces.
func InsertOne[T any](ctx context.Context, coll *mongo.Collection, doc *T) (*mongo.InsertOneResult, error) {
	applyInsertHooks(doc)
	return coll.InsertOne(ctx, doc)
}

// InsertMany inserts multiple documents. Applies hooks to each.
func InsertMany[T any](ctx context.Context, coll *mongo.Collection, docs []*T) (*mongo.InsertManyResult, error) {
	ifaces := make([]any, len(docs))
	for i, doc := range docs {
		applyInsertHooks(doc)
		ifaces[i] = doc
	}
	return coll.InsertMany(ctx, ifaces)
}

func applyInsertHooks[T any](doc *T) {
	now := time.Now()
	if setter, ok := any(doc).(IDSetter); ok {
		if setter.GetID().IsZero() {
			setter.SetID(bson.NewObjectID())
		}
	}
	if ts, ok := any(doc).(Timestamper); ok {
		ts.SetCreatedAt(now)
		ts.SetUpdatedAt(now)
	}
}

// FindOne finds a single document. Respects soft delete.
func FindOne[T any](ctx context.Context, coll *mongo.Collection, filter any) (T, error) {
	var result T
	f := applySoftDeleteFilter(ctx, filter, isSoftDeletableType[T]())
	err := coll.FindOne(ctx, f).Decode(&result)
	return result, err
}

// FindByID finds by ObjectID.
func FindByID[T any](ctx context.Context, coll *mongo.Collection, id bson.ObjectID) (T, error) {
	return FindOne[T](ctx, coll, bson.M{"_id": id})
}

// FindMany finds all matching documents. Respects soft delete.
func FindMany[T any](ctx context.Context, coll *mongo.Collection, filter any) ([]T, error) {
	f := applySoftDeleteFilter(ctx, filter, isSoftDeletableType[T]())
	cursor, err := coll.Find(ctx, f)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var results []T
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}
	if results == nil {
		results = []T{}
	}
	return results, nil
}

// UpdateOne updates a single document.
func UpdateOne(ctx context.Context, coll *mongo.Collection, filter any, update any) (*mongo.UpdateResult, error) {
	return coll.UpdateOne(ctx, filter, update)
}

// UpdateMany updates all matching documents.
func UpdateMany(ctx context.Context, coll *mongo.Collection, filter any, update any) (*mongo.UpdateResult, error) {
	return coll.UpdateMany(ctx, filter, update)
}

// ReplaceOne replaces a single document. Sets UpdatedAt if T implements Timestamper.
func ReplaceOne[T any](ctx context.Context, coll *mongo.Collection, filter any, doc *T) (*mongo.UpdateResult, error) {
	if ts, ok := any(doc).(Timestamper); ok {
		ts.SetUpdatedAt(time.Now())
	}
	return coll.ReplaceOne(ctx, filter, doc)
}

// Upsert replaces or inserts. Sets UpdatedAt if T implements Timestamper.
func Upsert[T any](ctx context.Context, coll *mongo.Collection, filter any, doc *T) (*mongo.UpdateResult, error) {
	if ts, ok := any(doc).(Timestamper); ok {
		ts.SetUpdatedAt(time.Now())
	}
	return coll.ReplaceOne(ctx, filter, doc, options.Replace().SetUpsert(true))
}

// DeleteResult unifies soft delete (update) and hard delete (delete) results.
type DeleteResult struct {
	DeletedCount  int64
	ModifiedCount int64
}

// DeleteOne soft-deletes if T implements SoftDeleter, otherwise hard-deletes.
func DeleteOne[T any](ctx context.Context, coll *mongo.Collection, filter any) (*DeleteResult, error) {
	if isSoftDeletableType[T]() {
		res, err := coll.UpdateOne(ctx, filter, bson.M{"$set": bson.M{"deleted_at": time.Now()}})
		if err != nil {
			return nil, err
		}
		return &DeleteResult{ModifiedCount: res.ModifiedCount}, nil
	}
	res, err := coll.DeleteOne(ctx, filter)
	if err != nil {
		return nil, err
	}
	return &DeleteResult{DeletedCount: res.DeletedCount}, nil
}

// DeleteMany soft-deletes if T implements SoftDeleter, otherwise hard-deletes.
func DeleteMany[T any](ctx context.Context, coll *mongo.Collection, filter any) (*DeleteResult, error) {
	if isSoftDeletableType[T]() {
		res, err := coll.UpdateMany(ctx, filter, bson.M{"$set": bson.M{"deleted_at": time.Now()}})
		if err != nil {
			return nil, err
		}
		return &DeleteResult{ModifiedCount: res.ModifiedCount}, nil
	}
	res, err := coll.DeleteMany(ctx, filter)
	if err != nil {
		return nil, err
	}
	return &DeleteResult{DeletedCount: res.DeletedCount}, nil
}

// DeleteByID deletes by ObjectID.
func DeleteByID[T any](ctx context.Context, coll *mongo.Collection, id bson.ObjectID) (*DeleteResult, error) {
	return DeleteOne[T](ctx, coll, bson.M{"_id": id})
}

// HardDelete always permanently removes documents.
func HardDelete(ctx context.Context, coll *mongo.Collection, filter any) (*mongo.DeleteResult, error) {
	return coll.DeleteMany(ctx, filter)
}

// Count returns the number of documents matching the filter.
func Count(ctx context.Context, coll *mongo.Collection, filter any) (int64, error) {
	return coll.CountDocuments(ctx, filter)
}

// Exists returns true if at least one document matches.
func Exists(ctx context.Context, coll *mongo.Collection, filter any) (bool, error) {
	count, err := coll.CountDocuments(ctx, filter)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// Distinct returns distinct values for a field.
func Distinct[T any](ctx context.Context, coll *mongo.Collection, field string, filter any) ([]T, error) {
	result := coll.Distinct(ctx, field, filter)
	if result.Err() != nil {
		return nil, result.Err()
	}
	var values []T
	if err := result.Decode(&values); err != nil {
		return nil, err
	}
	return values, nil
}

// FindWithPagination performs offset-based paginated query.
func FindWithPagination[T any](ctx context.Context, coll *mongo.Collection, filter any, page Page) (PageResult[T], error) {
	f := applySoftDeleteFilter(ctx, filter, isSoftDeletableType[T]())
	total, err := coll.CountDocuments(ctx, f)
	if err != nil {
		return PageResult[T]{}, err
	}
	if page.Number < 1 {
		page.Number = 1
	}
	if page.Size < 1 {
		page.Size = 10
	}
	skip := int64((page.Number - 1) * page.Size)
	limit := int64(page.Size)

	findOpts := options.Find().SetSkip(skip).SetLimit(limit)
	if page.Sort != nil {
		findOpts.SetSort(page.Sort)
	}

	cursor, err := coll.Find(ctx, f, findOpts)
	if err != nil {
		return PageResult[T]{}, err
	}
	defer cursor.Close(ctx)
	var items []T
	if err := cursor.All(ctx, &items); err != nil {
		return PageResult[T]{}, err
	}
	if items == nil {
		items = []T{}
	}
	totalPages := int(total) / page.Size
	if int(total)%page.Size != 0 {
		totalPages++
	}
	return PageResult[T]{
		Items:      items,
		Total:      total,
		Page:       page.Number,
		Size:       page.Size,
		TotalPages: totalPages,
		HasNext:    page.Number < totalPages,
		HasPrev:    page.Number > 1,
	}, nil
}

// FindWithCursorIterator iterates over all matching documents, calling fn for each.
func FindWithCursorIterator[T any](ctx context.Context, coll *mongo.Collection, filter any, fn func(T) error) error {
	f := applySoftDeleteFilter(ctx, filter, isSoftDeletableType[T]())
	cursor, err := coll.Find(ctx, f)
	if err != nil {
		return err
	}
	defer cursor.Close(ctx)
	for cursor.Next(ctx) {
		var doc T
		if err := cursor.Decode(&doc); err != nil {
			return err
		}
		if err := fn(doc); err != nil {
			return err
		}
	}
	return cursor.Err()
}

// FindWithCursorPagination performs cursor-based pagination.
func FindWithCursorPagination[T any](ctx context.Context, coll *mongo.Collection, filter any, page CursorPage) (CursorResult[T], error) {
	f := applySoftDeleteFilter(ctx, filter, isSoftDeletableType[T]())
	var cursorFilter bson.M
	switch ff := f.(type) {
	case bson.M:
		cursorFilter = maps.Clone(ff)
	default:
		cursorFilter = bson.M{"$and": bson.A{f}}
	}
	if !page.After.IsZero() {
		cursorFilter["_id"] = bson.M{"$gt": page.After}
	} else if !page.Before.IsZero() {
		cursorFilter["_id"] = bson.M{"$lt": page.Before}
	}
	if page.Size < 1 {
		page.Size = 10
	}
	limit := int64(page.Size + 1)

	findOpts := options.Find().SetLimit(limit)
	if page.Sort != nil {
		findOpts.SetSort(page.Sort)
	} else {
		findOpts.SetSort(bson.D{{Key: "_id", Value: 1}})
	}

	cursor, err := coll.Find(ctx, cursorFilter, findOpts)
	if err != nil {
		return CursorResult[T]{}, err
	}
	defer cursor.Close(ctx)
	var items []T
	if err := cursor.All(ctx, &items); err != nil {
		return CursorResult[T]{}, err
	}
	hasNext := len(items) > page.Size
	if hasNext {
		items = items[:page.Size]
	}
	result := CursorResult[T]{
		Items:   items,
		HasNext: hasNext,
		HasPrev: !page.After.IsZero(),
	}
	if len(items) > 0 {
		if lastID := extractObjectID(items[len(items)-1]); lastID != nil {
			result.NextID = lastID
		}
		if firstID := extractObjectID(items[0]); firstID != nil {
			result.PrevID = firstID
		}
	}
	return result, nil
}

func extractObjectID[T any](doc T) *bson.ObjectID {
	if getter, ok := any(&doc).(IDSetter); ok {
		id := getter.GetID()
		return &id
	}
	return nil
}

// Aggregate runs an aggregation pipeline and returns typed results.
func Aggregate[T any](ctx context.Context, coll *mongo.Collection, pipeline mongo.Pipeline) ([]T, error) {
	cursor, err := coll.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var results []T
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}
	if results == nil {
		results = []T{}
	}
	return results, nil
}
