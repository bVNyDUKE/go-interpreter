package object

import (
	"fmt"
)

type ObjectType string

type Object interface {
	Type() ObjectType
	Inspect() string
}

const (
	INTEGER_OBJ = "INTEGER"
	NULL_OBJ    = "OBJ"
	BOOLEAN_OBJ = "BOOLEAN"
)

type Integer struct {
	Value int64
}

// i changed this from pointer receiver to value
func (i Integer) Inspect() string  { return fmt.Sprintf("%d", i.Value) }
func (i Integer) Type() ObjectType { return INTEGER_OBJ }

type Boolean struct {
	Value bool
}

func (b Boolean) Inspect() string  { return fmt.Sprintf("%t", b.Value) }
func (b Boolean) Type() ObjectType { return BOOLEAN_OBJ }

type Null struct{}

func (n Null) Inspect() string  { return "null" }
func (n Null) Type() ObjectType { return NULL_OBJ }
