# lox

A Go implementation of the Lox programming language from
[*Crafting Interpreters*](https://craftinginterpreters.com/) by Robert Nystrom.

The book implements Lox twice — first as a tree-walking interpreter in Java
(`jlox`), then as a bytecode VM in C (`clox`). This repo translates that work
into idiomatic Go.

## Project layout

```
.
├── cmd/lox/        # CLI entry point: REPL + script runner
├── lox/            # Public library package (scanner, parser, interpreter, ...)
├── go.mod
├── Makefile
└── README.md
```

## Quick start

```sh
# Build the binary into ./bin/lox
make build

# Start the REPL
make run

# Run a script
make run ARGS=path/to/script.lox

# Run tests
make test
```

## Module

`github.com/huiyu/lox`

The `lox` package is importable so the language pipeline can be reused
outside the CLI (tests, embedded use, alternate frontends).

## Exit codes

Following the conventions used in the book:

| Code | Meaning            |
|------|--------------------|
| 0    | Success            |
| 64   | Usage error        |
| 65   | Syntax/parse error |
| 70   | Runtime error      |
