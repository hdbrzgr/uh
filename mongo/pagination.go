package mongo

import (
	"go.mongodb.org/mongo-driver/v2/bson"
)

// Page specifies offset-based pagination parameters.
type Page struct {
	Number int    // 1-based page number
	Size   int    // items per page
	Sort   bson.D // sort order
}

// PageResult contains the result of an offset-based paginated query.
type PageResult[T any] struct {
	Items      []T   `json:"items"`
	Total      int64 `json:"total"`
	Page       int   `json:"page"`
	Size       int   `json:"size"`
	TotalPages int   `json:"total_pages"`
	HasNext    bool  `json:"has_next"`
	HasPrev    bool  `json:"has_prev"`
}

// CursorPage specifies cursor-based pagination parameters.
type CursorPage struct {
	Size   int           // items per page
	After  bson.ObjectID // cursor: documents after this ID
	Before bson.ObjectID // cursor: documents before this ID
	Sort   bson.D        // sort order
}

// CursorResult contains the result of a cursor-based paginated query.
type CursorResult[T any] struct {
	Items   []T            `json:"items"`
	NextID  *bson.ObjectID `json:"next_id,omitempty"`
	PrevID  *bson.ObjectID `json:"prev_id,omitempty"`
	HasNext bool           `json:"has_next"`
	HasPrev bool           `json:"has_prev"`
}
