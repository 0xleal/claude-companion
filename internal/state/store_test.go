package state

import (
	"testing"
)

const testSession = "sess1"

func TestAddRead_NewFile(t *testing.T) {
	s := NewStore()
	s.AddRead(testSession, "/src/main.go", 0, 100, 500)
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
	s.AddRead(testSession, "/src/main.go", 0, 100, 500)
	s.AddRead(testSession, "/src/main.go", 200, 100, 500)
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
	s.AddRead(testSession, "/src/main.go", 0, 100, 200)
	s.AddRead(testSession, "/src/main.go", 50, 100, 200)
	files := s.FilesRead()
	// offset=0 -> lines 1-100, offset=50 -> lines 50-149, merged = 1-149 = 149/200 ~ 74.5%
	pct := files[0].Coverage
	if pct < 0.74 || pct > 0.76 {
		t.Fatalf("expected ~0.75, got %f", pct)
	}
}

func TestAddEdit(t *testing.T) {
	s := NewStore()
	s.AddEdit(testSession, "/src/main.go", "foo\nbar", "baz")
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
	s.AddWrite(testSession, "/src/new.go", "line1\nline2\nline3\n")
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
	s.AddEdit(testSession, "/src/main.go", "foo", "bar\nbaz")
	s.AddEdit(testSession, "/src/main.go", "old", "new")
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
	s.UpdateTokens(testSession, 1000, 500, 200, 100)
	tokens := s.Tokens()
	if tokens.Input != 1000 || tokens.Output != 500 {
		t.Fatalf("unexpected tokens: %+v", tokens)
	}
}

func TestReset(t *testing.T) {
	s := NewStore()
	s.AddRead(testSession, "/src/main.go", 0, 100, 500)
	s.AddWrite(testSession, "/src/new.go", "content")
	s.UpdateTokens(testSession, 1000, 500, 200, 100)
	s.SetSessionEnded(testSession, true)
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
	s.AddRead(testSession, "/src/main.go", 0, 100, 500)
	s.AddRead(testSession, "/src/other.go", 0, 50, 50)
	s.AddEdit(testSession, "/src/main.go", "a", "b")
	if s.ToolCallCount() != 3 {
		t.Fatalf("expected 3 tool calls, got %d", s.ToolCallCount())
	}
}

func TestSessionEnded(t *testing.T) {
	s := NewStore()
	s.EnsureSession(testSession)
	if s.SessionEnded() {
		t.Fatal("expected false initially")
	}
	s.SetSessionEnded(testSession, true)
	if !s.SessionEnded() {
		t.Fatal("expected true after setting")
	}
}

func TestMultiSession(t *testing.T) {
	s := NewStore()
	s.AddRead("sess1", "/a.go", 0, 100, 100)
	s.AddRead("sess2", "/b.go", 0, 50, 50)

	// Active should be sess1 (first created)
	if s.ActiveID() != "sess1" {
		t.Fatalf("expected active=sess1, got %s", s.ActiveID())
	}
	if s.SessionCount() != 2 {
		t.Fatalf("expected 2 sessions, got %d", s.SessionCount())
	}

	files := s.FilesRead()
	if len(files) != 1 || files[0].Path != "/a.go" {
		t.Fatal("expected only sess1 files when sess1 is active")
	}

	s.SetActive("sess2")
	files = s.FilesRead()
	if len(files) != 1 || files[0].Path != "/b.go" {
		t.Fatal("expected only sess2 files when sess2 is active")
	}
}

func TestNextPrevSession(t *testing.T) {
	s := NewStore()
	s.AddRead("sess1", "/a.go", 0, 10, 10)
	s.AddRead("sess2", "/b.go", 0, 10, 10)
	s.AddRead("sess3", "/c.go", 0, 10, 10)

	if s.ActiveID() != "sess1" {
		t.Fatal("expected sess1")
	}

	s.NextSession()
	if s.ActiveID() != "sess2" {
		t.Fatalf("expected sess2, got %s", s.ActiveID())
	}

	s.NextSession()
	if s.ActiveID() != "sess3" {
		t.Fatalf("expected sess3, got %s", s.ActiveID())
	}

	s.NextSession() // wraps around
	if s.ActiveID() != "sess1" {
		t.Fatalf("expected sess1 (wrap), got %s", s.ActiveID())
	}

	s.PrevSession() // wraps back
	if s.ActiveID() != "sess3" {
		t.Fatalf("expected sess3 (wrap back), got %s", s.ActiveID())
	}
}

func TestActiveIndex(t *testing.T) {
	s := NewStore()
	s.AddRead("sess1", "/a.go", 0, 10, 10)
	s.AddRead("sess2", "/b.go", 0, 10, 10)

	if s.ActiveIndex() != 1 {
		t.Fatalf("expected index 1, got %d", s.ActiveIndex())
	}
	s.NextSession()
	if s.ActiveIndex() != 2 {
		t.Fatalf("expected index 2, got %d", s.ActiveIndex())
	}
}
