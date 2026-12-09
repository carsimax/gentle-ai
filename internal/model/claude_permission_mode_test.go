package model

import (
	"strings"
	"testing"
)

func TestParseClaudePermissionMode(t *testing.T) {
	for _, tt := range []struct {
		raw  string
		want ClaudePermissionMode
	}{
		{"yolo", ClaudePermissionYolo},
		{"super-yolo", ClaudePermissionSuperYolo},
		{"chuck-norris", ClaudePermissionChuckNorris},
	} {
		t.Run(tt.raw, func(t *testing.T) {
			got, err := ParseClaudePermissionMode(tt.raw)
			if err != nil || got != tt.want || !got.Valid() {
				t.Fatalf("ParseClaudePermissionMode(%q) = %q, %v; want %q", tt.raw, got, err, tt.want)
			}
		})
	}
	for _, raw := range []string{"", "bogus", "Yolo", "super_yolo", "chuck norris"} {
		t.Run("invalid "+raw, func(t *testing.T) {
			got, err := ParseClaudePermissionMode(raw)
			if err == nil || got != "" {
				t.Fatalf("ParseClaudePermissionMode(%q) = %q, %v; want error", raw, got, err)
			}
			for _, name := range []string{"yolo", "super-yolo", "chuck-norris"} {
				if !strings.Contains(err.Error(), name) {
					t.Fatalf("error %q must name %q", err, name)
				}
			}
		})
	}
	if ClaudePermissionMode("").Valid() {
		t.Fatal("empty mode must not be Valid")
	}
}
