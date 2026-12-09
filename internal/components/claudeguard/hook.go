package claudeguard

import (
	"encoding/json"
	"io"
)

const maxHookInput = 1 << 20

type hookInput struct {
	ToolName  string `json:"tool_name"`
	ToolInput struct {
		Command string `json:"command"`
	} `json:"tool_input"`
}

type hookOutput struct {
	HookSpecificOutput hookDecision `json:"hookSpecificOutput"`
}

type hookDecision struct {
	HookEventName            string `json:"hookEventName"`
	PermissionDecision       string `json:"permissionDecision"`
	PermissionDecisionReason string `json:"permissionDecisionReason"`
}

// Run reads one Claude Code PreToolUse hook payload from in and writes the
// permission decision for a Bash command to out. It writes nothing when the
// command is not recognized, and never fails on malformed input so a broken
// payload cannot break the session.
func Run(in io.Reader, out io.Writer) error {
	raw, err := io.ReadAll(io.LimitReader(in, maxHookInput+1))
	if err != nil {
		return nil
	}
	if len(raw) > maxHookInput {
		// A payload this large cannot be inspected, so a destructive command
		// could hide in it: ask instead of failing open.
		return writeDecision(out, Ask, "hook input too large to inspect")
	}
	var input hookInput
	if json.Unmarshal(raw, &input) != nil || input.ToolName != "Bash" {
		return nil
	}
	decision, reason := Classify(input.ToolInput.Command)
	if decision == None {
		return nil
	}
	return writeDecision(out, decision, reason)
}

func writeDecision(out io.Writer, decision Decision, reason string) error {
	encoded, err := json.Marshal(hookOutput{hookDecision{
		HookEventName:            "PreToolUse",
		PermissionDecision:       string(decision),
		PermissionDecisionReason: "gentle-ai yolo mode: " + reason,
	}})
	if err != nil {
		return nil
	}
	_, err = out.Write(append(encoded, '\n'))
	return err
}
