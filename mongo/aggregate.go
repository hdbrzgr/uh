package mongo

import (
	"maps"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func Match(filter any) bson.D {
	return bson.D{{Key: "$match", Value: filter}}
}

func Group(id any, accumulators bson.M) bson.D {
	group := bson.M{"_id": id}
	maps.Copy(group, accumulators)
	return bson.D{{Key: "$group", Value: group}}
}

func SortStage(sort bson.D) bson.D {
	return bson.D{{Key: "$sort", Value: sort}}
}

func LimitStage(n int64) bson.D {
	return bson.D{{Key: "$limit", Value: n}}
}

func SkipStage(n int64) bson.D {
	return bson.D{{Key: "$skip", Value: n}}
}

func Project(projection bson.M) bson.D {
	return bson.D{{Key: "$project", Value: projection}}
}

func Unwind(path string) bson.D {
	return bson.D{{Key: "$unwind", Value: path}}
}

func Lookup(from, localField, foreignField, as string) bson.D {
	return bson.D{{Key: "$lookup", Value: bson.M{
		"from":         from,
		"localField":   localField,
		"foreignField": foreignField,
		"as":           as,
	}}}
}

func AddFields(fields bson.M) bson.D {
	return bson.D{{Key: "$addFields", Value: fields}}
}

func CountStage(field string) bson.D {
	return bson.D{{Key: "$count", Value: field}}
}

func Out(collection string) bson.D {
	return bson.D{{Key: "$out", Value: collection}}
}

func MergeStage(into string) bson.D {
	return bson.D{{Key: "$merge", Value: into}}
}

func BuildPipeline(stages ...bson.D) mongo.Pipeline {
	return stages
}
