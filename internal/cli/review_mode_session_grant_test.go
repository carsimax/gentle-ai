package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

const sessionGrantStatusLine = "  session grant: reviews allowed for this session\n"

func runReviewModeForTest(t *testing.T, args ...string) string {
	t.Helper()
	var out bytes.Buffer
	if err := RunReviewMode(args, &out); err != nil {
		t.Fatalf("RunReviewMode(%v) error = %v", args, err)
	}
	return out.String()
}

func grantForTest(t *testing.T, sessionID, repo string) string {
	t.Helper()
	dir, err := reviewSessionGrantGitCommonDir(context.Background(), repo)
	if err != nil {
		t.Fatal(err)
	}
	if err := recordReviewSessionGrant(sessionID, dir); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestReviewModeStatusShowsSessionGrantOnlyForMatchingSessionAndRepo(t *testing.T) {
	reviewModeHome(t)
	repo := initReviewCLIRepo(t)
	other := initReviewCLIRepo(t)
	otherNoGrant := runReviewModeForTest(t, "status", "--cwd", other)
	baselineText := runReviewModeForTest(t, "status", "--cwd", repo)
	baselineJSON := runReviewModeForTest(t, "status", "--cwd", repo, "--json")

	grantForTest(t, "sess-1", repo)

	// No session id: byte-identical, even with a record on disk.
	if got := runReviewModeForTest(t, "status", "--cwd", repo); got != baselineText {
		t.Fatalf("no session id changed text status:\n%q\n%q", got, baselineText)
	}
	// Other session: byte-identical.
	t.Setenv("CLAUDE_CODE_SESSION_ID", "sess-2")
	if got := runReviewModeForTest(t, "status", "--cwd", repo); got != baselineText {
		t.Fatalf("other session changed text status: %q", got)
	}
	// Matching session, other repo: byte-identical.
	t.Setenv("CLAUDE_CODE_SESSION_ID", "sess-1")
	otherBaseline := runReviewModeForTest(t, "status", "--cwd", other)
	if otherBaseline != otherNoGrant {
		t.Fatalf("other repo status changed:\n%q\n%q", otherBaseline, otherNoGrant)
	}

	text := runReviewModeForTest(t, "status", "--cwd", repo)
	if text != baselineText+sessionGrantStatusLine {
		t.Fatalf("text status = %q, want baseline + grant line", text)
	}
	var decoded map[string]any
	if err := json.Unmarshal([]byte(runReviewModeForTest(t, "status", "--cwd", repo, "--json")), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["session_grant"] != "reviews allowed for this session" {
		t.Fatalf("json session_grant = %v", decoded["session_grant"])
	}
	// JSON without the grant is byte-identical to the baseline.
	t.Setenv("CLAUDE_CODE_SESSION_ID", "")
	if got := runReviewModeForTest(t, "status", "--cwd", repo, "--json"); got != baselineJSON {
		t.Fatalf("json without session changed:\n%s\n%s", got, baselineJSON)
	}
}

func TestReviewModeForgetSessionRemovesOnlyThisRepository(t *testing.T) {
	home := reviewModeHome(t)
	repo := initReviewCLIRepo(t)
	other := initReviewCLIRepo(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "sess-1")
	repoDir := grantForTest(t, "sess-1", repo)
	otherDir := grantForTest(t, "sess-1", other)

	out := runReviewModeForTest(t, "forget-session", "--cwd", repo)
	if !strings.Contains(out, "forgot") {
		t.Fatalf("forget output = %q", out)
	}
	if hasReviewSessionGrant(home, "sess-1", repoDir) {
		t.Fatal("grant for this repo survived forget-session")
	}
	if !hasReviewSessionGrant(home, "sess-1", otherDir) {
		t.Fatal("forget-session removed another repository's grant")
	}
}

func TestReviewModeForgetSessionNoGrantIsNoOp(t *testing.T) {
	reviewModeHome(t)
	repo := initReviewCLIRepo(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "sess-1")
	out := runReviewModeForTest(t, "forget-session", "--cwd", repo)
	if !strings.Contains(out, "no session grant") {
		t.Fatalf("no-grant output = %q", out)
	}
}

func TestReviewModeForgetSessionWithoutSessionIDIsNoOp(t *testing.T) {
	home := reviewModeHome(t)
	repo := initReviewCLIRepo(t)
	dir := grantForTest(t, "sess-1", repo)
	out := runReviewModeForTest(t, "forget-session", "--cwd", repo)
	if !strings.Contains(out, "no session grant") {
		t.Fatalf("no-session output = %q", out)
	}
	if !hasReviewSessionGrant(home, "sess-1", dir) {
		t.Fatal("forget without a session id removed a grant")
	}
}

func TestReviewModeHelpListsForgetSession(t *testing.T) {
	if out := runReviewModeForTest(t, "help"); !strings.Contains(out, "forget-session") {
		t.Fatalf("help = %q", out)
	}
}

func TestReviewModeForgetSessionOutsideRepositoryIsNoOp(t *testing.T) {
	reviewModeHome(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "sess-1")
	out := runReviewModeForTest(t, "forget-session", "--cwd", t.TempDir())
	if out != "no session grant to forget\n" {
		t.Fatalf("outside-repo output = %q", out)
	}
}
