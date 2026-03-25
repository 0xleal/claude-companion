package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/franciscoleal/claude-eye/internal/state"
)

func (m Model) View() string {
	if m.store.SessionID() == "" {
		return waitingStyle.Render("  waiting for claude code session...")
	}

	var b strings.Builder

	reads := m.store.FilesRead()
	readHeader := headerStyle.Render(fmt.Sprintf(" Files Read (%d)", len(reads)))
	b.WriteString(readHeader + "\n\n")
	for i, f := range reads {
		line := renderReadLine(f, m.width-4)
		if m.activePanel == panelRead && i == m.cursor {
			line = selectedStyle.Render(line)
		}
		b.WriteString("  " + line + "\n")
		if m.expanded[f.Path] {
			for _, r := range f.Ranges {
				b.WriteString(fmt.Sprintf("      lines %d-%d\n", r.Start, r.End))
			}
		}
	}

	b.WriteString("\n")

	changes := m.store.FilesChanged()
	changedHeader := headerStyle.Render(fmt.Sprintf(" Files Changed (%d)", len(changes)))
	b.WriteString(changedHeader + "\n\n")
	for i, f := range changes {
		line := renderChangedLine(f, m.width-4)
		if m.activePanel == panelChanged && i == m.cursor {
			line = selectedStyle.Render(line)
		}
		b.WriteString("  " + line + "\n")
	}

	b.WriteString("\n")
	b.WriteString(m.renderStatusBar())

	return b.String()
}

func isDeleted(path string) bool {
	_, err := os.Stat(path)
	return os.IsNotExist(err)
}

func renderReadLine(f state.FileRead, width int) string {
	name := shortenPath(f.Path)
	if isDeleted(f.Path) {
		name += " [deleted]"
	}
	bar := renderCoverageBar(f.Coverage, 16)
	coveredLines := 0
	for _, r := range f.Ranges {
		coveredLines += r.End - r.Start + 1
	}
	stats := fmt.Sprintf("%d/%d %3.0f%%", coveredLines, f.TotalLines, f.Coverage*100)

	nameWidth := width - 16 - len(stats) - 4
	if nameWidth < 10 {
		nameWidth = 10
	}
	name = padOrTruncate(name, nameWidth)

	return fmt.Sprintf("%s %s %s", name, bar, stats)
}

func renderChangedLine(f state.FileChanged, width int) string {
	name := shortenPath(f.Path)

	var badge string
	var stats string
	if f.Type == "NEW" {
		badge = newBadge.Render("[NEW]")
		stats = fmt.Sprintf("+%d lines", f.Added)
	} else {
		badge = editBadge.Render("[EDIT]")
		stats = fmt.Sprintf("+%d -%d", f.Added, f.Removed)
	}

	nameWidth := width - 8 - len(stats) - 4
	if nameWidth < 10 {
		nameWidth = 10
	}
	name = padOrTruncate(name, nameWidth)

	return fmt.Sprintf("%s %s %s", name, badge, stats)
}

func renderCoverageBar(pct float64, width int) string {
	filled := int(pct * float64(width))
	if filled > width {
		filled = width
	}
	empty := width - filled
	return barFull.Render(strings.Repeat("█", filled)) + barEmpty.Render(strings.Repeat("░", empty))
}

func estimateCost(t state.TokenUsage) float64 {
	return float64(t.Input)*3.0/1_000_000 +
		float64(t.Output)*15.0/1_000_000 +
		float64(t.CacheRead)*0.30/1_000_000 +
		float64(t.CacheCreation)*3.75/1_000_000
}

func (m Model) renderStatusBar() string {
	tokens := m.store.Tokens()
	tokenStr := fmt.Sprintf("tokens: %s in / %s out / %s cache",
		formatCount(tokens.Input), formatCount(tokens.Output), formatCount(tokens.CacheRead))

	cost := estimateCost(tokens)
	costStr := fmt.Sprintf("~$%.2f", cost)

	sessionStr := fmt.Sprintf("session: %s (%d/%d)", truncate(m.store.SessionID(), 6), m.store.ActiveIndex(), m.store.SessionCount())
	if m.store.SessionEnded() {
		sessionStr += " (ended)"
	}
	callsStr := fmt.Sprintf("%d tool calls", m.store.ToolCallCount())

	status := fmt.Sprintf(" %s | %s | %s | %s | watching :sock", tokenStr, costStr, sessionStr, callsStr)
	return statusBarStyle.Width(m.width).Render(status)
}

func formatCount(n int) string {
	if n >= 1_000_000 {
		return fmt.Sprintf("%.1fM", float64(n)/1_000_000)
	}
	if n >= 1_000 {
		return fmt.Sprintf("%.1fk", float64(n)/1_000)
	}
	return fmt.Sprintf("%d", n)
}

func shortenPath(path string) string {
	parts := strings.Split(filepath.ToSlash(path), "/")
	if len(parts) > 3 {
		return ".../" + strings.Join(parts[len(parts)-3:], "/")
	}
	return path
}

func padOrTruncate(s string, width int) string {
	runes := []rune(s)
	if len(runes) > width {
		return string(runes[:width-3]) + "..."
	}
	return s + strings.Repeat(" ", width-len(runes))
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}
