package mongo

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// ChangeEvent represents a single change stream event.
type ChangeEvent[T any] struct {
	OperationType string             `bson:"operationType"`
	Document      *T                 `bson:"fullDocument,omitempty"`
	DocumentKey   bson.M             `bson:"documentKey"`
	UpdateDesc    *UpdateDescription `bson:"updateDescription,omitempty"`
	ClusterTime   bson.Timestamp     `bson:"clusterTime"`
}

// UpdateDescription describes the fields updated or removed in an update event.
type UpdateDescription struct {
	UpdatedFields bson.M   `bson:"updatedFields"`
	RemovedFields []string `bson:"removedFields"`
}

// WatchOptions configures the Watch function.
type WatchOptions struct {
	FullDocument bool
	Pipeline     mongo.Pipeline
}

// Watch opens a change stream on coll and calls fn for each event.
// It blocks until the context is cancelled, an error occurs, or fn returns an error.
func Watch[T any](ctx context.Context, coll *mongo.Collection, fn func(ChangeEvent[T]) error, opts ...WatchOptions) error {
	var pipeline mongo.Pipeline
	var csOpts *options.ChangeStreamOptionsBuilder

	if len(opts) > 0 {
		opt := opts[0]
		if opt.Pipeline != nil {
			pipeline = opt.Pipeline
		}
		if opt.FullDocument {
			csOpts = options.ChangeStream()
			csOpts.SetFullDocument(options.UpdateLookup)
		}
	}
	if pipeline == nil {
		pipeline = mongo.Pipeline{}
	}

	var cs *mongo.ChangeStream
	var err error
	if csOpts != nil {
		cs, err = coll.Watch(ctx, pipeline, csOpts)
	} else {
		cs, err = coll.Watch(ctx, pipeline)
	}
	if err != nil {
		return err
	}
	defer cs.Close(ctx)

	for cs.Next(ctx) {
		var event ChangeEvent[T]
		if err := cs.Decode(&event); err != nil {
			return err
		}
		if err := fn(event); err != nil {
			return err
		}
	}
	return cs.Err()
}
