package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReviewSessionGrantStoreRoundTrip(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("CLAUDE_PID", "")

	if hasReviewSessionGrant(home, "s1", "/a/.git") {
		t.Fatal("empty store reported a grant")
	}
	if err := recordReviewSessionGrant("s1", "/b/.git"); err != nil {
		t.Fatal(err)
	}
	if err := recordReviewSessionGrant("s1", "/a/.git"); err != nil {
		t.Fatal(err)
	}
	if err := recordReviewSessionGrant("s1", "/a/.git"); err != nil {
		t.Fatal(err)
	}
	record, ok, err := readReviewSessionGrant(reviewSessionGrantPath(home, "s1"))
	if err != nil || !ok || len(record.GitCommonDirs) != 2 || record.GitCommonDirs[0] != "/a/.git" || record.ClaudePID != 0 {
		t.Fatalf("record = %#v ok=%v err=%v", record, ok, err)
	}
	if !hasReviewSessionGrant(home, "s1", "/a/.git") || hasReviewSessionGrant(home, "s2", "/a/.git") || hasReviewSessionGrant(home, "s1", "/c/.git") {
		t.Fatal("grant lookup crossed a session or repository")
	}
	if err := recordReviewSessionGrant("bad id", "/a/.git"); err == nil {
		t.Fatal("invalid session id was recorded")
	}

	forgot, err := forgetReviewSessionGrant(home, "s1", "/a/.git")
	if err != nil || !forgot || hasReviewSessionGrant(home, "s1", "/a/.git") || !hasReviewSessionGrant(home, "s1", "/b/.git") {
		t.Fatalf("forget one repository: forgot=%v err=%v", forgot, err)
	}
	if forgot, err := forgetReviewSessionGrant(home, "s1", "/a/.git"); err != nil || forgot {
		t.Fatalf("second forget = %v, %v", forgot, err)
	}
	if forgot, err := forgetReviewSessionGrant(home, "s1", "/b/.git"); err != nil || !forgot {
		t.Fatalf("forget last repository = %v, %v", forgot, err)
	}
	if _, err := os.Stat(reviewSessionGrantPath(home, "s1")); !os.IsNotExist(err) {
		t.Fatalf("empty record was kept: %v", err)
	}
	if err := removeReviewSessionGrant(home, "s1"); err != nil {
		t.Fatalf("removing a missing record: %v", err)
	}
}

func TestReviewSessionGrantRemoveDeletesWholeRecord(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	if err := recordReviewSessionGrant("s1", "/a/.git"); err != nil {
		t.Fatal(err)
	}
	if err := removeReviewSessionGrant(home, "s1"); err != nil {
		t.Fatal(err)
	}
	if hasReviewSessionGrant(home, "s1", "/a/.git") {
		t.Fatal("record survived removal")
	}
}

func TestReviewSessionGrantPruneRemovesOnlyDeadForeignSessions(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("CLAUDE_PID", "2147483646") // not a live process
	if err := recordReviewSessionGrant("dead", "/a/.git"); err != nil {
		t.Fatal(err)
	}
	if err := recordReviewSessionGrant("current", "/a/.git"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAUDE_PID", "")
	if err := recordReviewSessionGrant("nopid", "/a/.git"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAUDE_PID", itoaPID(os.Getpid()))
	if err := recordReviewSessionGrant("alive", "/a/.git"); err != nil {
		t.Fatal(err)
	}

	if err := pruneReviewSessionGrants(home, "current"); err != nil {
		t.Fatal(err)
	}
	for session, want := range map[string]bool{"dead": false, "current": true, "nopid": true, "alive": true} {
		if _, err := os.Stat(reviewSessionGrantPath(home, session)); (err == nil) != want {
			t.Fatalf("session %q kept=%v, want %v", session, err == nil, want)
		}
	}
	// Pruning an absent store is a no-op.
	if err := pruneReviewSessionGrants(filepath.Join(home, "missing"), "x"); err != nil {
		t.Fatal(err)
	}
}

func TestCurrentClaudeReviewSessionIDValidates(t *testing.T) {
	for value, want := range map[string]bool{"abc-123_X.y": true, "": false, "a b": false, "a/b": false} {
		t.Setenv("CLAUDE_CODE_SESSION_ID", value)
		if got, ok := currentClaudeReviewSessionID(); ok != want || (ok && got != value) {
			t.Fatalf("%q => %q, %v", value, got, ok)
		}
	}
}

func itoaPID(pid int) string {
	digits := []byte{}
	for pid > 0 {
		digits = append([]byte{byte('0' + pid%10)}, digits...)
		pid /= 10
	}
	return string(digits)
}
