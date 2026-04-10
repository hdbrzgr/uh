package mongo

import (
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestMatch(t *testing.T) {
	stage := Match(bson.M{"status": "active"})
	if stage[0].Key != "$match" {
		t.Fatalf("expected $match, got %s", stage[0].Key)
	}
}

func TestGroup(t *testing.T) {
	stage := Group("$category", bson.M{"total": bson.M{"$sum": "$amount"}})
	if stage[0].Key != "$group" {
		t.Fatalf("expected $group, got %s", stage[0].Key)
	}
}

func TestSortStage(t *testing.T) {
	stage := SortStage(bson.D{{Key: "name", Value: 1}})
	if stage[0].Key != "$sort" {
		t.Fatalf("expected $sort, got %s", stage[0].Key)
	}
}

func TestLimitStage(t *testing.T) {
	stage := LimitStage(10)
	if stage[0].Key != "$limit" {
		t.Fatalf("expected $limit, got %s", stage[0].Key)
	}
	if stage[0].Value != int64(10) {
		t.Fatalf("expected 10, got %v", stage[0].Value)
	}
}

func TestSkipStage(t *testing.T) {
	stage := SkipStage(5)
	if stage[0].Key != "$skip" {
		t.Fatalf("expected $skip, got %s", stage[0].Key)
	}
}

func TestProject(t *testing.T) {
	stage := Project(bson.M{"name": 1, "email": 1})
	if stage[0].Key != "$project" {
		t.Fatalf("expected $project, got %s", stage[0].Key)
	}
}

func TestUnwind(t *testing.T) {
	stage := Unwind("$tags")
	if stage[0].Key != "$unwind" {
		t.Fatalf("expected $unwind, got %s", stage[0].Key)
	}
}

func TestLookup(t *testing.T) {
	stage := Lookup("orders", "user_id", "_id", "user_orders")
	if stage[0].Key != "$lookup" {
		t.Fatalf("expected $lookup, got %s", stage[0].Key)
	}
}

func TestAddFields(t *testing.T) {
	stage := AddFields(bson.M{"fullName": bson.M{"$concat": bson.A{"$first", " ", "$last"}}})
	if stage[0].Key != "$addFields" {
		t.Fatalf("expected $addFields, got %s", stage[0].Key)
	}
}

func TestCountStage(t *testing.T) {
	stage := CountStage("total")
	if stage[0].Key != "$count" {
		t.Fatalf("expected $count, got %s", stage[0].Key)
	}
}

func TestOut(t *testing.T) {
	stage := Out("results")
	if stage[0].Key != "$out" {
		t.Fatalf("expected $out, got %s", stage[0].Key)
	}
}

func TestMergeStage(t *testing.T) {
	stage := MergeStage("results")
	if stage[0].Key != "$merge" {
		t.Fatalf("expected $merge, got %s", stage[0].Key)
	}
}

func TestBuildPipeline(t *testing.T) {
	p := BuildPipeline(
		Match(bson.M{"status": "active"}),
		SortStage(bson.D{{Key: "name", Value: 1}}),
		LimitStage(10),
	)
	if len(p) != 3 {
		t.Fatalf("expected 3 stages, got %d", len(p))
	}
}
