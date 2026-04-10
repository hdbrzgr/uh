package mongo

import (
	"context"
	"fmt"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestNewRepository_WithCollectioner(t *testing.T) {
	db := getTestDB(t)
	repo := NewRepository[testUser](db)
	if repo.collName != "test_users" {
		t.Fatalf("expected test_users, got %s", repo.collName)
	}
}

func TestNewRepository_WithExplicitName(t *testing.T) {
	db := getTestDB(t)
	repo := NewRepository[testUser](db, WithCollectionName("custom_users"))
	if repo.collName != "custom_users" {
		t.Fatalf("expected custom_users, got %s", repo.collName)
	}
}

func TestNewRepository_AutoDerived(t *testing.T) {
	db := getTestDB(t)
	repo := NewRepository[testRawDoc](db)
	if repo.collName != "test_raw_docs" {
		t.Fatalf("expected test_raw_docs, got %s", repo.collName)
	}
}

func newTestRepo(t *testing.T) *Repository[testUser] {
	t.Helper()
	db := getTestDB(t)
	collName := fmt.Sprintf("repo_test_%s_%d", t.Name(), bson.NewObjectID().Timestamp().UnixNano())
	repo := NewRepository[testUser](db, WithCollectionName(collName))
	t.Cleanup(func() { _ = repo.Raw().Drop(context.Background()) })
	return repo
}

func TestRepository_InsertAndFind(t *testing.T) {
	repo := newTestRepo(t)
	ctx := context.Background()
	user := &testUser{Name: "RepoUser", Email: "repo@test.com", Age: 25}
	_, err := repo.InsertOne(ctx, user)
	if err != nil {
		t.Fatalf("InsertOne failed: %v", err)
	}
	found, err := repo.FindByID(ctx, user.GetID())
	if err != nil {
		t.Fatalf("FindByID failed: %v", err)
	}
	if found.Name != "RepoUser" {
		t.Fatalf("expected RepoUser, got %s", found.Name)
	}
}

func TestRepository_FindMany(t *testing.T) {
	repo := newTestRepo(t)
	ctx := context.Background()
	_, _ = repo.InsertOne(ctx, &testUser{Name: "A", Age: 20})
	_, _ = repo.InsertOne(ctx, &testUser{Name: "B", Age: 30})
	users, err := repo.FindMany(ctx, bson.M{})
	if err != nil {
		t.Fatalf("FindMany failed: %v", err)
	}
	if len(users) != 2 {
		t.Fatalf("expected 2 users, got %d", len(users))
	}
}

func TestRepository_Delete_SoftDelete(t *testing.T) {
	repo := newTestRepo(t)
	ctx := context.Background()
	user := &testUser{Name: "SoftDel"}
	_, _ = repo.InsertOne(ctx, user)
	_, err := repo.DeleteByID(ctx, user.GetID())
	if err != nil {
		t.Fatalf("DeleteByID failed: %v", err)
	}
	users, _ := repo.FindMany(ctx, bson.M{})
	if len(users) != 0 {
		t.Fatalf("expected 0 users, got %d", len(users))
	}
}

func TestRepository_Count(t *testing.T) {
	repo := newTestRepo(t)
	ctx := context.Background()
	_, _ = repo.InsertOne(ctx, &testUser{Name: "A"})
	_, _ = repo.InsertOne(ctx, &testUser{Name: "B"})
	count, err := repo.Count(ctx, bson.M{})
	if err != nil {
		t.Fatalf("Count failed: %v", err)
	}
	if count != 2 {
		t.Fatalf("expected 2, got %d", count)
	}
}

func TestRepository_Exists(t *testing.T) {
	repo := newTestRepo(t)
	ctx := context.Background()
	_, _ = repo.InsertOne(ctx, &testUser{Name: "A"})
	exists, _ := repo.Exists(ctx, bson.M{"name": "A"})
	if !exists {
		t.Fatal("expected true")
	}
	exists, _ = repo.Exists(ctx, bson.M{"name": "Z"})
	if exists {
		t.Fatal("expected false")
	}
}

func TestRepository_Pagination(t *testing.T) {
	repo := newTestRepo(t)
	ctx := context.Background()
	for i := range 15 {
		_, _ = repo.InsertOne(ctx, &testUser{Name: fmt.Sprintf("U%d", i), Age: i})
	}
	page, err := repo.FindWithPagination(ctx, bson.M{}, Page{Number: 1, Size: 10})
	if err != nil {
		t.Fatalf("FindWithPagination failed: %v", err)
	}
	if len(page.Items) != 10 {
		t.Fatalf("expected 10 items, got %d", len(page.Items))
	}
	if page.Total != 15 {
		t.Fatalf("expected total 15, got %d", page.Total)
	}
}

func TestRepository_Where(t *testing.T) {
	repo := newTestRepo(t)
	ctx := context.Background()
	_, _ = repo.InsertOne(ctx, &testUser{Name: "Admin", Age: 30})
	_, _ = repo.InsertOne(ctx, &testUser{Name: "User1", Age: 20})
	_, _ = repo.InsertOne(ctx, &testUser{Name: "User2", Age: 20})
	youngRepo := repo.Where(bson.M{"age": 20})
	users, err := youngRepo.FindMany(ctx, bson.M{})
	if err != nil {
		t.Fatalf("FindMany failed: %v", err)
	}
	if len(users) != 2 {
		t.Fatalf("expected 2 users in scoped repo, got %d", len(users))
	}
	count, _ := youngRepo.Count(ctx, bson.M{})
	if count != 2 {
		t.Fatalf("expected count 2, got %d", count)
	}
}

func TestRepository_Restore(t *testing.T) {
	repo := newTestRepo(t)
	ctx := context.Background()
	user := &testUser{Name: "Restorable"}
	_, _ = repo.InsertOne(ctx, user)
	_, _ = repo.DeleteByID(ctx, user.GetID())
	users, _ := repo.FindMany(ctx, bson.M{})
	if len(users) != 0 {
		t.Fatalf("expected 0 after delete, got %d", len(users))
	}
	_, err := repo.Restore(ctx, bson.M{"_id": user.GetID()})
	if err != nil {
		t.Fatalf("Restore failed: %v", err)
	}
	users, _ = repo.FindMany(ctx, bson.M{})
	if len(users) != 1 {
		t.Fatalf("expected 1 after restore, got %d", len(users))
	}
}

func TestRepository_FindDeleted(t *testing.T) {
	repo := newTestRepo(t)
	ctx := context.Background()
	_, _ = repo.InsertOne(ctx, &testUser{Name: "Active"})
	deleted := &testUser{Name: "Deleted"}
	_, _ = repo.InsertOne(ctx, deleted)
	_, _ = repo.DeleteByID(ctx, deleted.GetID())
	users, err := repo.FindDeleted(ctx, bson.M{})
	if err != nil {
		t.Fatalf("FindDeleted failed: %v", err)
	}
	if len(users) != 1 {
		t.Fatalf("expected 1 deleted user, got %d", len(users))
	}
	if users[0].Name != "Deleted" {
		t.Fatalf("expected Deleted, got %s", users[0].Name)
	}
}

func TestRepository_Raw(t *testing.T) {
	db := getTestDB(t)
	repo := NewRepository[testUser](db, WithCollectionName("raw_test"))
	coll := repo.Raw()
	if coll == nil {
		t.Fatal("expected non-nil collection from Raw()")
	}
}
