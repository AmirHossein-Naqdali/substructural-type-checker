package analysis

import (
	"TypeSystem/internal/frontend/lexer"
	"TypeSystem/internal/frontend/parser"
	"strings"
	"testing"
)

func TestTypeChecker(t *testing.T) {
	testCases := []struct {
		name          string
		input         string
		expectSuccess bool
		expectedError string
	}{
		// --- 1. Valid Programs ---
		{
			name: "Valid: Records and Function Calls",
			input: `
					record Point { x: int, y: int }
					fun add(relevant a: int, relevant b: int) = a + b
					affine p = Point { x = 1, y = add(2, 3) }
					affine result = p.x
			`,
			expectSuccess: true,
		},
		{
			name: "Valid: List Type Inference",
			input: `
					affine empty_list = []
					affine int_list = empty_list + [1]
					affine final_list = int_list + [2]
			`,
			expectSuccess: true,
		},
		{
			name: "Valid: If Expression with Variables",
			input: `
					affine cond = true
					affine result = if cond then 10 else 20
			`,
			expectSuccess: true,
		},
		{
			name: "Valid: Unary Expression",
			input: `
					relevant y = true
					affine x = !y
			`,
			expectSuccess: true,
		},
		{
			name: "Valid: Boolean Addition (OR)",
			input: `
        			affine x = true
					affine y = false
        			affine z = x + y
    		`,
			expectSuccess: true,
		},
		{
			name: "Valid: Record Addition",
			input: `
					record Vec { i: int, j: string }
					affine v1 = Vec { i = 1, j = "2" }
					affine v2 = Vec { i = 10, j = "20" }
					affine v3 = v1 + v2
    		`,
			expectSuccess: true,
		},
		{
			name: "Valid: Function with No Parameters",
			input: `
        			fun get_answer() = 42
        			affine result = get_answer()
    		`,
			expectSuccess: true,
		},
		{
			name: "Valid: Recursive Function (Factorial)",
			input: `
					fun factorial(relevant n: int) = 
						if true then 
							n
						else
							n + factorial(n + 1)
					affine result = factorial(5)
    		`,
			expectSuccess: true,
		},
		{
			name: "Valid: Nested Records and Field Access",
			input: `
					record Line { start: Point, end: Point }
					record Point { x: int, y: int }	
					affine p1 = Point { x = 0, y = 0 }
					affine p2 = Point { y = 10, x = 10 }
					affine my_line = Line { start = p1, end = p2 }
					affine start_x = my_line.start.x 
    		`,
			expectSuccess: true,
		},
		{
			name: "Valid: Empty Record Definition and Initialization",
			input: `
					record Empty {}
					affine e = Empty {}
    		`,
			expectSuccess: true,
		},
		{
			name: "Valid: Complex Nesting, Shadowing, and Usage",
			input: `
					record Player { name: string, level: int, is_active: boolean }
					relevant global_mod = 10
					fun process_player(relevant p: Player, affine extra_bonus: int) =
						if p.is_active then
							if !false then
								p.level + 10 + p.level + extra_bonus
							else
								p.level + 5 + p.level + extra_bonus
						else
							50 + extra_bonus
	
					affine main_player = Player { name = "Zelda", level = 60, is_active = true }
					relevant score = process_player(main_player, 100)
					if true + false then
						score + global_mod
					else
						score
					global_mod
			`,
			expectSuccess: true,
		},

		// --- 2. Affine and Relevant Usage ---
		{
			name: "Error: Affine Variable Used Twice",
			input: `
					affine x = 10
					affine y = x + x
			`,
			expectSuccess: false,
			expectedError: "affine variable 'x' used more than once",
		},
		{
			name: "Error: Affine Parameter Used Twice",
			input: `
					fun double(affine p: int) = p + p
			`,
			expectSuccess: false,
			expectedError: "affine variable 'p' used more than once",
		},
		{
			name: "Error: Affine Record Used Twice via Field Access",
			input: `
					record Point { x: int, y: int }
					affine p = Point { x = 1, y = 2 }
					affine x = p.x
					affine y = p.y
			`,
			expectSuccess: false,
			expectedError: "affine variable 'p' used more than once",
		},
		{
			name: "Error: Relevant Variable Never Used",
			input: `
					relevant x = 10
			`,
			expectSuccess: false,
			expectedError: "relevant variable 'x' was never used",
		},
		{
			name: "Error: Relevant Parameter Never Used",
			input: `
					fun ignore(relevant p: int) = 10
			`,
			expectSuccess: false,
			expectedError: "relevant variable 'p' was never used",
		},

		// --- 3. Type Mismatch ---
		{
			name: "Error: Binary Expression Type Mismatch",
			input: `
					affine x = 10 + "hello"
			`,
			expectSuccess: false,
			expectedError: "type mismatch: expected int but got string",
		},
		{
			name: "Error: Unary Expression Type Mismatch",
			input: `
					affine x = ! 3
			`,
			expectSuccess: false,
			expectedError: "type mismatch: expected boolean but got int",
		},
		{
			name: "Error: If Condition Not Boolean",
			input: `
					affine x = if 1 then 10 else 20
			`,
			expectSuccess: false,
			expectedError: "if condition must be boolean, but got int",
		},
		{
			name: "Error: If Branches Mismatched Types",
			input: `
					affine x = if true then 10 else "hello"
			`,
			expectSuccess: false,
			expectedError: "if branches have mismatched types",
		},
		{
			name: "Error: Incorrect Function Argument Type",
			input: `
					fun requires_int(relevant p: int) = p
					affine x = requires_int("hello")
			`,
			expectSuccess: false,
			expectedError: "argument 1: type mismatch: expected int but got string",
		},
		{
			name: "Error: Record Field Type Mismatch",
			input: `
					record Point { x: int, y: int }
					affine p = Point { x = 1, y = "wrong" }
			`,
			expectSuccess: false,
			expectedError: "type mismatch: expected int but got string",
		},
		{
			name: "List Element Type Mismatch",
			input: `
					affine x = [1, "two", 3]
			`,
			expectSuccess: false,
			expectedError: "type mismatch: expected int but got string",
		},
		{
			name: "Error: Invalid Record Addition",
			input: `
					record Point { x: int }
					record Line { start: int }
					affine p = Point { x = 1 }
					affine l = Line { start = 1 }
					affine result = p + l
			`,
			expectSuccess: false,
			expectedError: "type mismatch: expected Point but got Line",
		},

		// --- 4. Definition and Scope ---
		{
			name: "Error: Undefined Variable",
			input: `
					affine x = y
			`,
			expectSuccess: false,
			expectedError: "undefined variable 'y'",
		},
		{
			name: "Error: Accessing Field on Non-Record",
			input: `
					affine x = 10
					affine y = x.field
			`,
			expectSuccess: false,
			expectedError: "cannot access field 'field' on non-record type int",
		},
		{
			name: "Error: Global Variable Usage in a Function",
			input: `
					relevant x = 3
					fun a (affine a: int, affine b: boolean) = x
			`,
			expectSuccess: false,
			expectedError: "undefined variable 'x'",
		},
		{
			name: "Valid: Hoisting",
			input: `
					affine result = calculate_area(Point { x = 10, y = 5 })
					record Point { x: int, y: int }
					fun calculate_area(relevant p: Point) = p.x + p.y
			`,
			expectSuccess: true,
		},
		{
			name: "Error: Variable Redeclaration in Same Scope",
			input: `
					affine x = 10
					affine x = 20
			`,
			expectSuccess: false,
			expectedError: "variable 'x' already declared",
		},
		{
			name: "Error: Function Redeclaration",
			input: `
					fun my_fun() = 1
					fun my_fun() = 2
			`,
			expectSuccess: false,
			expectedError: "function 'my_fun' already declared",
		},
		{
			name: "Error: Record with Undefined Field Type",
			input: `
					record L { start: abc, end: efg }
					record Point { x: int, y: int }
			`,
			expectSuccess: false,
			expectedError: "undefined type 'abc' used in definition of 'L'",
		},
		{
			name: "Error: Function with Duplicate Parameters",
			input: `
					fun a (affine b: int, affine b: boolean) = 2
			`,
			expectSuccess: false,
			expectedError: "variable 'b' already declared",
		},
		{
			name: "Valid: Duplicate Variables in Different scopes",
			input: `
					fun a (affine a: int, affine b: boolean) = 2
			`,
			expectSuccess: true,
		},

		// --- 5. If-Then-Else Usage Rules ---
		{
			name: "Valid: Affine Used in Both Branches",
			input: `
					affine x = 10
					affine cond = true
					affine y = if cond then x + 1 else x + 2
			`,
			expectSuccess: true,
		},
		{
			name: "Error: Affine Used in Then but Not Else",
			input: `
					affine x = 10
					affine cond = true
					affine y = if cond then x + 1 else 2
			`,
			expectSuccess: false,
			expectedError: "affine variable 'x' must be used in both branches of an if/else expression, or neither",
		},
		{
			name: "Error: Affine Used Outside and Inside If",
			input: `
					affine x = 10
					affine cond = true
					affine y = x
					affine z = if cond then y + 1 else y + 2
					affine a = y
			`,
			expectSuccess: false,
			expectedError: "affine variable 'y' used more than once",
		},
		{
			name: "Valid: Relevant Used in Both Branches Only",
			input: `
					relevant x = 10
					affine cond = true
					affine y = if cond then x + 1 else x + 2
			`,
			expectSuccess: true,
		},
		{
			name: "Valid: Relevant Used Outside Only",
			input: `
					relevant x = 10
					affine cond = true
					affine y = if cond then 1 else 2
					affine z = x
			`,
			expectSuccess: true,
		},
		{
			name: "Error: Relevant Used in Then but Not Else",
			input: `
					relevant x = 10
					affine cond = true
					affine y = if cond then x + 1 else 2
			`,
			expectSuccess: false,
			expectedError: "relevant variable 'x' was never used",
		},
		{
			name: "Error: If-Else with Different Branch Types",
			input: `
					affine result = if true then 100 else "not a number"
			`,
			expectSuccess: false,
			expectedError: "if branches have mismatched types",
		},
	}

	for i, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			l := lexer.NewLexer(tc.input)
			p := parser.NewParser(l)
			program := p.ParseProgram()
			if len(p.Errors()) > 0 {
				t.Fatalf("%d: Parser failed with errors: %v", i+1, p.Errors())
			}

			checker := NewTypeChecker()
			err := checker.Check(program)

			if tc.expectSuccess {
				if err != nil {
					t.Errorf("%d: Expected successful check, but got error: %v", i+1, err)
				}
			} else {
				if err == nil {
					t.Errorf("%d: Expected an error, but check succeeded", i+1)
				} else if !strings.Contains(err.Error(), tc.expectedError) {
					t.Errorf("%d: Expected error to contain '%s', but got: %v", i+1, tc.expectedError, err)
				}
			}
		})
	}
}
