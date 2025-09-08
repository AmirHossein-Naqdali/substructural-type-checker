package analysis

import (
	"TypeSystem/internal/ast"
	"TypeSystem/internal/types"
	"fmt"
)

// --- Environment for Scope and Symbol Management ---

type VariableInfo struct {
	Type       types.Type
	Usage      ast.UsageType
	UsageCount int
}

type FunctionInfo struct {
	ParamTypes      []types.Type
	ReturnType      types.Type
	ParamUsageTypes []ast.UsageType
	ParamNames      []string
}

type RecordInfo struct {
	Fields map[string]types.Type
}

type Environment struct {
	vars    map[string]*VariableInfo
	funcs   map[string]*FunctionInfo
	records map[string]*RecordInfo
	parent  *Environment
}

func PushEnvironment(parent *Environment) *Environment {
	return &Environment{
		vars:    make(map[string]*VariableInfo),
		funcs:   make(map[string]*FunctionInfo),
		records: make(map[string]*RecordInfo),
		parent:  parent,
	}
}

func PopEnvironment(env *Environment) *Environment {
	return env.parent
}

// Clone creates a deep copy of the environment for isolated checks (like if/else branches).
func (e *Environment) Clone() *Environment {
	clone := PushEnvironment(e.parent)
	for k, v := range e.records {
		clone.records[k] = v
	}
	for k, v := range e.funcs {
		clone.funcs[k] = v
	}
	// Deep copy variable info to track usage counts independently
	for k, v := range e.vars {
		clone.vars[k] = &VariableInfo{
			Type:       v.Type,
			Usage:      v.Usage,
			UsageCount: v.UsageCount,
		}
	}
	return clone
}

func (e *Environment) DefineVar(name string, vType types.Type, usage ast.UsageType) error {
	if _, exists := e.vars[name]; exists {
		return fmt.Errorf("variable '%s' already declared", name)
	}
	e.vars[name] = &VariableInfo{Type: vType, Usage: usage, UsageCount: 0}
	return nil
}

func (e *Environment) DefineFunc(name string, info *FunctionInfo) error {
	if _, exists := e.funcs[name]; exists {
		return fmt.Errorf("function '%s' already declared", name)
	}
	e.funcs[name] = info
	return nil
}

func (e *Environment) DefineRecord(name string, info *RecordInfo) error {
	if _, exists := e.records[name]; exists {
		return fmt.Errorf("record '%s' already declared", name)
	}
	e.records[name] = info
	return nil
}

func (e *Environment) LookupVar(name string) (*VariableInfo, bool) {
	for env := e; env != nil; env = env.parent {
		if v, ok := env.vars[name]; ok {
			return v, true
		}
	}
	return nil, false
}

func (e *Environment) LookupFunc(name string) (*FunctionInfo, bool) {
	for env := e; env != nil; env = env.parent {
		if f, ok := env.funcs[name]; ok {
			return f, true
		}
	}
	return nil, false
}

func (e *Environment) LookupRecord(name string) (*RecordInfo, bool) {
	for env := e; env != nil; env = env.parent {
		if r, ok := env.records[name]; ok {
			return r, true
		}
	}
	return nil, false
}

func (e *Environment) UpdateFunc(name string, info *FunctionInfo) {
	e.funcs[name] = info
}

func (e *Environment) UpdateRecord(name string, info *RecordInfo) {
	e.records[name] = info
}
