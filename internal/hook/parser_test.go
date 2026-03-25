package hook

import (
	"testing"
)

func TestParseSessionStart(t *testing.T) {
	input := `{"session_id":"abc123","transcript_path":"/tmp/transcript.jsonl","cwd":"/home/user/project"}`
	event, err := Parse("session-start", []byte(input))
	if err != nil {
		t.Fatal(err)
	}
	ss, ok := event.(SessionStartEvent)
	if !ok {
		t.Fatal("expected SessionStartEvent")
	}
	if ss.SessionID != "abc123" {
		t.Fatalf("expected abc123, got %s", ss.SessionID)
	}
	if ss.TranscriptPath != "/tmp/transcript.jsonl" {
		t.Fatalf("expected /tmp/transcript.jsonl, got %s", ss.TranscriptPath)
	}
}

func TestParseToolUse_Read(t *testing.T) {
	input := `{"tool_name":"Read","tool_input":{"file_path":"/src/main.go","offset":0,"limit":100},"session_id":"abc123","transcript_path":"/tmp/t.jsonl"}`
	event, err := Parse("tool-use", []byte(input))
	if err != nil {
		t.Fatal(err)
	}
	tu, ok := event.(ToolUseEvent)
	if !ok {
		t.Fatal("expected ToolUseEvent")
	}
	if tu.ToolName != "Read" {
		t.Fatalf("expected Read, got %s", tu.ToolName)
	}
	if tu.FilePath != "/src/main.go" {
		t.Fatalf("expected /src/main.go, got %s", tu.FilePath)
	}
	if tu.Offset != 0 || tu.Limit != 100 {
		t.Fatalf("expected offset=0 limit=100, got %d %d", tu.Offset, tu.Limit)
	}
}

func TestParseToolUse_ReadDefaults(t *testing.T) {
	input := `{"tool_name":"Read","tool_input":{"file_path":"/src/main.go"},"session_id":"abc","transcript_path":"/tmp/t.jsonl"}`
	event, err := Parse("tool-use", []byte(input))
	if err != nil {
		t.Fatal(err)
	}
	tu := event.(ToolUseEvent)
	if tu.Offset != 0 {
		t.Fatalf("expected default offset=0, got %d", tu.Offset)
	}
	if tu.Limit != 2000 {
		t.Fatalf("expected default limit=2000, got %d", tu.Limit)
	}
}

func TestParseToolUse_Edit(t *testing.T) {
	input := `{"tool_name":"Edit","tool_input":{"file_path":"/src/main.go","old_string":"foo","new_string":"bar"},"session_id":"abc","transcript_path":"/tmp/t.jsonl"}`
	event, err := Parse("tool-use", []byte(input))
	if err != nil {
		t.Fatal(err)
	}
	tu := event.(ToolUseEvent)
	if tu.ToolName != "Edit" {
		t.Fatalf("expected Edit, got %s", tu.ToolName)
	}
	if tu.OldString != "foo" || tu.NewString != "bar" {
		t.Fatal("old/new string mismatch")
	}
}

func TestParseToolUse_Write(t *testing.T) {
	input := `{"tool_name":"Write","tool_input":{"file_path":"/src/new.go","content":"package main\n"},"session_id":"abc","transcript_path":"/tmp/t.jsonl"}`
	event, err := Parse("tool-use", []byte(input))
	if err != nil {
		t.Fatal(err)
	}
	tu := event.(ToolUseEvent)
	if tu.ToolName != "Write" {
		t.Fatalf("expected Write, got %s", tu.ToolName)
	}
	if tu.Content != "package main\n" {
		t.Fatal("content mismatch")
	}
}

func TestParseToolUse_IgnoredTool(t *testing.T) {
	input := `{"tool_name":"Grep","tool_input":{"pattern":"foo"},"session_id":"abc","transcript_path":"/tmp/t.jsonl"}`
	event, err := Parse("tool-use", []byte(input))
	if err != nil {
		t.Fatal(err)
	}
	if event != nil {
		t.Fatal("expected nil for ignored tool")
	}
}

func TestParseSessionEnd(t *testing.T) {
	input := `{"session_id":"abc123","transcript_path":"/tmp/t.jsonl"}`
	event, err := Parse("session-end", []byte(input))
	if err != nil {
		t.Fatal(err)
	}
	se, ok := event.(SessionEndEvent)
	if !ok {
		t.Fatal("expected SessionEndEvent")
	}
	if se.SessionID != "abc123" {
		t.Fatalf("expected abc123, got %s", se.SessionID)
	}
}
