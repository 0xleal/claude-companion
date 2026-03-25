package state

import (
	"testing"
)

func TestAddRead_NewFile(t *testing.T) {
	s := NewStore()
	s.AddRead("/src/main.go", 0, 100, 500)
	files := s.FilesRead()
	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}
	if files[0].TotalLines != 500 {
		t.Fatalf("expected 500 total lines, got %d", files[0].TotalLines)
	}
}

func TestAddRead_AccumulatesRanges(t *testing.T) {
	s := NewStore()
	s.AddRead("/src/main.go", 0, 100, 500)
	s.AddRead("/src/main.go", 200, 100, 500)
	files := s.FilesRead()
	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}
	// offset=0 -> lines 1-100, offset=200 -> lines 200-299 = 200 lines / 500 = 40%
	pct := files[0].Coverage
	if pct < 0.39 || pct > 0.41 {
		t.Fatalf("expected ~0.40, got %f", pct)
	}
}

func TestAddRead_MergesOverlaps(t *testing.T) {
	s := NewStore()
	s.AddRead("/src/main.go", 0, 100, 200)
	s.AddRead("/src/main.go", 50, 100, 200)
	files := s.FilesRead()
	// offset=0 -> lines 1-100, offset=50 -> lines 50-149, merged = 1-149 = 149/200 ~ 74.5%
	pct := files[0].Coverage
	if pct < 0.74 || pct > 0.76 {
		t.Fatalf("expected ~0.75, got %f", pct)
	}
}

func TestAddEdit(t *testing.T) {
	s := NewStore()
	s.AddEdit("/src/main.go", "foo\nbar", "baz")
	files := s.FilesChanged()
	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}
	if files[0].Type != "EDIT" {
		t.Fatalf("expected EDIT, got %s", files[0].Type)
	}
	if files[0].Added != 1 || files[0].Removed != 2 {
		t.Fatalf("expected +1 -2, got +%d -%d", files[0].Added, files[0].Removed)
	}
}

func TestAddWrite(t *testing.T) {
	s := NewStore()
	s.AddWrite("/src/new.go", "line1\nline2\nline3\n")
	files := s.FilesChanged()
	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}
	if files[0].Type != "NEW" {
		t.Fatalf("expected NEW, got %s", files[0].Type)
	}
	if files[0].Added != 3 {
		t.Fatalf("expected 3 lines added, got %d", files[0].Added)
	}
}

func TestAddEdit_Accumulates(t *testing.T) {
	s := NewStore()
	s.AddEdit("/src/main.go", "foo", "bar\nbaz")
	s.AddEdit("/src/main.go", "old", "new")
	files := s.FilesChanged()
	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}
	if files[0].Added != 3 || files[0].Removed != 2 {
		t.Fatalf("expected +3 -2, got +%d -%d", files[0].Added, files[0].Removed)
	}
}

func TestUpdateTokens(t *testing.T) {
	s := NewStore()
	s.UpdateTokens(1000, 500, 200, 100)
	tokens := s.Tokens()
	if tokens.Input != 1000 || tokens.Output != 500 {
		t.Fatalf("unexpected tokens: %+v", tokens)
	}
}

func TestReset(t *testing.T) {
	s := NewStore()
	s.AddRead("/src/main.go", 0, 100, 500)
	s.AddWrite("/src/new.go", "content")
	s.UpdateTokens(1000, 500, 200, 100)
	s.SetSessionEnded(true)
	s.Reset()
	if len(s.FilesRead()) != 0 || len(s.FilesChanged()) != 0 {
		t.Fatal("expected empty after reset")
	}
	tokens := s.Tokens()
	if tokens.Input != 0 {
		t.Fatal("expected zero tokens after reset")
	}
	if s.SessionEnded() {
		t.Fatal("expected sessionEnded to be false after reset")
	}
}

func TestToolCallCount(t *testing.T) {
	s := NewStore()
	s.AddRead("/src/main.go", 0, 100, 500)
	s.AddRead("/src/other.go", 0, 50, 50)
	s.AddEdit("/src/main.go", "a", "b")
	if s.ToolCallCount() != 3 {
		t.Fatalf("expected 3 tool calls, got %d", s.ToolCallCount())
	}
}

func TestSessionEnded(t *testing.T) {
	s := NewStore()
	if s.SessionEnded() {
		t.Fatal("expected false initially")
	}
	s.SetSessionEnded(true)
	if !s.SessionEnded() {
		t.Fatal("expected true after setting")
	}
}
