package state

import (
	"strings"
	"sync"
	"time"

	"github.com/franciscoleal/claude-eye/internal/coverage"
)

type FileRead struct {
	Path       string
	Ranges     []coverage.LineRange
	TotalLines int
	Coverage   float64
	LastRead   time.Time
}

type FileChanged struct {
	Path      string
	Type      string // "NEW" or "EDIT"
	Added     int
	Removed   int
	ChangedAt time.Time
}

type TokenUsage struct {
	Input         int
	Output        int
	CacheRead     int
	CacheCreation int
}

type Store struct {
	mu           sync.RWMutex
	reads        map[string]*FileRead
	changes      map[string]*FileChanged
	tokens       TokenUsage
	sessionID    string
	sessionEnded bool
	toolCalls    int
}

func NewStore() *Store {
	return &Store{
		reads:   make(map[string]*FileRead),
		changes: make(map[string]*FileChanged),
	}
}

// AddRead records a file read. offset is 1-based start line (0 means line 1), limit is line count.
func (s *Store) AddRead(path string, offset, limit, totalLines int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.toolCalls++

	start := offset
	if start == 0 {
		start = 1
	}
	end := start + limit - 1
	if end > totalLines {
		end = totalLines
	}

	fr, ok := s.reads[path]
	if !ok {
		fr = &FileRead{Path: path, TotalLines: totalLines}
		s.reads[path] = fr
	}
	fr.Ranges = append(fr.Ranges, coverage.LineRange{Start: start, End: end})
	fr.Ranges = coverage.MergeRanges(fr.Ranges)
	fr.Coverage = coverage.Coverage(fr.Ranges, totalLines)
	fr.TotalLines = totalLines
	fr.LastRead = time.Now()
}

func (s *Store) AddEdit(path, oldString, newString string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.toolCalls++

	oldLines := strings.Count(oldString, "\n") + 1
	newLines := strings.Count(newString, "\n") + 1

	fc, ok := s.changes[path]
	if !ok {
		fc = &FileChanged{Path: path, Type: "EDIT"}
		s.changes[path] = fc
	}
	fc.Added += newLines
	fc.Removed += oldLines
	fc.ChangedAt = time.Now()
}

func (s *Store) AddWrite(path, content string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.toolCalls++

	lines := strings.Count(content, "\n")
	if len(content) > 0 && !strings.HasSuffix(content, "\n") {
		lines++
	}

	s.changes[path] = &FileChanged{
		Path: path, Type: "NEW", Added: lines, Removed: 0, ChangedAt: time.Now(),
	}
}

func (s *Store) UpdateTokens(input, output, cacheRead, cacheCreation int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tokens = TokenUsage{Input: input, Output: output, CacheRead: cacheRead, CacheCreation: cacheCreation}
}

func (s *Store) SetSession(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessionID = id
}

func (s *Store) SessionID() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.sessionID
}

func (s *Store) SetSessionEnded(ended bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessionEnded = ended
}

func (s *Store) SessionEnded() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.sessionEnded
}

func (s *Store) FilesRead() []FileRead {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]FileRead, 0, len(s.reads))
	for _, fr := range s.reads {
		result = append(result, *fr)
	}
	for i := 0; i < len(result); i++ {
		for j := i + 1; j < len(result); j++ {
			if result[j].LastRead.After(result[i].LastRead) {
				result[i], result[j] = result[j], result[i]
			}
		}
	}
	return result
}

func (s *Store) FilesChanged() []FileChanged {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]FileChanged, 0, len(s.changes))
	for _, fc := range s.changes {
		result = append(result, *fc)
	}
	for i := 0; i < len(result); i++ {
		for j := i + 1; j < len(result); j++ {
			if result[j].ChangedAt.After(result[i].ChangedAt) {
				result[i], result[j] = result[j], result[i]
			}
		}
	}
	return result
}

func (s *Store) Tokens() TokenUsage {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.tokens
}

func (s *Store) ToolCallCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.toolCalls
}

func (s *Store) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reads = make(map[string]*FileRead)
	s.changes = make(map[string]*FileChanged)
	s.tokens = TokenUsage{}
	s.sessionID = ""
	s.sessionEnded = false
	s.toolCalls = 0
}
