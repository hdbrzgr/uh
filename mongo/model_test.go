package mongo

import (
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestBaseModel_ImplementsIDSetter(t *testing.T) {
	var m BaseModel
	var _ IDSetter = &m
}

func TestBaseModel_ImplementsTimestamper(t *testing.T) {
	var m BaseModel
	var _ Timestamper = &m
}

func TestBaseModel_ImplementsSoftDeleter(t *testing.T) {
	var m BaseModel
	var _ SoftDeleter = &m
}

func TestBaseModel_SetID(t *testing.T) {
	var m BaseModel
	id := bson.NewObjectID()
	m.SetID(id)
	if m.GetID() != id {
		t.Fatalf("expected %v, got %v", id, m.GetID())
	}
}

func TestBaseModel_SetTimestamps(t *testing.T) {
	var m BaseModel
	now := time.Now()
	m.SetCreatedAt(now)
	m.SetUpdatedAt(now)
	if m.CreatedAt != now {
		t.Fatalf("expected CreatedAt %v, got %v", now, m.CreatedAt)
	}
	if m.UpdatedAt != now {
		t.Fatalf("expected UpdatedAt %v, got %v", now, m.UpdatedAt)
	}
}

func TestBaseModel_SoftDelete(t *testing.T) {
	var m BaseModel
	if m.IsDeleted() {
		t.Fatal("new model should not be deleted")
	}
	now := time.Now()
	m.SetDeletedAt(now)
	if !m.IsDeleted() {
		t.Fatal("model should be deleted after SetDeletedAt")
	}
}

func TestBaseModel_GetID_ZeroValue(t *testing.T) {
	var m BaseModel
	if !m.GetID().IsZero() {
		t.Fatal("new model should have zero ID")
	}
}
