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

type SessionState struct {
	ID             string
	TranscriptPath string
	Reads          map[string]*FileRead
	Changes        map[string]*FileChanged
	Tokens         TokenUsage
	Ended          bool
	ToolCalls      int
	LastActivity   time.Time
}

func newSession(id string) *SessionState {
	return &SessionState{
		ID:      id,
		Reads:   make(map[string]*FileRead),
		Changes: make(map[string]*FileChanged),
	}
}

type Store struct {
	mu       sync.RWMutex
	sessions map[string]*SessionState
	activeID string
	order    []string
}

func NewStore() *Store {
	return &Store{
		sessions: make(map[string]*SessionState),
	}
}

func (s *Store) getOrCreate(sessionID string) *SessionState {
	ss, ok := s.sessions[sessionID]
	if !ok {
		ss = newSession(sessionID)
		s.sessions[sessionID] = ss
		s.order = append(s.order, sessionID)
		if s.activeID == "" {
			s.activeID = sessionID
		}
	}
	return ss
}

func (s *Store) active() *SessionState {
	if s.activeID == "" {
		return nil
	}
	return s.sessions[s.activeID]
}

// --- Mutation methods (session-specific) ---

// AddRead records a file read. offset is 1-based start line (0 means line 1), limit is line count.
func (s *Store) AddRead(sessionID, path string, offset, limit, totalLines int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ss := s.getOrCreate(sessionID)
	ss.ToolCalls++
	ss.LastActivity = time.Now()

	start := offset
	if start == 0 {
		start = 1
	}
	end := start + limit - 1
	if end > totalLines {
		end = totalLines
	}

	fr, ok := ss.Reads[path]
	if !ok {
		fr = &FileRead{Path: path, TotalLines: totalLines}
		ss.Reads[path] = fr
	}
	fr.Ranges = append(fr.Ranges, coverage.LineRange{Start: start, End: end})
	fr.Ranges = coverage.MergeRanges(fr.Ranges)
	fr.Coverage = coverage.Coverage(fr.Ranges, totalLines)
	fr.TotalLines = totalLines
	fr.LastRead = time.Now()
}

func (s *Store) AddEdit(sessionID, path, oldString, newString string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ss := s.getOrCreate(sessionID)
	ss.ToolCalls++
	ss.LastActivity = time.Now()

	oldLines := strings.Count(oldString, "\n") + 1
	newLines := strings.Count(newString, "\n") + 1

	fc, ok := ss.Changes[path]
	if !ok {
		fc = &FileChanged{Path: path, Type: "EDIT"}
		ss.Changes[path] = fc
	}
	fc.Added += newLines
	fc.Removed += oldLines
	fc.ChangedAt = time.Now()
}

func (s *Store) AddWrite(sessionID, path, content string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ss := s.getOrCreate(sessionID)
	ss.ToolCalls++
	ss.LastActivity = time.Now()

	lines := strings.Count(content, "\n")
	if len(content) > 0 && !strings.HasSuffix(content, "\n") {
		lines++
	}

	ss.Changes[path] = &FileChanged{
		Path: path, Type: "NEW", Added: lines, Removed: 0, ChangedAt: time.Now(),
	}
}

func (s *Store) UpdateTokens(sessionID string, input, output, cacheRead, cacheCreation int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ss := s.getOrCreate(sessionID)
	ss.Tokens = TokenUsage{Input: input, Output: output, CacheRead: cacheRead, CacheCreation: cacheCreation}
}

func (s *Store) SetSessionEnded(sessionID string, ended bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ss := s.getOrCreate(sessionID)
	ss.Ended = ended
}

func (s *Store) SetTranscriptPath(sessionID, path string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ss := s.getOrCreate(sessionID)
	ss.TranscriptPath = path
}

func (s *Store) TranscriptPath(sessionID string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if ss, ok := s.sessions[sessionID]; ok {
		return ss.TranscriptPath
	}
	return ""
}

// --- Session management ---

func (s *Store) SetActive(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.sessions[id]; ok {
		s.activeID = id
	}
}

func (s *Store) ActiveID() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.activeID
}

func (s *Store) SessionCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.sessions)
}

// ActiveIndex returns 1-based index of active session in creation order.
func (s *Store) ActiveIndex() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for i, id := range s.order {
		if id == s.activeID {
			return i + 1
		}
	}
	return 0
}

func (s *Store) NextSession() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.order) <= 1 {
		return
	}
	for i, id := range s.order {
		if id == s.activeID {
			s.activeID = s.order[(i+1)%len(s.order)]
			return
		}
	}
}

func (s *Store) PrevSession() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.order) <= 1 {
		return
	}
	for i, id := range s.order {
		if id == s.activeID {
			s.activeID = s.order[(i-1+len(s.order))%len(s.order)]
			return
		}
	}
}

// EnsureSession creates a session if it doesn't exist and makes it active.
func (s *Store) EnsureSession(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.getOrCreate(id)
	s.activeID = id
}

// --- Read methods (active session) ---

func (s *Store) SessionID() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.activeID
}

func (s *Store) SessionEnded() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a := s.active()
	if a == nil {
		return false
	}
	return a.Ended
}

func (s *Store) FilesRead() []FileRead {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a := s.active()
	if a == nil {
		return nil
	}
	result := make([]FileRead, 0, len(a.Reads))
	for _, fr := range a.Reads {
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
	a := s.active()
	if a == nil {
		return nil
	}
	result := make([]FileChanged, 0, len(a.Changes))
	for _, fc := range a.Changes {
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
	a := s.active()
	if a == nil {
		return TokenUsage{}
	}
	return a.Tokens
}

func (s *Store) ToolCallCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a := s.active()
	if a == nil {
		return 0
	}
	return a.ToolCalls
}

func (s *Store) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	a := s.active()
	if a == nil {
		return
	}
	a.Reads = make(map[string]*FileRead)
	a.Changes = make(map[string]*FileChanged)
	a.Tokens = TokenUsage{}
	a.Ended = false
	a.ToolCalls = 0
}
