package parser

import (
	"TypeSystem/internal/ast"
	"TypeSystem/internal/types"
	"encoding/json"
	"fmt"
)

// --- JSON Parsing ---

// jsonNode is a helper to determine the 'kind' of an AST node from JSON.
type jsonNode struct {
	Kind string `json:"kind"`
}

// NewProgramFromJSON is the entry point for parsing JSON into our AST.
func NewProgramFromJSON(data []byte) (*ast.Program, error) {
	var rawStmts []json.RawMessage
	if err := json.Unmarshal(data, &rawStmts); err != nil {
		return nil, fmt.Errorf("failed to unmarshal top-level statement array: %w", err)
	}

	prog := &ast.Program{}
	for _, rawStmt := range rawStmts {
		stmt, err := parseJSONStatement(rawStmt)
		if err != nil {
			return nil, err
		}
		prog.Statements = append(prog.Statements, stmt)
	}
	return prog, nil
}

func parseJSONStatement(data json.RawMessage) (ast.Statement, error) {
	var node jsonNode
	if err := json.Unmarshal(data, &node); err != nil {
		return nil, fmt.Errorf("could not determine statement kind: %w", err)
	}

	switch node.Kind {
	case "VarDeclStmt":
		var s struct {
			UsageType ast.UsageType   `json:"usageType"`
			Name      string          `json:"name"`
			Value     json.RawMessage `json:"value"`
		}
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		expr, err := parseJSONExpression(s.Value)
		if err != nil {
			return nil, err
		}
		return &ast.VarDeclStmt{UsageType: s.UsageType, Name: s.Name, Value: expr}, nil

	case "RecordDefStmt":
		var s struct {
			Name   string `json:"name"`
			Fields []struct {
				Name string          `json:"name"`
				Type json.RawMessage `json:"type"`
			} `json:"fields"`
		}
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		fields := make([]ast.FieldDef, len(s.Fields))
		for i, f := range s.Fields {
			fieldType, err := parseJSONType(f.Type)
			if err != nil {
				return nil, err
			}
			fields[i] = ast.FieldDef{Name: f.Name, Type: fieldType}
		}
		return &ast.RecordDefStmt{Name: s.Name, Fields: fields}, nil

	case "FunDefStmt":
		var s struct {
			Name   string `json:"name"`
			Params []struct {
				UsageType ast.UsageType   `json:"usageType"`
				Name      string          `json:"name"`
				Type      json.RawMessage `json:"type"`
			} `json:"params"`
			Body json.RawMessage `json:"body"`
		}
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		params := make([]ast.Param, len(s.Params))
		for i, p := range s.Params {
			paramType, err := parseJSONType(p.Type)
			if err != nil {
				return nil, err
			}
			params[i] = ast.Param{UsageType: p.UsageType, Name: p.Name, Type: paramType}
		}
		body, err := parseJSONExpression(s.Body)
		if err != nil {
			return nil, err
		}
		return &ast.FunDefStmt{Name: s.Name, Params: params, Body: body}, nil

	case "ExprStmt":
		var s struct {
			Expression json.RawMessage `json:"expression"`
		}
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		expr, err := parseJSONExpression(s.Expression)
		if err != nil {
			return nil, err
		}
		return &ast.ExprStmt{Expression: expr}, nil

	default:
		return nil, fmt.Errorf("unknown statement kind in JSON: %s", node.Kind)
	}
}

