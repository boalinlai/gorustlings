// Command gorustlings is a small, rustlings-inspired exercise runner for
// learning Go. Each exercise under exercises/ is a Go package with a
// failing test and a "// I AM NOT DONE" marker; this tool walks through
// them in order, checking your work.
package main

import (
	"fmt"
	"os"
)

func usage() {
	fmt.Println(`gorustlings - practice Go exercises, rustlings-style

Usage:
  go run . run              Check exercises in order, stop at the first one
                             that needs work (default if no command given)
  go run . watch             Same as run, but automatically re-checks
                             whenever you save a file
  go run . list               Show every exercise and its status
  go run . hint <name>        Show a hint for one exercise
  go run . solution <name>    Show a reference solution for one exercise`)
}

func main() {
	args := os.Args[1:]
	cmd := "run"
	if len(args) > 0 {
		cmd = args[0]
	}

	switch cmd {
	case "run", "verify":
		if runAll() != resultDone {
			os.Exit(1)
		}
	case "watch":
		watch()
	case "list":
		list()
	case "hint":
		if len(args) < 2 {
			fmt.Println("usage: go run . hint <exercise-name>")
			os.Exit(1)
		}
		hint(args[1])
	case "solution":
		if len(args) < 2 {
			fmt.Println("usage: go run . solution <exercise-name>")
			os.Exit(1)
		}
		solution(args[1])
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Printf("unknown command %q\n\n", cmd)
		usage()
		os.Exit(1)
	}
}
