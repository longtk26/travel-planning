// Package jsonb provides a generic GORM column type stored as PostgreSQL JSONB.
package jsonb

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// JSONB wraps any JSON-serialisable value. Callers must not store nil slices in
// columns that are constrained to JSON arrays (nil marshals to `null`).
type JSONB[T any] struct {
	Data T
}

func Of[T any](data T) JSONB[T] {
	return JSONB[T]{Data: data}
}

func (j JSONB[T]) Value() (driver.Value, error) {
	b, err := json.Marshal(j.Data)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

func (j *JSONB[T]) Scan(src any) error {
	var zero T
	switch v := src.(type) {
	case nil:
		j.Data = zero
		return nil
	case []byte:
		return json.Unmarshal(v, &j.Data)
	case string:
		return json.Unmarshal([]byte(v), &j.Data)
	default:
		return fmt.Errorf("jsonb: cannot scan %T", src)
	}
}

func (JSONB[T]) GormDataType() string {
	return "jsonb"
}
