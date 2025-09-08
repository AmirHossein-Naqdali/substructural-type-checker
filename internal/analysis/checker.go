package analysis

import (
	"TypeSystem/internal/ast"
	"TypeSystem/internal/types"
	"fmt"
)

// --- The Type Checker ---

type TypeChecker struct {
	env           *Environment
	substitutions map[int]types.Type // For unifying type variables
	nextTypeVarID int
}

func NewTypeChecker() *TypeChecker {
	return &TypeChecker{
		env:           PushEnvironment(nil), // Global environment
		substitutions: make(map[int]types.Type),
		nextTypeVarID: 0,
	}
}

func (tc *TypeChecker) newTypeVariable() *types.TypeVariable {
	tv := &types.TypeVariable{ID: tc.nextTypeVarID}
	tc.nextTypeVarID++
	return tv
}

// applySubs recursively applies substitutions to a type until it's no longer a type variable.
func (tc *TypeChecker) applySubs(t types.Type) types.Type {
	switch tt := t.(type) {
	case *types.TypeVariable:
		if sub, ok := tc.substitutions[tt.ID]; ok {
			return tc.applySubs(sub) // Apply further substitutions
		}
	case *types.ListType:
		tt.ElementType = tc.applySubs(tt.ElementType)
	}
	return t
}

func typesEqual(t1, t2 types.Type) bool {
	// A simple structural equality check for resolved types.
	return t1.String() == t2.String()
}

// unify attempts to make two types equal, creating substitutions if necessary.
func (tc *TypeChecker) unify(t1, t2 types.Type) error {
	t1 = tc.applySubs(t1)
	t2 = tc.applySubs(t2)

	if tv, ok := t1.(*types.TypeVariable); ok {
		return tc.unifyVar(tv, t2)
	}
	if tv, ok := t2.(*types.TypeVariable); ok {
		return tc.unifyVar(tv, t1)
	}

	switch tt1 := t1.(type) {
	case *types.ListType:
		if tt2, ok := t2.(*types.ListType); ok {
			return tc.unify(tt1.ElementType, tt2.ElementType)
		}
	}

	if !typesEqual(t1, t2) {
		//return fmt.Errorf("type mismatch: cannot unify %s with %s", t1, t2)
		return fmt.Errorf("type mismatch: expected %s but got %s", t1, t2)
		//return fmt.Errorf("type mismatch: expected %s but got %s", t2, t1)
	}

	return nil
}

func (tc *TypeChecker) unifyVar(tv *types.TypeVariable, t types.Type) error {
	if tv2, ok := t.(*types.TypeVariable); ok && tv.ID == tv2.ID {
		return nil // Unifying a variable with itself
	}
	// Occurs check: prevent infinite types like t1 = list<t1>
	if tc.occurs(tv.ID, t) {
		return fmt.Errorf("type error: circular reference detected for %s in %s", tv, t)
	}
	tc.substitutions[tv.ID] = t
	return nil
}

func (tc *TypeChecker) occurs(id int, t types.Type) bool {
	t = tc.applySubs(t)
	switch tt := t.(type) {
	case *types.TypeVariable:
		return tt.ID == id
	case *types.ListType:
		return tc.occurs(id, tt.ElementType)
	default:
		return false
	}
}

// Check is the main entry point for type checking a program.
func (tc *TypeChecker) Check(prog *ast.Program) error {
	// 1. Pre-pass: Collect all hoisted definitions (functions and records)
	if err := tc.prePass(prog.Statements); err != nil {
		return err
	}

	// 2. Main pass: Check statements sequentially
	for _, stmt := range prog.Statements {
		if err := tc.checkStatement(stmt); err != nil {
			return err
		}
	}

	// 3. Final usage validation pass
	if err := tc.validateUsage(tc.env); err != nil {
		return err
	}

	return nil
}

