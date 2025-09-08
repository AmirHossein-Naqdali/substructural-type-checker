# A Substructural Type System and Language Implementation

## Introduction

This document outlines the implementation of a novel, statically-typed programming language featuring a substructural type system. The project was conceived as an exploration into solving modern software engineering challenges, such as resource safety and concurrency, at the language level rather than relying solely on runtime checks or developer discipline. The accompanying toolchain, developed entirely in Go, constitutes a complete compilation front-end, which includes a lexer, a parser, and an advanced type checker that performs Hindley-Milner-based type inference alongside static usage analysis.

The language's primary contribution is its capacity for compile-time resource management, which is facilitated through a type system that leverages `affine` and `relevant` qualifiers to enforce strict constraints on variable usage. This approach aims to eliminate entire classes of common programming errors before a program is ever executed.

## Core Language Features

The language design incorporates several modern programming language features to provide a robust and expressive development experience.

Its foundation is a **strong, static type system** that employs type inference for variable declarations and function return values. This design choice maintains syntactic clarity and expressiveness without sacrificing the safety and performance benefits of static typing. The language is also predominantly **expression-oriented**; unlike statement-oriented languages, where `if` is a control flow construct, in this language, `if` is an expression that must evaluate to a value. This allows for more concise and functional-style code, such as `affine result = if condition then value_a else value_b`.

The cornerstone of the implementation is its **substructural type system**, which provides compile-time guarantees regarding the lifecycle of variables. This is achieved through two primary usage qualifiers:

* **`affine`**: This qualifier enforces that a variable is utilized **at most once**. This is particularly suitable for managing unique, non-duplicable resources. For instance, a variable representing a one-time authorization token could be marked `affine` to guarantee at compile time that it cannot be spent twice.

* **`relevant`**: This qualifier ensures that a variable is utilized **at least once**, thereby preventing logical errors that may arise from inadvertently unused variables. This is especially valuable during large-scale refactoring, as it ensures that function parameters or configuration values are not silently dropped, which could otherwise lead to subtle and hard-to-diagnose bugs.

The type system is further composed of primitive types (`int`, `string`, `boolean`), user-defined nominal `record` types, and parametrically polymorphic `list` types. Furthermore, functions are first-class citizens within the language and are subject to hoisting, which permits their invocation prior to their textual declaration, allowing for a more flexible code organization.

## Formal Syntax and Grammar

The language's grammar is formally delineated below. It is designed for simplicity and readability, drawing inspiration from functional programming paradigms.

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
type ::= int | string | boolean | R | list<type>

// Substructural type qualifiers.
var_type ::= affine | relevant
```


## Project Architecture

The project adheres to standard Go application layout conventions to promote modularity and a clear separation of concerns between distinct logical components.

```
TypeSystem/
├── go.mod
├── README.md
├── cmd/
│   └── typesystem/
│       └── main.go         # Main application entry point
└── internal/
├── analysis/
│   ├── checker.go      # Type checker and usage analysis engine
│   ├── checker_test.go # Automated test suite
│   └── environment.go  # Lexical scope and symbol management
├── ast/
│   └── ast.go          # Abstract Syntax Tree (AST) node definitions
├── types/
│   └── types.go        # Language type definitions
└── frontend/
├── lexer/
│   └── lexer.go    # Lexical analyzer
└── parser/
└── parser.go   # Syntax analyzer (Parser)
```


* The **`cmd/`** directory houses the main application entry points for the project's compiled binaries.
* The **`internal/`** directory encapsulates the core logic of the language toolchain. Its contents are internal to the project, preventing external dependencies on implementation details.
    * The **`frontend/`** package is responsible for the initial stages of compilation, including the lexical and syntactical analysis required to transform raw source code into a structured representation.
    * The **`ast/`** package provides the structural definitions for the Abstract Syntax Tree, which is the hierarchical, in-memory representation of the code.
    * The **`types/`** package delineates the language's formal type system, defining the interfaces and structures that represent types like `int` and `list<T>`.
    * The **`analysis/`** package forms the semantic core of the toolchain, containing the logic that understands the *meaning* of the code. The `checker` implements the type inference and validation rules, while the `environment` provides the necessary mechanisms for managing lexical scope and symbol tables.

## Build and Verification Procedures

The project utilizes Go modules for dependency management and testing.

### System Prerequisites

* Go version 1.18 or subsequent release.

### Automated Test Suite Execution

Execution of the comprehensive test suite is the primary method for verifying the correctness of the type checker. The suite is structured to validate distinct categories of language rules, including correct type inference, detection of type mismatches, and rigorous enforcement of both `affine` and `relevant` usage constraints across various control flow paths, such as conditional branches. This is initiated by running the following command from the project's root directory:

```bash
go test ./...
```

This command recursively discovers and executes all test files, providing a formal report of the results.

### Executable Compilation
The main binary can be compiled from the project root by executing the following command:

```Bash
go build -o typesystem ./cmd/typesystem/main.go
```

This procedure generates a native executable named `typesystem`, where the `-o` flag specifies the output filename. The demonstration program can then be invoked via `./typesystem`.

## Future Development Trajectory

This project establishes a robust foundation for a comprehensive language implementation. Subsequent development phases may include several key enhancements to expand its capabilities and usability.

The immediate objective is the implementation of a tree-walking interpreter to provide the language with an executable runtime. This is the most direct path to enabling rapid prototyping and immediate feedback on the language's behavior without the complexity of a full compilation backend.

Following the introduction of an interpreter, the core language could be expanded to include a broader set of operators, additional control flow statements such as `while` loops, and a foundational standard library featuring input/output functions. Further advancements to the type system could introduce support for user-defined generic functions, which would represent a significant leap in the language's abstraction capabilities by allowing developers to write highly reusable, type-safe code. Finally, long-term improvements to the development ecosystem could involve enhancing diagnostic error messages with precise line and column numbers and creating a Read-Eval-Print Loop (REPL) for interactive programming and exploration.

_This document was last updated on September 8, 2025._