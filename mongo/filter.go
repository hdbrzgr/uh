package mongo

import (
	"go.mongodb.org/mongo-driver/v2/bson"
)

// FilterBuilder provides a fluent API for constructing MongoDB query filters.
type FilterBuilder struct {
	conditions bson.D
}

// NewFilter creates a new FilterBuilder.
func NewFilter() *FilterBuilder {
	return &FilterBuilder{}
}

func (f *FilterBuilder) addCondition(field string, op string, value any) *FilterBuilder {
	f.conditions = append(f.conditions, bson.E{Key: field, Value: bson.M{op: value}})
	return f
}

func (f *FilterBuilder) Eq(field string, value any) *FilterBuilder {
	return f.addCondition(field, "$eq", value)
}

func (f *FilterBuilder) Ne(field string, value any) *FilterBuilder {
	return f.addCondition(field, "$ne", value)
}

func (f *FilterBuilder) Gt(field string, value any) *FilterBuilder {
	return f.addCondition(field, "$gt", value)
}

func (f *FilterBuilder) Gte(field string, value any) *FilterBuilder {
	return f.addCondition(field, "$gte", value)
}

func (f *FilterBuilder) Lt(field string, value any) *FilterBuilder {
	return f.addCondition(field, "$lt", value)
}

func (f *FilterBuilder) Lte(field string, value any) *FilterBuilder {
	return f.addCondition(field, "$lte", value)
}

func (f *FilterBuilder) In(field string, values ...any) *FilterBuilder {
	arr := bson.A{}
	for _, v := range values {
		arr = append(arr, v)
	}
	return f.addCondition(field, "$in", arr)
}

func (f *FilterBuilder) Nin(field string, values ...any) *FilterBuilder {
	arr := bson.A{}
	for _, v := range values {
		arr = append(arr, v)
	}
	return f.addCondition(field, "$nin", arr)
}

func (f *FilterBuilder) Regex(field string, pattern string) *FilterBuilder {
	return f.addCondition(field, "$regex", pattern)
}

func (f *FilterBuilder) Exists(field string, exists bool) *FilterBuilder {
	return f.addCondition(field, "$exists", exists)
}

func (f *FilterBuilder) And(filters ...*FilterBuilder) *FilterBuilder {
	arr := bson.A{}
	for _, fb := range filters {
		arr = append(arr, fb.Build())
	}
	f.conditions = append(f.conditions, bson.E{Key: "$and", Value: arr})
	return f
}

func (f *FilterBuilder) Or(filters ...*FilterBuilder) *FilterBuilder {
	arr := bson.A{}
	for _, fb := range filters {
		arr = append(arr, fb.Build())
	}
	f.conditions = append(f.conditions, bson.E{Key: "$or", Value: arr})
	return f
}

func (f *FilterBuilder) Not(filter *FilterBuilder) *FilterBuilder {
	inner := filter.Build()
	for _, cond := range inner {
		f.conditions = append(f.conditions, bson.E{Key: cond.Key, Value: bson.M{"$not": cond.Value}})
	}
	return f
}

func (f *FilterBuilder) ElemMatch(field string, filter *FilterBuilder) *FilterBuilder {
	return f.addCondition(field, "$elemMatch", filter.Build())
}

func (f *FilterBuilder) Size(field string, size int) *FilterBuilder {
	return f.addCondition(field, "$size", size)
}

func (f *FilterBuilder) Type(field string, t string) *FilterBuilder {
	return f.addCondition(field, "$type", t)
}

func (f *FilterBuilder) Build() bson.D {
	if f.conditions == nil {
		return bson.D{}
	}
	return f.conditions
}
