package agenthooks

import (
	"fmt"
	"os"

	"github.com/gentleman-programming/gentle-ai/v5/internal/agents"
	"github.com/gentleman-programming/gentle-ai/v5/internal/components/filemerge"
	"github.com/gentleman-programming/gentle-ai/v5/internal/model"
)

// ClaudeGuardCommand is the PreToolUse hook command of the yolo permission
// mode. It is built like the other retained hooks: the bare binary name.
const ClaudeGuardCommand = "gentle-ai claude-guard pre-tool-use"

// SetClaudeGuardHook adds (enabled) or removes (disabled) the yolo guard hook
// entry in hooks.PreToolUse of the Claude Code settings. Adding is idempotent;
// removing deletes exactly the guard command, then a matcher group and a
// PreToolUse list it leaves empty, and keeps every other hook. Removing
// never creates a missing settings file. Other agents are a no-op.
func SetClaudeGuardHook(homeDir string, adapter agents.Adapter, enabled bool) (Result, error) {
	if adapter.Agent() != model.AgentClaudeCode {
		return Result{}, nil
	}
	path := adapter.SettingsPath(homeDir)
	if path == "" {
		return Result{}, nil
	}
	var data []byte
	info, err := os.Lstat(path)
	if err != nil && !os.IsNotExist(err) {
		return Result{}, err
	}
	if err == nil {
		if !info.Mode().IsRegular() {
			return Result{}, fmt.Errorf("hook settings %q is not a regular file", path)
		}
		if data, err = os.ReadFile(path); err != nil {
			return Result{}, err
		}
	} else if !enabled {
		return Result{}, nil
	}
	root, err := decodeHookSettings(data)
	if err != nil {
		return Result{}, fmt.Errorf("parse Claude settings %q: %w", path, err)
	}
	raw, exists := root["hooks"]
	hooks, ok := raw.(map[string]any)
	if exists && !ok {
		return Result{}, fmt.Errorf("Claude settings %q has unsupported hooks shape: want object", path)
	}
	if !ok {
		hooks = map[string]any{}
	}
	rawList, exists := hooks["PreToolUse"]
	list, ok := rawList.([]any)
	if exists && !ok {
		return Result{}, fmt.Errorf("Claude settings %q has unsupported hooks.PreToolUse shape: want array", path)
	}
	if enabled {
		if claudeHookListContains(list, ClaudeGuardCommand) {
			return Result{Files: []string{path}}, nil
		}
		hook := map[string]any{"type": "command", "command": ClaudeGuardCommand, "timeout": 10}
		hooks["PreToolUse"] = append(list, map[string]any{"matcher": "Bash", "hooks": []any{hook}})
	} else {
		kept, removed := withoutClaudeGuardHook(list)
		if !removed {
			return Result{Files: []string{path}}, nil
		}
		if len(kept) == 0 {
			delete(hooks, "PreToolUse")
		} else {
			hooks["PreToolUse"] = kept
		}
	}
	out, err := encodeHookSettings(data, root, hooks)
	if err != nil {
		return Result{}, fmt.Errorf("rewrite Claude settings %q: %w", path, err)
	}
	wr, err := filemerge.WriteFileAtomic(path, out, filemerge.ExistingFileMode(path, 0o644))
	if err != nil {
		return Result{}, err
	}
	return Result{Changed: wr.Changed, Files: []string{path}}, nil
}

func withoutClaudeGuardHook(groups []any) ([]any, bool) {
	removed := false
	kept := make([]any, 0, len(groups))
	for _, group := range groups {
		entry, ok := group.(map[string]any)
		hooks, hasHooks := entry["hooks"].([]any)
		if !ok || !hasHooks {
			kept = append(kept, group)
			continue
		}
		remaining := make([]any, 0, len(hooks))
		for _, hook := range hooks {
			if h, ok := hook.(map[string]any); ok && h["command"] == ClaudeGuardCommand {
				removed = true
				continue
			}
			remaining = append(remaining, hook)
		}
		if len(remaining) == len(hooks) {
			kept = append(kept, group)
			continue
		}
		if len(remaining) == 0 {
			continue
		}
		entry["hooks"] = remaining
		kept = append(kept, entry)
	}
	return kept, removed
}
