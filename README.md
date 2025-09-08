# A Substructural Type System and Language Implementation

## Introduction

This document presents the implementation of a statically-typed programming language featuring a substructural type
system. The toolchain, developed entirely in Go, includes a complete compilation front-end, comprising a parser and an
advanced type checker that performs Hindley-Milner-based type inference alongside static usage analysis.

The principal objective of this language is to explore a type system designed to formally manage variable lifecycles. By
enforcing strict usage rules at compile time, which is facilitated through a type system that leverages affine and
relevant qualifiers, the system is engineered to prevent entire classes of common software defects associated with
resource management, such as the improper duplication or omission of critical variables.

## Core Language Features

The language design incorporates several modern programming language features to provide a robust and expressive
development experience.

* **Static Typing with Inference**: The language employs a strong, static type system to ensure type safety prior to
  execution. To maintain syntactic clarity, it utilizes type inference for variable declarations and function return
  values, thereby reducing the need for explicit type annotations.
* **Expression-Oriented Design**: A majority of constructs within the language are expressions that evaluate to a value.
  For instance, conditional `if` constructs are not merely control flow statements but are expressions that can be used
  in assignments, such as `x = if condition then 10 else 20`.
* **Substructural Type System**: The central feature of the language is its substructural type system, which enforces
  compile-time constraints on the number of times a variable may be used. This is achieved through two primary usage
  qualifiers:
    * **`affine`**: This qualifier enforces that a variable is utilized **at most once**. This is particularly suitable
      for managing unique, non-duplicable resources, such as single-use authorization tokens, where duplication would be
      erroneous.
    * **`relevant`**: This qualifier ensures that a variable is utilized **at least once**, thereby preventing logical
      errors that may arise from inadvertently unused variables. This is especially valuable during large-scale
      refactoring, as it ensures that function parameters or configuration values are not silently dropped, which could
      otherwise lead to subtle and hard-to-diagnose bugs.
* **Data Structures**: The type system supports primitive types (`int`, `string`, `boolean`), user-defined `record`
  types for structured data, and parametrically polymorphic `list` types.
* **Hoisting**: Function and record definitions are subject to hoisting, which permits their invocation prior to their
  textual declaration, allowing for a more flexible code organization.

## Formal Syntax and Grammar

The language's grammar is formally delineated below.

```
// A program is defined as a sequence of statements.
prog ::= stmt*

// Statements encompass definitions and expressions.
stmt ::= var_type x = expr
       | fun f(var_type x1: type, ...) = expr
       | record R { field1: type, ... }
       | expr

// Expressions represent constructs that evaluate to a value.
expr ::= x                               // Variable
       | n                               // Integer literal
       | s                               // String literal
       | b                               // Boolean literal
       | f(expr1, expr2, ...)            // Function call
       | expr1 + expr2                   // Binary operation
       | !expr                           // Unary operation
       | if expr then expr else expr     // Conditional expression
       | R { field1 = expr1, ... }       // Record initialization
       | expr.field                      // Field access
       | [expr1, expr2, ...]             // List literal

// Type grammar.
type ::= int
       | string 
       | boolean 
       | R 
       | list<type>

// Substructural type qualifiers.
var_type ::= affine 
           | relevant
```

## Project Architecture

The project adheres to standard Go application layout conventions to promote modularity and a clear separation of
concerns between distinct logical components.

```
TypeSystem/
├── go.mod
├── README.md
├── cmd/
│   └── typesystem/
│       └── main.go             # Main application entry point
└── internal/
    ├── analysis/
    │   ├── checker.go          # Type checker and usage analysis engine
    │   ├── checker_test.go     # Automated test suite
    │   └── environment.go      # Lexical scope and symbol management
    ├── ast/
    │   └── ast.go              # Abstract Syntax Tree (AST) node definitions
    ├── types/
    │   └── types.go            # Language type definitions
    └── frontend/
        ├── lexer/
        │   └── lexer.go        # Lexical analyzer
        └── parser/
            └── parser.go       # Syntax analyzer (Parser)
            └── json-parser.go  # JSON to AST converter
```

* **`cmd/`**: Houses the main application entry points for the project's compiled binaries.
* **`internal/`**: Encapsulates the core logic of the language toolchain. Its contents are internal to the project,
  preventing external dependencies on implementation details.
    * **`frontend/`**: Responsible for the initial stages of compilation, including the lexical and syntactical analysis
      required to transform raw source code into a structured representation.
    * **`ast/`**: Provides the structural definitions for the Abstract Syntax Tree, which is the hierarchical, in-memory
      representation of the code.
    * **`types/`**: Defines the language's formal type system, defining the interfaces and structures that represent
      types like `int` and `list<T>`.
    * **`types/`**: Defines the language's formal type system, defining the interfaces and structures, such as `IntType`
      and `ListType`.
    * **`analysis/`**: Forms the semantic core of the toolchain. The `checker` implements the type inference and
      validation rules, while the `environment` provides the necessary mechanisms for managing lexical scope and symbol
      tables.

## Build and Verification Procedures

The project utilizes Go modules for dependency management and testing.

### System Prerequisites

* Go version 1.21 or subsequent release.

### Automated Test Suite Execution

Execution of the comprehensive test suite is the primary method for verifying the correctness of the type checker. The
suite is structured to validate distinct categories of language rules, including correct type inference, detection of
type mismatches, and rigorous enforcement of both `affine` and `relevant` usage constraints across various control flow
paths, such as conditional branches. This is initiated by running the following command from the project's root
directory:

```bash
go test ./...
```

This command recursively discovers and executes all test files, providing a formal report of the results.

### Executable Compilation

The main binary can be compiled from the project root by executing the following command:

```Bash
go build -o typesystem ./cmd/typesystem/main.go
```

The demonstration program can then be invoked via `./typesystem`.

_This document was last updated on September 8, 2025._