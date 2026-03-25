package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/franciscoleal/claude-eye/internal/hook"
	"github.com/franciscoleal/claude-eye/internal/ipc"
	"github.com/franciscoleal/claude-eye/internal/settings"
	"github.com/franciscoleal/claude-eye/internal/state"
	"github.com/franciscoleal/claude-eye/internal/transcript"
	"github.com/franciscoleal/claude-eye/internal/tui"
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

func runTUI(sockPath string) error {
	store := state.NewStore()
	events := make(chan struct{}, 100)

	notify := func() {
		select {
		case events <- struct{}{}:
		default:
		}
	}

	transcriptStops := make(map[string]func())

	srv, err := ipc.NewServer(sockPath, func(raw []byte) {
		// Messages are prefixed: "eventType\tjson"
		parts := splitFirst(raw, '\t')
		if len(parts) != 2 {
			return
		}
		eventType := string(parts[0])
		data := parts[1]

		event, err := hook.Parse(eventType, data)
		if err != nil || event == nil {
			return
		}

		switch e := event.(type) {
		case hook.SessionStartEvent:
			store.EnsureSession(e.SessionID)
			store.SetSessionEnded(e.SessionID, false)
			store.SetTranscriptPath(e.SessionID, e.TranscriptPath)

			// Stop existing poller for this session if any
			if stop, ok := transcriptStops[e.SessionID]; ok {
				stop()
			}
			sessionID := e.SessionID // capture for closure
			poller := transcript.NewPoller(e.TranscriptPath)
			transcriptStops[e.SessionID] = poller.Start(5*time.Second, func(u transcript.Usage) {
				store.UpdateTokens(sessionID, u.Input, u.Output, u.CacheRead, u.CacheCreation)
				notify()
			})

		case hook.SessionEndEvent:
			store.SetSessionEnded(e.SessionID, true)

		case hook.ToolUseEvent:
			switch e.ToolName {
			case "Read":
				totalLines := countLinesCached(e.FilePath)
				store.AddRead(e.SessionID, e.FilePath, e.Offset, e.Limit, totalLines)
			case "Edit":
				store.AddEdit(e.SessionID, e.FilePath, e.OldString, e.NewString)
			case "Write":
				store.AddWrite(e.SessionID, e.FilePath, e.Content)
			}
		}
		notify()
	})
	if err != nil {
		return fmt.Errorf("start socket server: %w", err)
	}
	defer srv.Close()
	go srv.Listen()

	m := tui.NewModel(store, events)
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err = p.Run()

	for _, stop := range transcriptStops {
		stop()
	}
	return err
}

func splitFirst(data []byte, sep byte) [][]byte {
	for i, b := range data {
		if b == sep {
			return [][]byte{data[:i], data[i+1:]}
		}
	}
	return [][]byte{data}
}

var lineCountCache = make(map[string]lineCountEntry)

type lineCountEntry struct {
	mtime time.Time
	count int
}

func countLinesCached(path string) int {
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	if entry, ok := lineCountCache[path]; ok && entry.mtime.Equal(info.ModTime()) {
		return entry.count
	}
	count := countLines(path)
	lineCountCache[path] = lineCountEntry{mtime: info.ModTime(), count: count}
	return count
}

func countLines(path string) int {
	f, err := os.Open(path)
	if err != nil {
		return 0
	}
	defer f.Close()

	count := 0
	buf := make([]byte, 32*1024)
	for {
		n, err := f.Read(buf)
		for i := 0; i < n; i++ {
			if buf[i] == '\n' {
				count++
			}
		}
		if err != nil {
			break
		}
	}
	if count == 0 {
		fi, err := os.Stat(path)
		if err == nil && fi.Size() > 0 {
			count = 1
		}
	}
	return count
}

func main() {
	// TUI mode: no subcommand, or just flags (e.g. --socket)
	if len(os.Args) < 2 || strings.HasPrefix(os.Args[1], "--") {
		sockPath := socketPath(os.Args[1:])
		if err := runTUI(sockPath); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		return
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
