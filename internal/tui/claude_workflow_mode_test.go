package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/gentleman-programming/gentle-ai/v5/internal/model"
	"github.com/gentleman-programming/gentle-ai/v5/internal/state"
	"github.com/gentleman-programming/gentle-ai/v5/internal/system"
)

func claudePickerModel() Model {
	m := NewModel(system.DetectionResult{}, "dev")
	m.Screen = ScreenClaudeModelPicker
	m.Selection.Agents = []model.AgentID{model.AgentClaudeCode}
	return m
}

func pressW(m Model) Model {
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'w'}})
	return updated.(Model)
}

func TestClaudePickerShowsWorkflowLineAndHelp(t *testing.T) {
	m := claudePickerModel()
	view := m.View()
	for _, want := range []string{"Workflow: organic — the orchestrator may implement inline", "w: workflow mode"} {
		if !strings.Contains(view, want) {
			t.Fatalf("view missing %q:\n%s", want, view)
		}
	}
}

func TestClaudePickerShowsPersistedWorkflowMode(t *testing.T) {
	m := NewModel(system.DetectionResult{}, "dev", state.InstallState{ClaudeOrchestratorMode: model.ClaudeOrchestratorFullDelegation})
	m.Screen = ScreenClaudeModelPicker
	if !strings.Contains(m.View(), "Workflow: full delegation — every change goes to gentle-ai-worker") {
		t.Fatalf("persisted mode not shown:\n%s", m.View())
	}
}

func TestClaudePickerWTogglesWorkflowMode(t *testing.T) {
	m := pressW(claudePickerModel())
	if m.Selection.ClaudeOrchestratorMode != model.ClaudeOrchestratorFullDelegation {
		t.Fatalf("mode = %q, want full-delegation", m.Selection.ClaudeOrchestratorMode)
	}
	if !strings.Contains(m.View(), "Workflow: full delegation") {
		t.Fatalf("view not updated:\n%s", m.View())
	}
	if m.Screen != ScreenClaudeModelPicker {
		t.Fatalf("screen = %v", m.Screen)
	}
	m = pressW(m)
	if m.Selection.ClaudeOrchestratorMode != model.ClaudeOrchestratorOrganic {
		t.Fatalf("mode = %q, want explicit organic", m.Selection.ClaudeOrchestratorMode)
	}
}

func TestClaudePickerWFromPersistedFullDelegationChoosesOrganic(t *testing.T) {
	m := NewModel(system.DetectionResult{}, "dev", state.InstallState{ClaudeOrchestratorMode: model.ClaudeOrchestratorFullDelegation})
	m.Screen = ScreenClaudeModelPicker
	m = pressW(m)
	if m.Selection.ClaudeOrchestratorMode != model.ClaudeOrchestratorOrganic {
		t.Fatalf("mode = %q, want organic", m.Selection.ClaudeOrchestratorMode)
	}
}

func TestClaudePickerConfigureModelsSyncCarriesChosenMode(t *testing.T) {
	m := claudePickerModel()
	m.ModelConfigMode = true
	m = pressW(m)
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // balanced preset
	got := updated.(Model)
	if got.PendingSyncOverrides == nil {
		t.Fatal("no sync overrides queued")
	}
	if got.PendingSyncOverrides.ClaudeOrchestratorMode != model.ClaudeOrchestratorFullDelegation {
		t.Fatalf("override mode = %q", got.PendingSyncOverrides.ClaudeOrchestratorMode)
	}
}

func TestClaudePickerConfigureModelsWithoutWLeavesModeUnset(t *testing.T) {
	m := claudePickerModel()
	m.ModelConfigMode = true
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	got := updated.(Model)
	if got.PendingSyncOverrides == nil || got.PendingSyncOverrides.ClaudeOrchestratorMode != "" {
		t.Fatalf("overrides = %+v, want empty mode", got.PendingSyncOverrides)
	}
	if got.Selection.ClaudeOrchestratorMode != "" {
		t.Fatalf("selection mode = %q, want empty", got.Selection.ClaudeOrchestratorMode)
	}
}

func TestClaudePickerInstallFlowKeepsChosenModeInSelection(t *testing.T) {
	m := claudePickerModel()
	m = pressW(m)
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if got := updated.(Model).Selection.ClaudeOrchestratorMode; got != model.ClaudeOrchestratorFullDelegation {
		t.Fatalf("mode after confirming preset = %q", got)
	}
}
