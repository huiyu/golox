// Command golox is the entry point for the Lox interpreter.
//
// Usage:
//
//	golox            // start the REPL
//	golox <script>   // execute a Lox source file
package main

import (
	"fmt"
	"os"

	"github.com/huiyu/golox/lox"
)

func main() {
	args := os.Args[1:]
	switch {
	case len(args) > 1:
		fmt.Fprintln(os.Stderr, "Usage: golox [script]")
		os.Exit(64)
	case len(args) == 1:
		if err := lox.RunFile(args[0]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(exitCode(err))
		}
	default:
		if err := lox.RunPrompt(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(exitCode(err))
		}
	}
}

func exitCode(err error) int {
	switch err.(type) {
	case *lox.SyntaxError:
		return 65
	case *lox.RuntimeError:
		return 70
	default:
		return 1
	}
}
