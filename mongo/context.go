package mongo

import (
	"context"
	"maps"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type contextKey string

const includeDeletedKey contextKey = "uh_include_deleted"

// IncludeDeleted returns a context that bypasses soft delete filtering.
// Queries using this context will return all documents including soft-deleted ones.
func IncludeDeleted(ctx context.Context) context.Context {
	return context.WithValue(ctx, includeDeletedKey, true)
}

func isIncludeDeleted(ctx context.Context) bool {
	v, _ := ctx.Value(includeDeletedKey).(bool)
	return v
}

// applySoftDeleteFilter wraps the given filter to exclude soft-deleted documents
// when the type supports soft delete and the context has not opted out.
func applySoftDeleteFilter(ctx context.Context, filter any, isSoftDeletable bool) any {
	if !isSoftDeletable || isIncludeDeleted(ctx) {
		return filter
	}

	switch f := filter.(type) {
	case bson.M:
		result := maps.Clone(f)
		result["deleted_at"] = bson.M{"$eq": nil}
		return result
	case bson.D:
		result := make(bson.D, len(f), len(f)+1)
		copy(result, f)
		result = append(result, bson.E{Key: "deleted_at", Value: bson.M{"$eq": nil}})
		return result
	default:
		return bson.M{
			"$and": bson.A{
				filter,
				bson.M{"deleted_at": bson.M{"$eq": nil}},
			},
		}
	}
}

// isSoftDeletableType checks if a type implements the SoftDeleter interface.
func isSoftDeletableType[T any]() bool {
	var zero T
	_, ok := any(&zero).(SoftDeleter)
	return ok
}

// isTimestamperType checks if a type implements the Timestamper interface.
func isTimestamperType[T any]() bool {
	var zero T
	_, ok := any(&zero).(Timestamper)
	return ok
}