func (tc *TypeChecker) prePass(stmts []ast.Statement) error {
	for _, stmt := range stmts {
		switch s := stmt.(type) {
		case *ast.RecordDefStmt:
			if err := tc.env.DefineRecord(s.Name, &RecordInfo{}); err != nil {
				return err
			}
		case *ast.FunDefStmt:
			if err := tc.env.DefineFunc(s.Name, &FunctionInfo{}); err != nil {
				return err
			}
		}
	}

	for _, stmt := range stmts {
		switch s := stmt.(type) {
		case *ast.RecordDefStmt:
			fields := make(map[string]types.Type)
			for _, f := range s.Fields {
				if _, ok := fields[f.Name]; ok {
					return fmt.Errorf("duplicate field '%s' in record '%s'", f.Name, s.Name)
				}
				//fmt.Println(f.Name, f.Type)
				resolvedType, err := tc.resolveType(f.Type, s.Name)
				if err != nil {
					return err
				}
				//fields[f.Name] = f.Type
				fields[f.Name] = resolvedType
			}
			tc.env.UpdateRecord(s.Name, &RecordInfo{Fields: fields})

		case *ast.FunDefStmt:
			paramTypes := make([]types.Type, len(s.Params))
			paramUsageTypes := make([]ast.UsageType, len(s.Params))
			paramNames := make([]string, len(s.Params))
			for i, p := range s.Params {
				resolvedType, err := tc.resolveType(p.Type, s.Name)
				if err != nil {
					return err
				}
				//paramTypes[i] = p.Type
				paramTypes[i] = resolvedType
				paramUsageTypes[i] = p.UsageType
				paramNames[i] = p.Name
			}

			// Infer return type by checking the body in a temporary context.
			tempReturnType := tc.newTypeVariable()
			tempInfo := &FunctionInfo{
				ParamTypes:      paramTypes,
				ReturnType:      tempReturnType,
				ParamUsageTypes: paramUsageTypes,
				ParamNames:      paramNames,
			}
			tc.env.UpdateFunc(s.Name, tempInfo)
		}
	}
	// First pass for records
	//for _, stmt := range stmts {
	//	if rds, ok := stmt.(*RecordDefStmt); ok {
	//		fields := make(map[string]Type)
	//		for _, f := range rds.Fields {
	//			if _, ok := fields[f.Name]; ok {
	//				return fmt.Errorf("duplicate field '%s' in record '%s'", f.Name, rds.Name)
	//			}
	//			fields[f.Name] = f.Type
	//		}
	//		tc.env.DefineRecord(rds.Name, &RecordInfo{Fields: fields})
	//	}
	//}
	// Second pass for functions (so they can reference records)
	//for _, stmt := range stmts {
	//	if fds, ok := stmt.(*FunDefStmt); ok {
	//		paramTypes := make([]Type, len(fds.Params))
	//		paramUsageTypes := make([]UsageType, len(fds.Params))
	//		paramNames := make([]string, len(fds.Params))
	//		for i, p := range fds.Params {
	//			paramTypes[i] = p.Type
	//			paramUsageTypes[i] = p.UsageType
	//			paramNames[i] = p.Name
	//		}
	//
	//		// Infer return type by checking the body in a temporary context.
	//		tempReturnType := tc.newTypeVariable()
	//		tempInfo := &FunctionInfo{
	//			ParamTypes:      paramTypes,
	//			ReturnType:      tempReturnType,
	//			ParamUsageTypes: paramUsageTypes,
	//			ParamNames:      paramNames,
	//		}
	//		tc.env.DefineFunc(fds.Name, tempInfo)
	//
	//		funcScope := PushEnvironment(tc.env)
	//		for _, p := range fds.Params {
	//			funcScope.DefineVar(p.Name, p.Type, p.UsageType)
	//		}
	//
	//		originalEnv := tc.env
	//		tc.env = funcScope
	//		inferredReturnType, err := tc.inferExpression(fds.Body)
	//		tc.env = originalEnv
	//
	//		if err != nil {
	//			return fmt.Errorf("in function '%s': %w", fds.Name, err)
	//		}
	//
	//		if err := tc.unify(tempReturnType, inferredReturnType); err != nil {
	//			return fmt.Errorf("in function '%s': failed to unify return type: %w", fds.Name, err)
	//		}
	//
	//		info := &FunctionInfo{
	//			ParamTypes:      paramTypes,
	//			ReturnType:      tc.applySubs(inferredReturnType),
	//			ParamUsageTypes: paramUsageTypes,
	//			ParamNames:      paramNames,
	//		}
	//		tc.env.DefineFunc(fds.Name, info)
	//	}
	//}
	return nil
}

