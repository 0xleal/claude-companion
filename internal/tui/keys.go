package tui

import tea "github.com/charmbracelet/bubbletea"

type keyMap struct{}

func (k keyMap) matches(msg tea.KeyMsg, keys ...string) bool {
	for _, key := range keys {
		if msg.String() == key {
			return true
		}
	}
	return false
}

var keys = keyMap{}
