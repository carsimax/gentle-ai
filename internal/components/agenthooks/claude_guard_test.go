package agenthooks

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/internal/model"
)

func guardEntry() map[string]any {
	return map[string]any{"matcher": "Bash", "hooks": []any{map[string]any{"type": "command", "command": "gentle-ai claude-guard pre-tool-use", "timeout": float64(10)}}}
}

func readHooks(t *testing.T, path string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		t.Fatal(err)
	}
	hooks, _ := root["hooks"].(map[string]any)
	return hooks
}

func TestSetClaudeGuardHookAddsOneEntryAndKeepsRetainedHooks(t *testing.T) {
	home := t.TempDir()
	adapter, path := hookSettingsPath(t, home, model.AgentClaudeCode)
	if _, err := InstallRetainedClaudeHooks(home, adapter); err != nil {
		t.Fatal(err)
	}
	before := readHooks(t, path)
	userPre := map[string]any{"matcher": "Bash", "hooks": []any{map[string]any{"type": "command", "command": "echo keep"}}}
	before["PreToolUse"] = []any{userPre}
	raw, _ := os.ReadFile(path)
	var root map[string]any
	_ = json.Unmarshal(raw, &root)
	root["hooks"] = before
	out, _ := json.Marshal(root)
	if err := os.WriteFile(path, out, 0o644); err != nil {
		t.Fatal(err)
	}

	first, err := SetClaudeGuardHook(home, adapter, true)
	if err != nil || !first.Changed {
		t.Fatalf("add = %+v, %v", first, err)
	}
	got := readHooks(t, path)
	if want := []any{userPre, guardEntry()}; !reflect.DeepEqual(got["PreToolUse"], want) {
		t.Fatalf("PreToolUse = %v; want %v", got["PreToolUse"], want)
	}
	for _, key := range []string{"Stop", "SessionStart", "SubagentStop"} {
		if !reflect.DeepEqual(got[key], before[key]) {
			t.Fatalf("%s hooks changed: %v vs %v", key, got[key], before[key])
		}
	}
	again, err := SetClaudeGuardHook(home, adapter, true)
	if err != nil || again.Changed {
		t.Fatalf("second add = %+v, %v; want unchanged", again, err)
	}
	if strings.Count(readRaw(t, path), "claude-guard pre-tool-use") != 1 {
		t.Fatal("hook duplicated")
	}

	removed, err := SetClaudeGuardHook(home, adapter, false)
	if err != nil || !removed.Changed {
		t.Fatalf("remove = %+v, %v", removed, err)
	}
	got = readHooks(t, path)
	if !reflect.DeepEqual(got["PreToolUse"], []any{userPre}) {
		t.Fatalf("PreToolUse after remove = %v", got["PreToolUse"])
	}
	for _, key := range []string{"Stop", "SessionStart", "SubagentStop"} {
		if !reflect.DeepEqual(got[key], before[key]) {
			t.Fatalf("%s hooks changed by remove", key)
		}
	}
}

func readRaw(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestSetClaudeGuardHookRemoveDropsEmptiedPreToolUse(t *testing.T) {
	home := t.TempDir()
	adapter, path := hookSettingsPath(t, home, model.AgentClaudeCode)
	if _, err := SetClaudeGuardHook(home, adapter, true); err != nil {
		t.Fatal(err)
	}
	if _, err := SetClaudeGuardHook(home, adapter, false); err != nil {
		t.Fatal(err)
	}
	if _, present := readHooks(t, path)["PreToolUse"]; present {
		t.Fatalf("emptied PreToolUse kept:\n%s", readRaw(t, path))
	}
}

func TestSetClaudeGuardHookRemoveWithoutSettingsWritesNothing(t *testing.T) {
	home := t.TempDir()
	adapter, path := hookSettingsPath(t, home, model.AgentClaudeCode)
	res, err := SetClaudeGuardHook(home, adapter, false)
	if err != nil || res.Changed {
		t.Fatalf("remove = %+v, %v", res, err)
	}
	if _, err := os.Stat(path); err == nil {
		t.Fatal("remove created the settings file")
	}
}

func TestSetClaudeGuardHookIgnoresOtherAgents(t *testing.T) {
	home := t.TempDir()
	adapter, path := hookSettingsPath(t, home, model.AgentCodex)
	res, err := SetClaudeGuardHook(home, adapter, true)
	if err != nil || res.Changed {
		t.Fatalf("non-Claude add = %+v, %v", res, err)
	}
	if _, err := os.Stat(path); err == nil {
		t.Fatal("non-Claude agent got a file")
	}
}

func TestSetClaudeGuardHookKeepsOtherPreToolUseHookInSameGroup(t *testing.T) {
	home := t.TempDir()
	adapter, path := hookSettingsPath(t, home, model.AgentClaudeCode)
	seed := `{"hooks":{"PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"gentle-ai claude-guard pre-tool-use","timeout":10},{"type":"command","command":"echo keep"}]}]}}`
	if err := os.WriteFile(path, []byte(seed), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := SetClaudeGuardHook(home, adapter, false); err != nil {
		t.Fatal(err)
	}
	want := []any{map[string]any{"matcher": "Bash", "hooks": []any{map[string]any{"type": "command", "command": "echo keep"}}}}
	if got := readHooks(t, path)["PreToolUse"]; !reflect.DeepEqual(got, want) {
		t.Fatalf("PreToolUse = %v; want %v", got, want)
	}
}