func parseJSONExpression(data json.RawMessage) (ast.Expression, error) {
	var node jsonNode
	if err := json.Unmarshal(data, &node); err != nil {
		return nil, fmt.Errorf("could not determine expression kind: %w", err)
	}

	switch node.Kind {
	case "IntLiteral":
		var e struct {
			Value int64 `json:"value"`
		}
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &ast.IntLiteral{Value: e.Value}, nil

	case "StringLiteral":
		var e struct {
			Value string `json:"value"`
		}
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &ast.StringLiteral{Value: e.Value}, nil

	case "BoolLiteral":
		var e struct {
			Value bool `json:"value"`
		}
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &ast.BoolLiteral{Value: e.Value}, nil

	case "VarExpr":
		var e struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &ast.VarExpr{Name: e.Name}, nil

	case "BinaryExpr":
		var e struct {
			Op  string          `json:"op"`
			LHS json.RawMessage `json:"lhs"`
			RHS json.RawMessage `json:"rhs"`
		}
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		lhs, err := parseJSONExpression(e.LHS)
		if err != nil {
			return nil, err
		}
		rhs, err := parseJSONExpression(e.RHS)
		if err != nil {
			return nil, err
		}
		return &ast.BinaryExpr{Op: e.Op, LHS: lhs, RHS: rhs}, nil

	case "UnaryExpr":
		var e struct {
			Op  string          `json:"op"`
			RHS json.RawMessage `json:"rhs"`
		}
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		rhs, err := parseJSONExpression(e.RHS)
		if err != nil {
			return nil, err
		}
		return &ast.UnaryExpr{Op: e.Op, RHS: rhs}, nil

	case "CallExpr":
		var e struct {
			Callee    json.RawMessage   `json:"callee"`
			Arguments []json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		callee, err := parseJSONExpression(e.Callee)
		if err != nil {
			return nil, err
		}
		args := make([]ast.Expression, len(e.Arguments))
		for i, argData := range e.Arguments {
			arg, err := parseJSONExpression(argData)
			if err != nil {
				return nil, err
			}
			args[i] = arg
		}
		return &ast.CallExpr{Callee: callee, Arguments: args}, nil

	case "IfExpr":
		var e struct {
			Condition json.RawMessage `json:"condition"`
			Then      json.RawMessage `json:"then"`
			Else      json.RawMessage `json:"else"`
		}
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		cond, err := parseJSONExpression(e.Condition)
		if err != nil {
			return nil, err
		}
		then, err := parseJSONExpression(e.Then)
		if err != nil {
			return nil, err
		}
		els, err := parseJSONExpression(e.Else)
		if err != nil {
			return nil, err
		}
		return &ast.IfExpr{Condition: cond, Then: then, Else: els}, nil

	case "RecordInitExpr":
		var e struct {
			RecordName string `json:"recordName"`
			Fields     []struct {
				Name  string          `json:"name"`
				Value json.RawMessage `json:"value"`
			} `json:"fields"`
		}
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		fields := make([]ast.FieldInit, len(e.Fields))
		for i, f := range e.Fields {
			val, err := parseJSONExpression(f.Value)
			if err != nil {
				return nil, err
			}
			fields[i] = ast.FieldInit{Name: f.Name, Value: val}
		}
		return &ast.RecordInitExpr{RecordName: e.RecordName, Fields: fields}, nil

	case "FieldAccessExpr":
		var e struct {
			Record json.RawMessage `json:"record"`
			Field  string          `json:"field"`
		}
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		rec, err := parseJSONExpression(e.Record)
		if err != nil {
			return nil, err
		}
		return &ast.FieldAccessExpr{Record: rec, Field: e.Field}, nil

	case "ListExpr":
		var e struct {
			Elements []json.RawMessage `json:"elements"`
		}
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		elems := make([]ast.Expression, len(e.Elements))
		for i, elemData := range e.Elements {
			elem, err := parseJSONExpression(elemData)
			if err != nil {
				return nil, err
			}
			elems[i] = elem
		}
		return &ast.ListExpr{Elements: elems}, nil

	default:
		return nil, fmt.Errorf("unknown expression kind in JSON: %s", node.Kind)
	}
}

func parseJSONType(data json.RawMessage) (types.Type, error) {
	var node jsonNode
	if err := json.Unmarshal(data, &node); err != nil {
		return nil, fmt.Errorf("could not determine type kind: %w", err)
	}

	switch node.Kind {
	case "IntType":
		return &types.IntType{}, nil
	case "StringType":
		return &types.StringType{}, nil
	case "BoolType":
		return &types.BoolType{}, nil
	case "RecordType":
		var t struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal(data, &t); err != nil {
			return nil, err
		}
		return &types.RecordType{Name: t.Name}, nil
	case "ListType":
		var t struct {
			ElementType json.RawMessage `json:"elementType"`
		}
		if err := json.Unmarshal(data, &t); err != nil {
			return nil, err
		}
		elemType, err := parseJSONType(t.ElementType)
		if err != nil {
			return nil, err
		}
		return &types.ListType{ElementType: elemType}, nil
	default:
		return nil, fmt.Errorf("unknown type kind in JSON: %s", node.Kind)
	}
}