// resolveType checks if a type from the AST is valid and defined.
func (tc *TypeChecker) resolveType(t types.Type, contextName string) (types.Type, error) {
	switch t := t.(type) {
	case *types.IntType, *types.StringType, *types.BoolType:
		return t, nil // Primitives are always valid.
	case *types.ListType:
		// A list is valid if its element type is valid.
		resolvedElem, err := tc.resolveType(t.ElementType, contextName)
		if err != nil {
			return nil, err
		}
		return &types.ListType{ElementType: resolvedElem}, nil
	case *types.RecordType:
		// A record type is valid if its name is a defined record.
		if _, ok := tc.env.LookupRecord(t.Name); !ok {
			//if !ok { // Check if it's just a placeholder from stage 1
			//if !ok || vInfo.Type == nil { // Check if it's just a placeholder from stage 1
			return nil, fmt.Errorf("undefined type '%s' used in definition of '%s'", t.Name, contextName)
		}
		return t, nil
	}
	return nil, fmt.Errorf("internal: unknown type '%T' encountered during resolution", t)
}

func (tc *TypeChecker) checkStatement(stmt ast.Statement) error {
	switch s := stmt.(type) {
	case *ast.VarDeclStmt:
		valType, err := tc.inferExpression(s.Value)
		if err != nil {
			return err
		}
		if err := tc.env.DefineVar(s.Name, valType, s.UsageType); err != nil {
			return err
		}
		return nil

	case *ast.ExprStmt:
		_, err := tc.inferExpression(s.Expression)
		return err

	case *ast.FunDefStmt:
		funcInfo, _ := tc.env.LookupFunc(s.Name)
		//t := tc.env
		//for {
		//	fmt.Printf("%p ----- ", t)
		//	t = t.parent
		//	if t == nil {
		//		break
		//	}
		//}
		//println()
		tc.env = PushEnvironment(tc.env)
		//t = tc.env
		//for {
		//	fmt.Printf("%p ----- ", t)
		//	t = t.parent
		//	if t == nil {
		//		break
		//	}
		//}
		//println()
		//funcScope := PushEnvironment(tc.env)
		for i, pName := range funcInfo.ParamNames {
			//funcScope.DefineVar(pName, funcInfo.ParamTypes[i], funcInfo.ParamUsageTypes[i])
			if err := tc.env.DefineVar(pName, funcInfo.ParamTypes[i], funcInfo.ParamUsageTypes[i]); err != nil {
				return fmt.Errorf("in function '%s': %w", s.Name, err)
			}
		}

		//originalEnv := tc.env
		//tc.env = funcScope
		inferredReturnType, err := tc.inferExpression(s.Body)
		if err != nil { // Re-run for usage counts
			//return err
			return fmt.Errorf("in function '%s': %w", s.Name, err)
		}

		if err := tc.unify(funcInfo.ReturnType, inferredReturnType); err != nil {
			return fmt.Errorf("in function '%s': failed to unify return type: %w", s.Name, err)
		}

		tc.applySubs(inferredReturnType)

		//for key, value := range tc.substitutions {
		//	fmt.Printf("%d: %s ---- ", key, value.String())
		//}
		//fmt.Println()

		if err := tc.validateUsage(tc.env); err != nil {
			//if err := tc.validateUsage(funcScope); err != nil {
			return fmt.Errorf("in function '%s': %w", s.Name, err)
		}

		//tc.env = originalEnv
		tc.env = PopEnvironment(tc.env)

		//t = tc.env
		//for {
		//	fmt.Printf("%p ----- ", t)
		//	t = t.parent
		//	if t == nil {
		//		break
		//	}
		//}
		//println()
		return nil

	case *ast.RecordDefStmt:
		return nil // Already processed in pre-pass
	}
	return fmt.Errorf("unhandled statement type: %T", stmt)
}

