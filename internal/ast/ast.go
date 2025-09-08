package ast

import (
	"TypeSystem/internal/types"
	"fmt"
	"strings"
)

// --- Core Language Data Types (AST) ---

// UsageType represents 'affine' or 'relevant' variable constraints.
type UsageType string

const (
	UsageAffine   UsageType = "affine"
	UsageRelevant UsageType = "relevant"
)

// Statement Interfaces for AST nodes
type Statement interface {
	isStatement()
	String() string // CORRECTED: Added 'string' return type
}

type Expression interface {
	isExpression()
	String() string // CORRECTED: Added 'string' return type
}

// Program is the root of the AST.
type Program struct {
	Statements []Statement
}

// --- Statement Nodes ---

type VarDeclStmt struct {
	UsageType UsageType
	Name      string
	Value     Expression
}

type FunDefStmt struct {
	Name   string
	Params []Param
	Body   Expression
}

type Param struct {
	UsageType UsageType
	Name      string
	Type      types.Type
}

type RecordDefStmt struct {
	Name   string
	Fields []FieldDef
}

type FieldDef struct {
	Name string
	Type types.Type
}

type ExprStmt struct {
	Expression Expression
}

func (v *VarDeclStmt) isStatement()   {}
func (f *FunDefStmt) isStatement()    {}
func (r *RecordDefStmt) isStatement() {}
func (e *ExprStmt) isStatement()      {}

// --- Expression Nodes ---

type IntLiteral struct{ Value int64 }
type StringLiteral struct{ Value string }
type BoolLiteral struct{ Value bool }
type VarExpr struct{ Name string }

type BinaryExpr struct {
	Op  string // e.g., "+"
	LHS Expression
	RHS Expression
}

type UnaryExpr struct {
	Op  string // e.g., "!"
	RHS Expression
}

type CallExpr struct {
	Callee    Expression
	Arguments []Expression
}

type IfExpr struct {
	Condition Expression
	Then      Expression
	Else      Expression
}

type RecordInitExpr struct {
	RecordName string
	Fields     []FieldInit
}

type FieldInit struct {
	Name  string
	Value Expression
}

type FieldAccessExpr struct {
	Record Expression
	Field  string
}

type ListExpr struct {
	Elements []Expression
}

func (i *IntLiteral) isExpression()      {}
func (s *StringLiteral) isExpression()   {}
func (b *BoolLiteral) isExpression()     {}
func (v *VarExpr) isExpression()         {}
func (b *BinaryExpr) isExpression()      {}
func (u *UnaryExpr) isExpression()       {}
func (c *CallExpr) isExpression()        {}
func (i *IfExpr) isExpression()          {}
func (r *RecordInitExpr) isExpression()  {}
func (f *FieldAccessExpr) isExpression() {}
func (l *ListExpr) isExpression()        {}

// --- String representations for pretty printing ---

func (p *Program) String() string {
	var sb strings.Builder
	for _, s := range p.Statements {
		sb.WriteString(s.String())
		sb.WriteString("\n")
	}
	return sb.String()
}
func (v *VarDeclStmt) String() string {
	return fmt.Sprintf("%s %s = %s", v.UsageType, v.Name, v.Value)
}
func (f *FunDefStmt) String() string {
	var params []string
	for _, p := range f.Params {
		params = append(params, fmt.Sprintf("%s %s: %s", p.UsageType, p.Name, p.Type))
	}
	return fmt.Sprintf("fun %s(%s) = %s", f.Name, strings.Join(params, ", "), f.Body)
}
func (r *RecordDefStmt) String() string {
	var fields []string
	for _, f := range r.Fields {
		fields = append(fields, fmt.Sprintf("%s: %s", f.Name, f.Type))
	}
	return fmt.Sprintf("record %s { %s }", r.Name, strings.Join(fields, ", "))
}
func (e *ExprStmt) String() string      { return e.Expression.String() }
func (i *IntLiteral) String() string    { return fmt.Sprintf("%d", i.Value) }
func (s *StringLiteral) String() string { return fmt.Sprintf(`"%s"`, s.Value) }
func (b *BoolLiteral) String() string   { return fmt.Sprintf("%t", b.Value) }
func (v *VarExpr) String() string       { return v.Name }
func (b *BinaryExpr) String() string    { return fmt.Sprintf("(%s %s %s)", b.LHS, b.Op, b.RHS) }
func (u *UnaryExpr) String() string     { return fmt.Sprintf("(%s%s)", u.Op, u.RHS) }
func (c *CallExpr) String() string {
	var args []string
	for _, a := range c.Arguments {
		args = append(args, a.String())
	}
	return fmt.Sprintf("%s(%s)", c.Callee, strings.Join(args, ", "))
}
func (i *IfExpr) String() string {
	return fmt.Sprintf("if %s then %s else %s", i.Condition, i.Then, i.Else)
}
func (r *RecordInitExpr) String() string {
	var fields []string
	for _, f := range r.Fields {
		fields = append(fields, fmt.Sprintf("%s = %s", f.Name, f.Value))
	}
	return fmt.Sprintf("%s { %s }", r.RecordName, strings.Join(fields, ", "))
}
func (f *FieldAccessExpr) String() string { return fmt.Sprintf("%s.%s", f.Record, f.Field) }
func (l *ListExpr) String() string {
	var elems []string
	for _, e := range l.Elements {
		elems = append(elems, e.String())
	}
	return fmt.Sprintf("[%s]", strings.Join(elems, ", "))
}
