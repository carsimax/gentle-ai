package legacyassets

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const guardHookGroup = `{"matcher":"Bash","hooks":[{"type":"command","command":"gentle-ai claude-guard pre-tool-use","timeout":10}]}`

func TestRetireClaudeSDDPreflightHookLeavesYoloGuardEntry(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	only := `{"hooks":{"PreToolUse":[` + guardHookGroup + `]}}`
	if err := os.WriteFile(path, []byte(only), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := RetireClaudeSDDPreflightHook(path)
	if err != nil || res.Removed || res.Edited || res.Unrewritable {
		t.Fatalf("guard alone: %+v, %v; want untouched", res, err)
	}
	if got, _ := os.ReadFile(path); string(got) != only {
		t.Fatalf("settings rewritten:\n%s", got)
	}

	released := `{"matcher":"Agent","hooks":[{"type":"command","command":"` + ClaudeSDDPreflightHookCommand + `","timeout":30}]}`
	both := `{"hooks":{"PreToolUse":[` + released + `,` + guardHookGroup + `]}}`
	if err := os.WriteFile(path, []byte(both), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err = RetireClaudeSDDPreflightHook(path)
	if err != nil || !res.Removed {
		t.Fatalf("released hook alongside guard: %+v, %v", res, err)
	}
	got, _ := os.ReadFile(path)
	if !strings.Contains(string(got), "claude-guard pre-tool-use") || strings.Contains(string(got), "sdd-preflight-hook") {
		t.Fatalf("want only the guard kept:\n%s", got)
	}
}