func (tc *TypeChecker) inferExpression(expr ast.Expression) (types.Type, error) {
	switch e := expr.(type) {
	case *ast.IntLiteral:
		return &types.IntType{}, nil
	case *ast.StringLiteral:
		return &types.StringType{}, nil
	case *ast.BoolLiteral:
		return &types.BoolType{}, nil
	case *ast.VarExpr:
		//fmt.Printf("env: %p, expression:%s\n", tc.env, e.Name)
		if vInfo, ok := tc.env.LookupVar(e.Name); ok {
			//fmt.Println(tc.env)
			vInfo.UsageCount += 1
			//fmt.Printf("%p\n", vInfo)
			//vInfo.UsageCount = 3
			//fmt.Printf("%s: %d\n", e.Name, vInfo.UsageCount)
			if vInfo.Usage == ast.UsageAffine && vInfo.UsageCount > 1 {
				return nil, fmt.Errorf("usage error: affine variable '%s' used more than once", e.Name)
			}
			//fmt.Println(tc.env)
			//fmt.Printf("%s\n", tc.applySubs(vInfo.Type).String())
			return tc.applySubs(vInfo.Type), nil
		}
		if _, ok := tc.env.LookupFunc(e.Name); ok {
			return nil, fmt.Errorf("type error: function '%s' used as a value", e.Name)
		}
		return nil, fmt.Errorf("undefined variable '%s'", e.Name)

	case *ast.BinaryExpr:
		//fmt.Printf("env3: %p\n", tc.env)
		lhsType, err := tc.inferExpression(e.LHS)
		if err != nil {
			return nil, err
		}
		rhsType, err := tc.inferExpression(e.RHS)
		if err != nil {
			return nil, err
		}
		if err := tc.unify(lhsType, rhsType); err != nil {
			return nil, fmt.Errorf("operator '+': %w", err)
		}

		finalType := tc.applySubs(lhsType)
		switch finalType.(type) {
		case *types.IntType, *types.StringType, *types.BoolType, *types.ListType, *types.RecordType:
			return finalType, nil
		default:
			return nil, fmt.Errorf("operator '+' not defined for type %s", finalType)
		}

	case *ast.UnaryExpr:
		rhsType, err := tc.inferExpression(e.RHS)
		if err != nil {
			return nil, err
		}
		if err := tc.unify(&types.BoolType{}, rhsType); err != nil {
			//if err := tc.unify(rhsType, &BoolType{}); err != nil {
			return nil, fmt.Errorf("operator '!': %w", err)
		}
		return &types.BoolType{}, nil

	case *ast.CallExpr:
		calleeName, ok := e.Callee.(*ast.VarExpr)
		if !ok {
			return nil, fmt.Errorf("can only call named functions")
		}
		funcInfo, ok := tc.env.LookupFunc(calleeName.Name)
		if !ok {
			return nil, fmt.Errorf("call to undefined function '%s'", calleeName.Name)
		}
		if len(e.Arguments) != len(funcInfo.ParamTypes) {
			return nil, fmt.Errorf("function '%s' expects %d arguments, but got %d",
				calleeName.Name, len(funcInfo.ParamTypes), len(e.Arguments))
		}
		for i, arg := range e.Arguments {
			argType, err := tc.inferExpression(arg)
			if err != nil {
				return nil, err
			}
			if err := tc.unify(funcInfo.ParamTypes[i], argType); err != nil {
				//if err := tc.unify(argType, funcInfo.ParamTypes[i]); err != nil {
				return nil, fmt.Errorf("in call to '%s', argument %d: %w", calleeName.Name, i+1, err)
			}
		}
		return tc.applySubs(funcInfo.ReturnType), nil

	case *ast.IfExpr:
		condType, err := tc.inferExpression(e.Condition)
		if err != nil {
			return nil, err
		}
		if err := tc.unify(&types.BoolType{}, condType); err != nil {
			//if err := tc.unify(condType, &BoolType{}); err != nil {
			return nil, fmt.Errorf("if condition must be boolean, but got %s", condType)
		}

		thenEnv := tc.env.Clone()
		elseEnv := tc.env.Clone()
		originalEnv := tc.env

		tc.env = thenEnv
		thenType, err := tc.inferExpression(e.Then)
		if err != nil {
			return nil, err
		}
		tc.env = elseEnv
		elseType, err := tc.inferExpression(e.Else)
		if err != nil {
			return nil, err
		}
		tc.env = originalEnv

		if err := tc.unify(thenType, elseType); err != nil {
			return nil, fmt.Errorf("if branches have mismatched types: %w", err)
		}
		if err := tc.mergeAndValidateBranchUsage(thenEnv, elseEnv); err != nil {
			return nil, err
		}
		return tc.applySubs(thenType), nil

	case *ast.RecordInitExpr:
		recInfo, ok := tc.env.LookupRecord(e.RecordName)
		if !ok {
			return nil, fmt.Errorf("undefined record type '%s'", e.RecordName)
		}
		providedFields := make(map[string]bool)
		for _, field := range e.Fields {
			defFieldType, ok := recInfo.Fields[field.Name]
			if !ok {
				return nil, fmt.Errorf("record '%s' has no field '%s'", e.RecordName, field.Name)
			}
			valType, err := tc.inferExpression(field.Value)
			if err != nil {
				return nil, err
			}
			if err := tc.unify(defFieldType, valType); err != nil {
				//if err := tc.unify(valType, defFieldType); err != nil {
				return nil, fmt.Errorf("for field '%s' in record '%s': %w", field.Name, e.RecordName, err)
			}
			providedFields[field.Name] = true
		}
		if len(providedFields) != len(recInfo.Fields) {
			return nil, fmt.Errorf("missing fields in initialization of record '%s'", e.RecordName)
		}
		return &types.RecordType{Name: e.RecordName}, nil

	case *ast.FieldAccessExpr:
		recType, err := tc.inferExpression(e.Record)
		if err != nil {
			return nil, err
		}
		recTypeConcrete, ok := tc.applySubs(recType).(*types.RecordType)
		if !ok {
			return nil, fmt.Errorf("cannot access field '%s' on non-record type %s", e.Field, recType)
		}
		recInfo, _ := tc.env.LookupRecord(recTypeConcrete.Name)
		fieldType, ok := recInfo.Fields[e.Field]
		if !ok {
			return nil, fmt.Errorf("record '%s' has no field '%s'", recTypeConcrete.Name, e.Field)
		}
		return fieldType, nil

	case *ast.ListExpr:
		if len(e.Elements) == 0 {
			return tc.newTypeVariable(), nil
		}
		firstElemType, err := tc.inferExpression(e.Elements[0])
		if err != nil {
			return nil, err
		}
		for i := 1; i < len(e.Elements); i++ {
			elemType, err := tc.inferExpression(e.Elements[i])
			if err != nil {
				return nil, err
			}
			if err := tc.unify(firstElemType, elemType); err != nil {
				return nil, fmt.Errorf("list elements have mismatched types: %w", err)
			}
		}
		//fmt.Printf("env2: %p\n", tc.env)
		return &types.ListType{ElementType: tc.applySubs(firstElemType)}, nil
	}

	return nil, fmt.Errorf("unhandled expression type: %T", expr)
}

