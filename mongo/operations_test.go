package mongo

import (
	"context"
	"fmt"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// --- Insert Tests ---

func TestInsertOne_Basic(t *testing.T) {
	coll := getTestCollection(t)
	ctx := context.Background()
	doc := &testRawDoc{Key: "hello", Value: "world"}
	result, err := InsertOne(ctx, coll, doc)
	if err != nil {
		t.Fatalf("InsertOne failed: %v", err)
	}
	if result.InsertedID == nil {
		t.Fatal("expected InsertedID")
	}
}

func TestInsertOne_WithBaseModel(t *testing.T) {
	coll := getTestCollection(t)
	ctx := context.Background()
	user := &testUser{Name: "John", Email: "john@example.com", Age: 30}
	_, err := InsertOne(ctx, coll, user)
	if err != nil {
		t.Fatalf("InsertOne failed: %v", err)
	}
	if user.GetID().IsZero() {
		t.Fatal("expected non-zero ID after insert")
	}
	if user.CreatedAt.IsZero() {
		t.Fatal("expected CreatedAt to be set")
	}
	if user.UpdatedAt.IsZero() {
		t.Fatal("expected UpdatedAt to be set")
	}
}

func TestInsertMany_Basic(t *testing.T) {
	coll := getTestCollection(t)
	ctx := context.Background()
	docs := []*testUser{
		{Name: "Alice", Email: "alice@example.com", Age: 25},
		{Name: "Bob", Email: "bob@example.com", Age: 35},
	}
	result, err := InsertMany(ctx, coll, docs)
	if err != nil {
		t.Fatalf("InsertMany failed: %v", err)
	}
	if len(result.InsertedIDs) != 2 {
		t.Fatalf("expected 2 InsertedIDs, got %d", len(result.InsertedIDs))
	}
	for i, doc := range docs {
		if doc.GetID().IsZero() {
			t.Fatalf("doc %d: expected non-zero ID", i)
		}
	}
}

func TestInsertOne_PreservesExistingID(t *testing.T) {
	coll := getTestCollection(t)
	ctx := context.Background()
	existingID := bson.NewObjectID()
	user := &testUser{Name: "Jane"}
	user.SetID(existingID)
	_, err := InsertOne(ctx, coll, user)
	if err != nil {
		t.Fatalf("InsertOne failed: %v", err)
	}
	if user.GetID() != existingID {
		t.Fatal("InsertOne should not overwrite existing ID")
	}
}

// --- Find Tests ---

func TestFindOne_Basic(t *testing.T) {
	coll := getTestCollection(t)
	ctx := context.Background()
	user := &testUser{Name: "FindMe", Email: "find@example.com", Age: 28}
	_, _ = InsertOne(ctx, coll, user)
	found, err := FindOne[testUser](ctx, coll, bson.M{"name": "FindMe"})
	if err != nil {
		t.Fatalf("FindOne failed: %v", err)
	}
	if found.Name != "FindMe" {
		t.Fatalf("expected FindMe, got %s", found.Name)
	}
}

func TestFindByID(t *testing.T) {
	coll := getTestCollection(t)
	ctx := context.Background()
	user := &testUser{Name: "ByID", Email: "byid@example.com"}
	_, _ = InsertOne(ctx, coll, user)
	found, err := FindByID[testUser](ctx, coll, user.GetID())
	if err != nil {
		t.Fatalf("FindByID failed: %v", err)
	}
	if found.Name != "ByID" {
		t.Fatalf("expected ByID, got %s", found.Name)
	}
}

func TestFindMany_Basic(t *testing.T) {
	coll := getTestCollection(t)
	ctx := context.Background()
	_, _ = InsertOne(ctx, coll, &testUser{Name: "A", Age: 20})
	_, _ = InsertOne(ctx, coll, &testUser{Name: "B", Age: 30})
	_, _ = InsertOne(ctx, coll, &testUser{Name: "C", Age: 20})
	users, err := FindMany[testUser](ctx, coll, bson.M{"age": 20})
	if err != nil {
		t.Fatalf("FindMany failed: %v", err)
	}
	if len(users) != 2 {
		t.Fatalf("expected 2 users, got %d", len(users))
	}
}

func TestFindOne_SoftDeleteExcluded(t *testing.T) {
	coll := getTestCollection(t)
	ctx := context.Background()
	user := &testUser{Name: "SoftDeleted"}
	_, _ = InsertOne(ctx, coll, user)
	now := time.Now()
	_, _ = coll.UpdateOne(ctx, bson.M{"_id": user.GetID()}, bson.M{"$set": bson.M{"deleted_at": now}})
	_, err := FindOne[testUser](ctx, coll, bson.M{"name": "SoftDeleted"})
	if err == nil {
		t.Fatal("expected error finding soft-deleted user")
	}
}

func TestFindOne_IncludeDeleted(t *testing.T) {
	coll := getTestCollection(t)
	ctx := context.Background()
	user := &testUser{Name: "IncludeMe"}
	_, _ = InsertOne(ctx, coll, user)
	now := time.Now()
	_, _ = coll.UpdateOne(ctx, bson.M{"_id": user.GetID()}, bson.M{"$set": bson.M{"deleted_at": now}})
	found, err := FindOne[testUser](IncludeDeleted(ctx), coll, bson.M{"name": "IncludeMe"})
	if err != nil {
		t.Fatalf("expected to find soft-deleted user with IncludeDeleted: %v", err)
	}
	if found.Name != "IncludeMe" {
		t.Fatalf("expected IncludeMe, got %s", found.Name)
	}
}

func TestFindMany_EmptyResult(t *testing.T) {
	coll := getTestCollection(t)
	ctx := context.Background()
	users, err := FindMany[testUser](ctx, coll, bson.M{"name": "nonexistent"})
	if err != nil {
		t.Fatalf("FindMany failed: %v", err)
	}
	if len(users) != 0 {
		t.Fatalf("expected 0 users, got %d", len(users))
	}
}

// --- Update Tests ---

func TestUpdateOne(t *testing.T) {
	coll := getTestCollection(t)
	ctx := context.Background()
	user := &testUser{Name: "Update", Age: 20}
	_, _ = InsertOne(ctx, coll, user)
	result, err := UpdateOne(ctx, coll, bson.M{"_id": user.GetID()}, bson.M{"$set": bson.M{"age": 21}})
	if err != nil {
		t.Fatalf("UpdateOne failed: %v", err)
	}
	if result.ModifiedCount != 1 {
		t.Fatalf("expected 1 modified, got %d", result.ModifiedCount)
	}
	found, _ := FindOne[testUser](ctx, coll, bson.M{"_id": user.GetID()})
	if found.Age != 21 {
		t.Fatalf("expected age 21, got %d", found.Age)
	}
}

func TestReplaceOne(t *testing.T) {
	coll := getTestCollection(t)
	ctx := context.Background()
	user := &testUser{Name: "Original", Age: 20}
	_, _ = InsertOne(ctx, coll, user)
	replacement := &testUser{Name: "Replaced", Age: 30}
	replacement.SetID(user.GetID())
	_, err := ReplaceOne(ctx, coll, bson.M{"_id": user.GetID()}, replacement)
	if err != nil {
		t.Fatalf("ReplaceOne failed: %v", err)
	}
	found, _ := FindOne[testUser](ctx, coll, bson.M{"_id": user.GetID()})
	if found.Name != "Replaced" {
		t.Fatalf("expected Replaced, got %s", found.Name)
	}
}

func TestUpsert_Insert(t *testing.T) {
	coll := getTestCollection(t)
	ctx := context.Background()
	user := &testUser{Name: "Upserted", Age: 25}
	result, err := Upsert(ctx, coll, bson.M{"name": "Upserted"}, user)
	if err != nil {
		t.Fatalf("Upsert failed: %v", err)
	}
	if result.UpsertedCount != 1 {
		t.Fatalf("expected 1 upserted, got %d", result.UpsertedCount)
	}
}

// --- Delete Tests ---

func TestDeleteOne_SoftDelete(t *testing.T) {
	coll := getTestCollection(t)
	ctx := context.Background()
	user := &testUser{Name: "SoftDel"}
	_, _ = InsertOne(ctx, coll, user)
	result, err := DeleteOne[testUser](ctx, coll, bson.M{"name": "SoftDel"})
	if err != nil {
		t.Fatalf("DeleteOne failed: %v", err)
	}
	if result.ModifiedCount != 1 {
		t.Fatalf("expected 1 modified (soft delete), got %d", result.ModifiedCount)
	}
	_, err = FindOne[testUser](ctx, coll, bson.M{"name": "SoftDel"})
	if err == nil {
		t.Fatal("expected error — soft-deleted user should not be found")
	}
	found, err := FindOne[testUser](IncludeDeleted(ctx), coll, bson.M{"name": "SoftDel"})
	if err != nil {
		t.Fatalf("expected to find soft-deleted user: %v", err)
	}
	if !found.IsDeleted() {
		t.Fatal("expected IsDeleted() to return true")
	}
}

func TestDeleteOne_NonSoftDeletable(t *testing.T) {
	coll := getTestCollection(t)
	ctx := context.Background()
	doc := &testRawDoc{Key: "del", Value: "me"}
	_, _ = InsertOne(ctx, coll, doc)
	result, err := DeleteOne[testRawDoc](ctx, coll, bson.M{"key": "del"})
	if err != nil {
		t.Fatalf("DeleteOne failed: %v", err)
	}
	if result.DeletedCount != 1 {
		t.Fatalf("expected 1 deleted, got deleted=%d modified=%d", result.DeletedCount, result.ModifiedCount)
	}
}

func TestDeleteByID(t *testing.T) {
	coll := getTestCollection(t)
	ctx := context.Background()
	user := &testUser{Name: "ByIDDel"}
	_, _ = InsertOne(ctx, coll, user)
	result, err := DeleteByID[testUser](ctx, coll, user.GetID())
	if err != nil {
		t.Fatalf("DeleteByID failed: %v", err)
	}
	if result.ModifiedCount != 1 {
		t.Fatalf("expected 1 modified, got %d", result.ModifiedCount)
	}
}

func TestHardDelete(t *testing.T) {
	coll := getTestCollection(t)
	ctx := context.Background()
	user := &testUser{Name: "HardDel"}
	_, _ = InsertOne(ctx, coll, user)
	result, err := HardDelete(ctx, coll, bson.M{"name": "HardDel"})
	if err != nil {
		t.Fatalf("HardDelete failed: %v", err)
	}
	if result.DeletedCount != 1 {
		t.Fatalf("expected 1 deleted, got %d", result.DeletedCount)
	}
	_, err = FindOne[testUser](IncludeDeleted(ctx), coll, bson.M{"name": "HardDel"})
	if err == nil {
		t.Fatal("expected error — hard-deleted user should not exist")
	}
}

// --- Query Helpers ---

func TestCount(t *testing.T) {
	coll := getTestCollection(t)
	ctx := context.Background()
	_, _ = InsertOne(ctx, coll, &testUser{Name: "A", Age: 20})
	_, _ = InsertOne(ctx, coll, &testUser{Name: "B", Age: 20})
	_, _ = InsertOne(ctx, coll, &testUser{Name: "C", Age: 30})
	count, err := Count(ctx, coll, bson.M{"age": 20})
	if err != nil {
		t.Fatalf("Count failed: %v", err)
	}
	if count != 2 {
		t.Fatalf("expected 2, got %d", count)
	}
}

func TestExists_True(t *testing.T) {
	coll := getTestCollection(t)
	ctx := context.Background()
	_, _ = InsertOne(ctx, coll, &testUser{Name: "Exists"})
	exists, err := Exists(ctx, coll, bson.M{"name": "Exists"})
	if err != nil {
		t.Fatalf("Exists failed: %v", err)
	}
	if !exists {
		t.Fatal("expected true")
	}
}

func TestExists_False(t *testing.T) {
	coll := getTestCollection(t)
	ctx := context.Background()
	exists, err := Exists(ctx, coll, bson.M{"name": "NoSuch"})
	if err != nil {
		t.Fatalf("Exists failed: %v", err)
	}
	if exists {
		t.Fatal("expected false")
	}
}

// --- Pagination ---

func TestFindWithPagination(t *testing.T) {
	coll := getTestCollection(t)
	ctx := context.Background()
	for i := range 25 {
		_, _ = InsertOne(ctx, coll, &testUser{Name: fmt.Sprintf("User%d", i), Age: i})
	}
	page, err := FindWithPagination[testUser](ctx, coll, bson.M{}, Page{
		Number: 1,
		Size:   10,
		Sort:   bson.D{{Key: "age", Value: 1}},
	})
	if err != nil {
		t.Fatalf("FindWithPagination failed: %v", err)
	}
	if len(page.Items) != 10 {
		t.Fatalf("expected 10 items, got %d", len(page.Items))
	}
	if page.Total != 25 {
		t.Fatalf("expected total 25, got %d", page.Total)
	}
	if page.TotalPages != 3 {
		t.Fatalf("expected 3 pages, got %d", page.TotalPages)
	}
	if !page.HasNext {
		t.Fatal("expected HasNext")
	}
	if page.HasPrev {
		t.Fatal("expected no HasPrev on page 1")
	}
}

func TestFindWithPagination_LastPage(t *testing.T) {
	coll := getTestCollection(t)
	ctx := context.Background()
	for i := range 25 {
		_, _ = InsertOne(ctx, coll, &testUser{Name: fmt.Sprintf("User%d", i), Age: i})
	}
	page, err := FindWithPagination[testUser](ctx, coll, bson.M{}, Page{Number: 3, Size: 10})
	if err != nil {
		t.Fatalf("FindWithPagination failed: %v", err)
	}
	if len(page.Items) != 5 {
		t.Fatalf("expected 5 items on last page, got %d", len(page.Items))
	}
	if page.HasNext {
		t.Fatal("expected no HasNext on last page")
	}
	if !page.HasPrev {
		t.Fatal("expected HasPrev on page 3")
	}
}

func TestFindWithCursorIteration(t *testing.T) {
	coll := getTestCollection(t)
	ctx := context.Background()
	_, _ = InsertOne(ctx, coll, &testUser{Name: "A"})
	_, _ = InsertOne(ctx, coll, &testUser{Name: "B"})
	_, _ = InsertOne(ctx, coll, &testUser{Name: "C"})
	var names []string
	err := FindWithCursorIterator(ctx, coll, bson.M{}, func(u testUser) error {
		names = append(names, u.Name)
		return nil
	})
	if err != nil {
		t.Fatalf("FindWithCursorIterator failed: %v", err)
	}
	if len(names) != 3 {
		t.Fatalf("expected 3 names, got %d", len(names))
	}
}
