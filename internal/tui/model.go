package tui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/franciscoleal/claude-eye/internal/state"
)

type panel int

const (
	panelRead panel = iota
	panelChanged
)

type stateUpdateMsg struct{}
type tickMsg time.Time

type Model struct {
	store       *state.Store
	activePanel panel
	cursor      int
	expanded    map[string]bool
	width       int
	height      int
	events      <-chan struct{}
}

func NewModel(store *state.Store, events <-chan struct{}) Model {
	return Model{
		store:    store,
		events:   events,
		expanded: make(map[string]bool),
		width:    80,
		height:   24,
	}
}

func waitForEvent(events <-chan struct{}) tea.Cmd {
	return func() tea.Msg {
		<-events
		return stateUpdateMsg{}
	}
}

func (m Model) Init() tea.Cmd {
	return waitForEvent(m.events)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case keys.matches(msg, "q", "ctrl+c"):
			return m, tea.Quit
		case keys.matches(msg, "j", "down"):
			m.cursor++
			m = m.clampCursor()
		case keys.matches(msg, "k", "up"):
			m.cursor--
			m = m.clampCursor()
		case keys.matches(msg, "tab"):
			if m.activePanel == panelRead {
				m.activePanel = panelChanged
			} else {
				m.activePanel = panelRead
			}
			m.cursor = 0
		case keys.matches(msg, "enter"):
			path := m.selectedPath()
			if path != "" {
				m.expanded[path] = !m.expanded[path]
			}
		case keys.matches(msg, "r"):
			m.store.Reset()
			m.cursor = 0
			m.expanded = make(map[string]bool)
		case keys.matches(msg, "n"):
			m.store.NextSession()
			m.cursor = 0
			m.expanded = make(map[string]bool)
		case keys.matches(msg, "p"):
			m.store.PrevSession()
			m.cursor = 0
			m.expanded = make(map[string]bool)
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case stateUpdateMsg:
		return m, waitForEvent(m.events)
	}

	return m, nil
}

func (m Model) selectedPath() string {
	if m.activePanel == panelRead {
		files := m.store.FilesRead()
		if m.cursor >= 0 && m.cursor < len(files) {
			return files[m.cursor].Path
		}
	} else {
		files := m.store.FilesChanged()
		if m.cursor >= 0 && m.cursor < len(files) {
			return files[m.cursor].Path
		}
	}
	return ""
}

func (m Model) clampCursor() Model {
	max := 0
	if m.activePanel == panelRead {
		max = len(m.store.FilesRead())
	} else {
		max = len(m.store.FilesChanged())
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor >= max && max > 0 {
		m.cursor = max - 1
	}
	return m
}