func (tc *TypeChecker) validateUsage(env *Environment) error {
	for name, vInfo := range env.vars {
		if vInfo.Usage == ast.UsageRelevant && vInfo.UsageCount == 0 {
			return fmt.Errorf("usage error: relevant variable '%s' was never used", name)
		}
		if vInfo.Usage == ast.UsageAffine && vInfo.UsageCount > 1 {
			return fmt.Errorf("usage error: affine variable '%s' used more than once", name)
		}
	}
	return nil
}

func (tc *TypeChecker) mergeAndValidateBranchUsage(thenEnv, elseEnv *Environment) error {
	for name, vInfo := range tc.env.vars {
		thenVInfo := thenEnv.vars[name]
		elseVInfo := elseEnv.vars[name]

		thenUsageDelta := thenVInfo.UsageCount - vInfo.UsageCount
		elseUsageDelta := elseVInfo.UsageCount - vInfo.UsageCount

		if vInfo.Usage == ast.UsageAffine {
			if (thenUsageDelta > 0 && elseUsageDelta == 0) || (elseUsageDelta > 0 && thenUsageDelta == 0) {
				return fmt.Errorf("usage error: affine variable '%s' must be used in both branches of an if/else expression, or neither", name)
			}
			vInfo.UsageCount += max(thenUsageDelta, elseUsageDelta)
		} else {
			vInfo.UsageCount += min(thenUsageDelta, elseUsageDelta)
		}

		//if vInfo.Usage == UsageRelevant {
		//	if thenUsageDelta > 0 && elseUsageDelta > 0 {
		//		vInfo.UsageCount += max(thenUsageDelta, elseUsageDelta)
		//	}
		//if vInfo.UsageCount == 0 && (thenUsageDelta == 0 || elseUsageDelta == 0) {
		//	return fmt.Errorf("usage error: relevant variable '%s' must be used outside the if/else expression, or in both branches", name)
		//}
		//}

		//vInfo.UsageCount += max(thenUsageDelta, elseUsageDelta)
		//vInfo.UsageCount += min(thenUsageDelta, elseUsageDelta)
	}
	return nil
}
