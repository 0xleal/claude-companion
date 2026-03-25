package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/franciscoleal/claude-eye/internal/hook"
	"github.com/franciscoleal/claude-eye/internal/ipc"
	"github.com/franciscoleal/claude-eye/internal/settings"
)

const defaultSocketPath = "~/.claude-eye/sock"

func expandHome(path string) string {
	if len(path) > 1 && path[:2] == "~/" {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, path[2:])
	}
	return path
}

func socketPath(args []string) string {
	for i, arg := range args {
		if arg == "--socket" && i+1 < len(args) {
			return args[i+1]
		}
	}
	return expandHome(defaultSocketPath)
}

func runHook(eventType string, args []string) {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		os.Exit(1)
	}

	event, err := hook.Parse(eventType, data)
	if err != nil || event == nil {
		os.Exit(0) // ignored tool or parse error — exit silently
	}

	sock := socketPath(args)
	if err := ipc.Send(sock, eventType, data); err != nil {
		os.Exit(0) // TUI not running — exit silently
	}
}

func settingsPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".claude", "settings.json")
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("TUI mode — not yet implemented")
		os.Exit(0)
	}

	switch os.Args[1] {
	case "hook":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: claude-eye hook <session-start|tool-use|session-end>")
			os.Exit(1)
		}
		runHook(os.Args[2], os.Args[3:])

	case "setup":
		sock := ""
		for i, arg := range os.Args[2:] {
			if arg == "--socket" && i+1 < len(os.Args[2:]) {
				sock = os.Args[2:][i+1]
			}
		}
		if err := settings.Setup(settingsPath(), sock); err != nil {
			fmt.Fprintf(os.Stderr, "setup failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("claude-eye hooks installed in ~/.claude/settings.json")

	case "teardown":
		if err := settings.Teardown(settingsPath()); err != nil {
			fmt.Fprintf(os.Stderr, "teardown failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("claude-eye hooks removed from ~/.claude/settings.json")

	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		os.Exit(1)
	}
}
