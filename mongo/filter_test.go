package mongo

import (
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestFilterBuilder_Eq(t *testing.T) {
	f := NewFilter().Eq("name", "John").Build()
	expected := bson.D{{Key: "name", Value: bson.M{"$eq": "John"}}}
	assertBsonDEqual(t, expected, f)
}

func TestFilterBuilder_Multiple(t *testing.T) {
	f := NewFilter().
		Eq("name", "John").
		Gt("age", 18).
		Build()

	if len(f) != 2 {
		t.Fatalf("expected 2 conditions, got %d", len(f))
	}
}

func TestFilterBuilder_In(t *testing.T) {
	f := NewFilter().In("role", "admin", "mod").Build()
	if len(f) != 1 {
		t.Fatalf("expected 1 condition, got %d", len(f))
	}
	val := f[0].Value.(bson.M)
	arr := val["$in"].(bson.A)
	if len(arr) != 2 {
		t.Fatalf("expected 2 values in $in, got %d", len(arr))
	}
}

func TestFilterBuilder_Or(t *testing.T) {
	f := NewFilter().Or(
		NewFilter().Eq("status", "active"),
		NewFilter().Eq("status", "pending"),
	).Build()

	if len(f) != 1 {
		t.Fatalf("expected 1 condition, got %d", len(f))
	}
	if f[0].Key != "$or" {
		t.Fatalf("expected $or key, got %s", f[0].Key)
	}
}

func TestFilterBuilder_And(t *testing.T) {
	f := NewFilter().And(
		NewFilter().Gte("age", 18),
		NewFilter().Lt("age", 65),
	).Build()

	if len(f) != 1 {
		t.Fatalf("expected 1 condition, got %d", len(f))
	}
	if f[0].Key != "$and" {
		t.Fatalf("expected $and key, got %s", f[0].Key)
	}
}

func TestFilterBuilder_Regex(t *testing.T) {
	f := NewFilter().Regex("name", "^John").Build()
	if len(f) != 1 {
		t.Fatalf("expected 1 condition, got %d", len(f))
	}
	val := f[0].Value.(bson.M)
	if _, ok := val["$regex"]; !ok {
		t.Fatal("expected $regex operator")
	}
}

func TestFilterBuilder_Exists(t *testing.T) {
	f := NewFilter().Exists("email", true).Build()
	val := f[0].Value.(bson.M)
	if val["$exists"] != true {
		t.Fatal("expected $exists: true")
	}
}

func TestFilterBuilder_Not(t *testing.T) {
	f := NewFilter().Not(NewFilter().Eq("status", "banned")).Build()
	if len(f) != 1 {
		t.Fatalf("expected 1 condition, got %d", len(f))
	}
}

func TestFilterBuilder_ElemMatch(t *testing.T) {
	f := NewFilter().ElemMatch("tags", NewFilter().Eq("name", "go")).Build()
	if len(f) != 1 {
		t.Fatalf("expected 1 condition, got %d", len(f))
	}
	val := f[0].Value.(bson.M)
	if _, ok := val["$elemMatch"]; !ok {
		t.Fatal("expected $elemMatch operator")
	}
}

func TestFilterBuilder_Size(t *testing.T) {
	f := NewFilter().Size("tags", 3).Build()
	val := f[0].Value.(bson.M)
	if val["$size"] != 3 {
		t.Fatal("expected $size: 3")
	}
}

func TestFilterBuilder_Empty(t *testing.T) {
	f := NewFilter().Build()
	if len(f) != 0 {
		t.Fatalf("expected 0 conditions, got %d", len(f))
	}
}

func assertBsonDEqual(t *testing.T, expected, actual bson.D) {
	t.Helper()
	if len(expected) != len(actual) {
		t.Fatalf("length mismatch: expected %d, got %d", len(expected), len(actual))
	}
	for i, e := range expected {
		if actual[i].Key != e.Key {
			t.Fatalf("key mismatch at %d: expected %q, got %q", i, e.Key, actual[i].Key)
		}
	}
}
