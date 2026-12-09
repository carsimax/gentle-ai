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
	raw, err := io.ReadAll(io.LimitReader(in, maxHookInput))
	if err != nil {
		return nil
	}
	var input hookInput
	if json.Unmarshal(raw, &input) != nil || input.ToolName != "Bash" {
		return nil
	}
	decision, reason := Classify(input.ToolInput.Command)
	if decision == None {
		return nil
	}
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
