package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func runReviewStopHookEventTest(t *testing.T, event, sessionID, cwd string) (stdout, stderr bytes.Buffer) {
	t.Helper()
	payload, err := json.Marshal(map[string]any{"session_id": sessionID, "cwd": cwd, "hook_event_name": event})
	if err != nil {
		t.Fatal(err)
	}
	if err := runReviewStopHook([]string{"--agent", "claude-code"}, strings.NewReader(string(payload)), &stdout, &stderr); err != nil {
		t.Fatalf("%s run: %v\nstderr: %s", event, err, stderr.String())
	}
	return stdout, stderr
}

func writeTestSessionGrant(t *testing.T, home, sessionID string, pid int) string {
	t.Helper()
	path := reviewSessionGrantPath(home, sessionID)
	if err := writeReviewSessionGrant(path, reviewSessionGrantRecord{Schema: reviewSessionGrantSchema, ClaudePID: pid, GitCommonDirs: []string{"/repo/.git"}}); err != nil {
		t.Fatal(err)
	}
	return path
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// deadTestPID returns a PID that is no longer alive.
func deadTestPID(t *testing.T) int {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^$")
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	return cmd.Process.Pid
}

func TestReviewStopHookSessionEndRemovesOnlyThatSessionsGrant(t *testing.T) {
	home := reviewModeHome(t)
	mine := writeTestSessionGrant(t, home, "sess-end", os.Getpid())
	other := writeTestSessionGrant(t, home, "sess-other", os.Getpid())

	stdout, stderr := runReviewStopHookEventTest(t, "SessionEnd", "sess-end", t.TempDir())
	if stdout.Len() != 0 || stderr.Len() != 0 {
		t.Fatalf("SessionEnd must be silent, got stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
	if exists(mine) {
		t.Fatal("SessionEnd did not remove the session's grant")
	}
	if !exists(other) {
		t.Fatal("SessionEnd removed another session's grant")
	}
}

func TestReviewStopHookSessionEndInvalidSessionIDIsNoOp(t *testing.T) {
	home := reviewModeHome(t)
	other := writeTestSessionGrant(t, home, "sess-keep", os.Getpid())

	for _, id := range []string{"", "../sess-keep", "../../x", "a/b"} {
		stdout, stderr := runReviewStopHookEventTest(t, "SessionEnd", id, t.TempDir())
		if stdout.Len() != 0 || stderr.Len() != 0 {
			t.Fatalf("invalid id %q must be silent, got stdout=%q stderr=%q", id, stdout.String(), stderr.String())
		}
	}
	if !exists(other) {
		t.Fatal("invalid session id removed a grant")
	}
}

func TestReviewStopHookSessionStartPrunesDeadSessionsAndKeepsCurrent(t *testing.T) {
	home := reviewModeHome(t)
	dead := writeTestSessionGrant(t, home, "sess-dead", deadTestPID(t))
	alive := writeTestSessionGrant(t, home, "sess-alive", os.Getpid())
	// The current session's record is kept even when its recorded PID is gone
	// (claude --resume must keep the grant).
	current := writeTestSessionGrant(t, home, "sess-current", deadTestPID(t))

	// A non-repository cwd still prunes: pruning does not depend on a candidate.
	stdout, stderr := runReviewStopHookEventTest(t, "SessionStart", "sess-current", t.TempDir())
	if stdout.Len() != 0 || stderr.Len() != 0 {
		t.Fatalf("SessionStart must be silent, got stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
	if exists(dead) {
		t.Fatal("SessionStart did not prune the dead session's grant")
	}
	if !exists(alive) {
		t.Fatal("SessionStart pruned a live session's grant")
	}
	if !exists(current) {
		t.Fatal("SessionStart pruned the current session's grant")
	}
}
