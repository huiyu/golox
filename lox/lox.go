// Package lox implements the Lox programming language from
// "Crafting Interpreters" by Robert Nystrom, translated to Go.
package lox

import (
	"bufio"
	"fmt"
	"os"
)

// SyntaxError is returned for lexical or parse errors. Exit code 65.
type SyntaxError struct {
	Line    int
	Where   string
	Message string
}

func (e *SyntaxError) Error() string {
	return fmt.Sprintf("[line %d] Error%s: %s", e.Line, e.Where, e.Message)
}

// RuntimeError is returned for errors during evaluation. Exit code 70.
type RuntimeError struct {
	Line    int
	Message string
}

func (e *RuntimeError) Error() string {
	return fmt.Sprintf("%s\n[line %d]", e.Message, e.Line)
}

// RunFile executes the Lox source contained in the file at path.
func RunFile(path string) error {
	src, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return Run(string(src))
}

// RunPrompt starts an interactive REPL reading from stdin.
func RunPrompt() error {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			fmt.Println()
			return scanner.Err()
		}
		// REPL tolerates errors — print and keep looping.
		if err := Run(scanner.Text()); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}
}

// Run executes a single chunk of Lox source.
// TODO: wire up Scanner -> Parser -> Interpreter as chapters progress.
func Run(source string) error {
	_ = source
	return nil
}
