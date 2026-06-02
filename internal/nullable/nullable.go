package nullable

import (
	"encoding/json"
)

// Nullable represents a three-state value for JSON PATCH operations:
// 1. Field absent from JSON  -> Present=false, Value=zero, Null=false
// 2. Field set to null       -> Present=true,  Value=zero, Null=true
// 3. Field set to a value    -> Present=true,  Value=val,  Null=false
type Nullable[T any] struct {
	Value   T
	Present bool
	Null    bool
}

func (n *Nullable[T]) UnmarshalJSON(data []byte) error {
	n.Present = true

	if string(data) == "null" {
		n.Null = true
		return nil
	}

	return json.Unmarshal(data, &n.Value)
}

func NewValue[T any](val T) Nullable[T] {
	return Nullable[T]{Value: val, Present: true, Null: false}
}

func NewNull[T any]() Nullable[T] {
	return Nullable[T]{Present: true, Null: true}
}
