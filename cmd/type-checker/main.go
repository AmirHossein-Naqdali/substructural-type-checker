package main

import (
	"TypeSystem/internal/analysis"
	"TypeSystem/internal/frontend/lexer"
	"TypeSystem/internal/frontend/parser"
	"fmt"
)

func main() {
	sourceCode := `
		record Point { x: int, y: int }
		fun add_points(relevant p1: Point, relevant p2: Point) = Point { 
																		x = p1.x + p2.x, 
																		y = p1.y + p2.y 
																		}
		affine start = Point { x = 10, y = 20 }
		affine end = Point { x = 5, y = 5 }
		relevant final_point = add_points(start, end)
		final_point.x + final_point.y
		`

	//fmt.Println("--- Parsing and Type Checking Demo ---")
	//fmt.Printf("Source Code:\n%s\n", sourceCode)

	l := lexer.NewLexer(sourceCode)

	p := parser.NewParser(l)
	program := p.ParseProgram()
	if len(p.Errors()) > 0 {
		fmt.Println("❌ Parser errors encountered:")
		for _, msg := range p.Errors() {
			fmt.Println("\t" + msg)
		}
		return
	}
	fmt.Println("✅ Parser completed successfully.")

	checker := analysis.NewTypeChecker()
	err := checker.Check(program)
	if err != nil {
		fmt.Printf("❌ Type Checker failed: %v\n", err)
		return
	}
	fmt.Println("✅ Type Checker completed successfully. Program is valid!")
}
