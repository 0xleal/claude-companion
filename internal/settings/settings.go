package settings

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type hookEntry struct {
	Type    string `json:"type"`
	Command string `json:"command"`
	Timeout int    `json:"timeout"`
}

type hookGroup struct {
	Hooks []hookEntry `json:"hooks"`
}

func makeCommand(event, socketPath string) string {
	cmd := fmt.Sprintf("claude-eye hook %s", event)
	if socketPath != "" {
		cmd += fmt.Sprintf(" --socket %s", socketPath)
	}
	return cmd
}

func Setup(path, socketPath string) error {
	settings := make(map[string]interface{})

	data, err := os.ReadFile(path)
	if err == nil {
		json.Unmarshal(data, &settings)
	}

	hooks, ok := settings["hooks"].(map[string]interface{})
	if !ok {
		hooks = make(map[string]interface{})
	}

	events := map[string]string{
		"PostToolUse":  "tool-use",
		"SessionStart": "session-start",
		"SessionEnd":   "session-end",
	}

	for hookEvent, subcommand := range events {
		entry := hookGroup{
			Hooks: []hookEntry{{
				Type:    "command",
				Command: makeCommand(subcommand, socketPath),
				Timeout: 3000,
			}},
		}

		existing, ok := hooks[hookEvent].([]interface{})
		if !ok {
			existing = []interface{}{}
		}

		entryJSON, _ := json.Marshal(entry)
		var entryMap interface{}
		json.Unmarshal(entryJSON, &entryMap)

		hooks[hookEvent] = append(existing, entryMap)
	}

	settings["hooks"] = hooks

	out, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, out, 0644)
}

func Teardown(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	var settings map[string]interface{}
	if err := json.Unmarshal(data, &settings); err != nil {
		return err
	}

	hooks, ok := settings["hooks"].(map[string]interface{})
	if !ok {
		return nil
	}

	for event, entries := range hooks {
		arr, ok := entries.([]interface{})
		if !ok {
			continue
		}

		filtered := []interface{}{}
		for _, entry := range arr {
			entryJSON, _ := json.Marshal(entry)
			if !strings.Contains(string(entryJSON), "claude-eye hook") {
				filtered = append(filtered, entry)
			}
		}
		hooks[event] = filtered
	}

	settings["hooks"] = hooks

	out, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, out, 0644)
}
