package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/franciscoleal/claude-eye/internal/hook"
	"github.com/franciscoleal/claude-eye/internal/ipc"
	"github.com/franciscoleal/claude-eye/internal/state"
	"github.com/franciscoleal/claude-eye/internal/transcript"
)

func TestEndToEnd(t *testing.T) {
	tmpDir := t.TempDir()
	sockPath := filepath.Join(tmpDir, "test.sock")

	// Create a test file to read
	testFile := filepath.Join(tmpDir, "test.go")
	os.WriteFile(testFile, []byte("line1\nline2\nline3\nline4\nline5\n"), 0644)

	// Create a transcript file
	transcriptFile := filepath.Join(tmpDir, "transcript.jsonl")
	os.WriteFile(transcriptFile, []byte(
		`{"type":"assistant","message":{"usage":{"input_tokens":500,"output_tokens":100,"cache_read_input_tokens":200,"cache_creation_input_tokens":50}}}`+"\n",
	), 0644)

	store := state.NewStore()
	done := make(chan struct{}, 10)

	srv, err := ipc.NewServer(sockPath, func(raw []byte) {
		parts := bytes.SplitN(raw, []byte("\t"), 2)
		if len(parts) != 2 {
			return
		}
		eventType := string(parts[0])
		data := parts[1]

		event, _ := hook.Parse(eventType, data)
		if event == nil {
			return
		}

		switch e := event.(type) {
		case hook.SessionStartEvent:
			store.EnsureSession(e.SessionID)
		case hook.ToolUseEvent:
			if e.ToolName == "Read" {
				store.AddRead(e.SessionID, e.FilePath, e.Offset, e.Limit, 5)
			}
		}
		select {
		case done <- struct{}{}:
		default:
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	go srv.Listen()
	time.Sleep(50 * time.Millisecond)

	// Simulate SessionStart
	startJSON := []byte(`{"session_id":"test123","transcript_path":"` + transcriptFile + `","cwd":"` + tmpDir + `"}`)
	ipc.Send(sockPath, "session-start", startJSON)
	<-done

	// Simulate Read tool use
	readJSON := []byte(`{"tool_name":"Read","tool_input":{"file_path":"` + testFile + `","offset":0,"limit":3},"session_id":"test123","transcript_path":"` + transcriptFile + `"}`)
	ipc.Send(sockPath, "tool-use", readJSON)
	<-done

	// Verify state
	if store.SessionID() != "test123" {
		t.Fatalf("expected session test123, got %s", store.SessionID())
	}

	files := store.FilesRead()
	if len(files) != 1 {
		t.Fatalf("expected 1 file read, got %d", len(files))
	}
	if files[0].TotalLines != 5 {
		t.Fatalf("expected 5 total lines, got %d", files[0].TotalLines)
	}

	// Test transcript polling
	poller := transcript.NewPoller(transcriptFile)
	usage, err := poller.Poll()
	if err != nil {
		t.Fatal(err)
	}
	if usage.Input != 500 {
		t.Fatalf("expected 500 input tokens, got %d", usage.Input)
	}
	if usage.Output != 100 {
		t.Fatalf("expected 100 output tokens, got %d", usage.Output)
	}
}

func TestEndToEnd_SessionEnd(t *testing.T) {
	tmpDir := t.TempDir()
	sockPath := filepath.Join(tmpDir, "test.sock")

	store := state.NewStore()
	done := make(chan struct{}, 10)

	srv, err := ipc.NewServer(sockPath, func(raw []byte) {
		parts := bytes.SplitN(raw, []byte("\t"), 2)
		if len(parts) != 2 {
			return
		}
		eventType := string(parts[0])
		data := parts[1]

		event, _ := hook.Parse(eventType, data)
		if event == nil {
			return
		}

		switch e := event.(type) {
		case hook.SessionEndEvent:
			store.SetSessionEnded(e.SessionID, true)
		}
		select {
		case done <- struct{}{}:
		default:
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	go srv.Listen()
	time.Sleep(50 * time.Millisecond)

	endJSON := []byte(`{"session_id":"test123","transcript_path":"/tmp/t.jsonl"}`)
	ipc.Send(sockPath, "session-end", endJSON)
	<-done

	if !store.SessionEnded() {
		t.Fatal("expected session to be marked as ended")
	}
}
