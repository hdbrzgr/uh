package mongo

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// Collectioner is implemented by types that specify their own collection name.
type Collectioner interface {
	Collection() string
}

// Timestamper is implemented by types that want automatic timestamp management.
// SetCreatedAt is called on insert. SetUpdatedAt is called on insert and update.
type Timestamper interface {
	SetCreatedAt(time.Time)
	SetUpdatedAt(time.Time)
}

// SoftDeleter is implemented by types that support soft deletion.
// Delete operations set DeletedAt instead of removing the document.
// Find operations auto-exclude soft-deleted documents.
type SoftDeleter interface {
	SetDeletedAt(time.Time)
	IsDeleted() bool
}

// IDSetter is implemented by types that want automatic ObjectID generation on insert.
type IDSetter interface {
	SetID(bson.ObjectID)
	GetID() bson.ObjectID
}

// BaseModel provides common document fields. Embed it in your structs to get
// automatic ID generation, timestamps, and soft delete support.
//
//	type User struct {
//	    BaseModel `bson:",inline"`
//	    Name string `bson:"name"`
//	}
type BaseModel struct {
	ID        bson.ObjectID `bson:"_id,omitempty"`
	CreatedAt time.Time     `bson:"created_at,omitempty"`
	UpdatedAt time.Time     `bson:"updated_at,omitempty"`
	DeletedAt *time.Time    `bson:"deleted_at,omitempty"`
}

func (m *BaseModel) SetID(id bson.ObjectID) {
	m.ID = id
}

func (m *BaseModel) GetID() bson.ObjectID {
	return m.ID
}

func (m *BaseModel) SetCreatedAt(t time.Time) {
	m.CreatedAt = t
}

func (m *BaseModel) SetUpdatedAt(t time.Time) {
	m.UpdatedAt = t
}

func (m *BaseModel) SetDeletedAt(t time.Time) {
	m.DeletedAt = &t
}

func (m *BaseModel) IsDeleted() bool {
	return m.DeletedAt != nil
}
