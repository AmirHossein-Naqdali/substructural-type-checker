package language

import "fmt"

// --- Type System Representations ---

type Type interface {
	isType()
	String() string
}

type IntType struct{}
type StringType struct{}
type BoolType struct{}
type RecordType struct{ Name string }
type ListType struct{ ElementType Type }

// TypeVariable represents a generic type used during inference (e.g., for empty lists).
type TypeVariable struct{ ID int }

func (t *IntType) isType()      {}
func (t *StringType) isType()   {}
func (t *BoolType) isType()     {}
func (t *RecordType) isType()   {}
func (t *ListType) isType()     {}
func (t *TypeVariable) isType() {}

// --- String representations for pretty printing ---

func (t *IntType) String() string      { return "int" }
func (t *StringType) String() string   { return "string" }
func (t *BoolType) String() string     { return "boolean" }
func (t *RecordType) String() string   { return t.Name }
func (t *ListType) String() string     { return fmt.Sprintf("list<%s>", t.ElementType) }
func (t *TypeVariable) String() string { return fmt.Sprintf("t%d", t.ID) }
