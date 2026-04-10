package mongo

import (
	"context"

	mongov2 "go.mongodb.org/mongo-driver/v2/mongo"
)

// WithTransaction executes fn within a MongoDB transaction.
// Handles session creation, commit, abort, and automatic retry on transient errors.
func WithTransaction(ctx context.Context, client *mongov2.Client, fn func(ctx context.Context) error) error {
	session, err := client.StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(ctx)

	_, err = session.WithTransaction(ctx, func(sc context.Context) (any, error) {
		return nil, fn(sc)
	})
	return err
}
