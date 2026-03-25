package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetup_CreatesNewFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	err := Setup(path, "")
	if err != nil {
		t.Fatal(err)
	}

	data, _ := os.ReadFile(path)
	var result map[string]interface{}
	json.Unmarshal(data, &result)

	hooks, ok := result["hooks"].(map[string]interface{})
	if !ok {
		t.Fatal("expected hooks object")
	}
	if _, ok := hooks["PostToolUse"]; !ok {
		t.Fatal("expected PostToolUse hook")
	}
	if _, ok := hooks["SessionStart"]; !ok {
		t.Fatal("expected SessionStart hook")
	}
	if _, ok := hooks["SessionEnd"]; !ok {
		t.Fatal("expected SessionEnd hook")
	}
}

func TestSetup_PreservesExisting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	existing := `{"hooks":{"PostToolUse":[{"hooks":[{"type":"command","command":"other-tool report"}]}]},"other":"value"}`
	os.WriteFile(path, []byte(existing), 0644)

	err := Setup(path, "")
	if err != nil {
		t.Fatal(err)
	}

	data, _ := os.ReadFile(path)
	var result map[string]interface{}
	json.Unmarshal(data, &result)

	if result["other"] != "value" {
		t.Fatal("lost existing key")
	}

	hooks := result["hooks"].(map[string]interface{})
	postToolUse := hooks["PostToolUse"].([]interface{})
	if len(postToolUse) != 2 {
		t.Fatalf("expected 2 PostToolUse entries, got %d", len(postToolUse))
	}
}

func TestSetup_CustomSocket(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	err := Setup(path, "/custom/sock")
	if err != nil {
		t.Fatal(err)
	}

	data, _ := os.ReadFile(path)
	content := string(data)
	if !strings.Contains(content, "--socket /custom/sock") {
		t.Fatal("expected --socket flag in command")
	}
}

func TestTeardown_RemovesClaudeEyeHooks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	existing := `{"hooks":{"PostToolUse":[{"hooks":[{"type":"command","command":"other-tool report"}]},{"hooks":[{"type":"command","command":"claude-eye hook tool-use"}]}]}}`
	os.WriteFile(path, []byte(existing), 0644)

	err := Teardown(path)
	if err != nil {
		t.Fatal(err)
	}

	data, _ := os.ReadFile(path)
	var result map[string]interface{}
	json.Unmarshal(data, &result)

	hooks := result["hooks"].(map[string]interface{})
	postToolUse := hooks["PostToolUse"].([]interface{})
	if len(postToolUse) != 1 {
		t.Fatalf("expected 1 remaining entry, got %d", len(postToolUse))
	}
}

func TestTeardown_NoFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nonexistent.json")
	err := Teardown(path)
	if err != nil {
		t.Fatal("teardown on missing file should not error")
	}
}
