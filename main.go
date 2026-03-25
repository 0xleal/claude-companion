package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("claude-eye: waiting mode (TUI) - not yet implemented")
		os.Exit(0)
	}

	switch os.Args[1] {
	case "hook":
		fmt.Println("hook handler - not yet implemented")
	case "setup":
		fmt.Println("setup - not yet implemented")
	case "teardown":
		fmt.Println("teardown - not yet implemented")
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		os.Exit(1)
	}
}
