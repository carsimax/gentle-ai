package claudeguard

import (
	"bytes"
	"strings"
	"testing"
)

func TestClassify(t *testing.T) {
	for _, tt := range []struct {
		name, command string
		want          Decision
	}{
		// ask set
		{"rm -rf", "rm -rf build", Ask},
		{"rm -fr", "rm -fr build", Ask},
		{"rm -r", "rm -r build", Ask},
		{"rm -R", "rm -R build", Ask},
		{"rm --recursive", "rm --recursive build", Ask},
		{"sudo rm -rf", "sudo rm -rf /tmp/x", Ask},
		{"env assignment rm", "FOO=1 rm -rf x", Ask},
		{"env wrapper rm", "env FOO=1 rm -rf x", Ask},
		{"after &&", "cd x && rm -rf y", Ask},
		{"after pipe", "echo y | xargs rm -rf", Ask},
		{"after semicolon", "ls; rm -rf y", Ask},
		{"after newline", "ls\nrm -rf y", Ask},
		{"bash -c", `bash -c "rm -rf y"`, Ask},
		{"find -delete", "find . -name '*.tmp' -delete", Ask},
		{"psql drop", `psql -c "DROP TABLE users"`, Ask},
		{"mysql truncate", `mysql -e "truncate table users"`, Ask},
		{"sqlite3 delete no where", `sqlite3 app.db "DELETE FROM users;"`, Ask},
		{"mariadb drop database", `mariadb -e 'drop database x'`, Ask},
		{"git branch -D", "git branch -D feature", Ask},
		{"git -C branch -D", "git -C repo branch -D feature", Ask},
		{"git checkout --", "git checkout -- file.go", Ask},
		{"git restore", "git restore file.go", Ask},
		{"git stash drop", "git stash drop", Ask},
		{"git stash clear", "git stash clear", Ask},
		{"npm publish", "npm publish", Ask},
		{"pnpm publish", "pnpm publish --access public", Ask},
		{"yarn publish", "yarn publish", Ask},
		// deny set
		{"reset hard", "git reset --hard", Deny},
		{"reset hard ref", "git reset --hard HEAD~1", Deny},
		{"clean -f", "git clean -f", Deny},
		{"clean -fd", "git clean -fd", Deny},
		{"clean --force", "git clean --force", Deny},
		{"push --force", "git push --force origin main", Deny},
		{"push -f", "git push -f origin main", Deny},
		{"push force-with-lease", "git push --force-with-lease", Deny},
		{"push +ref", "git push origin +main", Deny},
		{"deny beats ask", "rm -rf x && git reset --hard", Deny},
		// pass set
		{"commit and push", "git commit -m x && git push -u origin feat", None},
		{"gh pr create", "gh pr create --title x", None},
		{"rm file", "rm file.txt", None},
		{"grep quoted rm", `grep "rm -rf" x`, None},
		{"echo quoted reset", `echo "git reset --hard"`, None},
		{"echo unquoted reset", "echo git reset --hard", None},
		{"cat data", "cat notes.txt | grep rm", None},
		{"clean dry run", "git clean -n", None},
		{"sql with where", `psql -c "DELETE FROM users WHERE id = 1"`, None},
		{"sql select", `psql -c "select * from t"`, None},
		{"git status", "git status", None},
		{"git checkout branch", "git checkout main", None},
		{"git branch -d", "git branch -d done", None},
		{"npm install", "npm install", None},
		{"empty", "", None},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, reason := Classify(tt.command)
			if got != tt.want {
				t.Fatalf("Classify(%q) = %q (%s); want %q", tt.command, got, reason, tt.want)
			}
			if (got == None) != (reason == "") {
				t.Fatalf("Classify(%q) reason = %q for decision %q", tt.command, reason, got)
			}
		})
	}
}

func TestRunEmitsHookContractJSON(t *testing.T) {
	for _, tt := range []struct {
		name, in, wantDecision string
	}{
		{"deny", `{"tool_name":"Bash","tool_input":{"command":"git reset --hard"}}`, "deny"},
		{"ask", `{"tool_name":"Bash","tool_input":{"command":"rm -rf build"}}`, "ask"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := Run(strings.NewReader(tt.in), &out); err != nil {
				t.Fatal(err)
			}
			got := out.String()
			for _, want := range []string{`"hookSpecificOutput"`, `"hookEventName":"PreToolUse"`, `"permissionDecision":"` + tt.wantDecision + `"`, `"permissionDecisionReason":"`} {
				if !strings.Contains(got, want) {
					t.Fatalf("output %q lacks %s", got, want)
				}
			}
			if !strings.HasSuffix(got, "\n") || strings.Count(got, "\n") != 1 {
				t.Fatalf("output must be one JSON line, got %q", got)
			}
		})
	}
}

func TestRunStaysSilentWhenThereIsNoDecision(t *testing.T) {
	for name, in := range map[string]string{
		"pass":          `{"tool_name":"Bash","tool_input":{"command":"git commit -m x"}}`,
		"other tool":    `{"tool_name":"Write","tool_input":{"command":"rm -rf x"}}`,
		"malformed":     `{not json`,
		"empty":         ``,
		"no command":    `{"tool_name":"Bash","tool_input":{}}`,
		"wrong shape":   `{"tool_name":"Bash","tool_input":"rm -rf x"}`,
		"command array": `{"tool_name":"Bash","tool_input":{"command":["rm","-rf","x"]}}`,
	} {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			if err := Run(strings.NewReader(in), &out); err != nil || out.Len() != 0 {
				t.Fatalf("Run = %v, output %q; want silent success", err, out.String())
			}
		})
	}
}

func TestRunAsksWhenHookInputIsTruncated(t *testing.T) {
	big := `{"tool_name":"Bash","tool_input":{"command":"` + strings.Repeat("a", maxHookInput) + `"}}`
	var out bytes.Buffer
	if err := Run(strings.NewReader(big), &out); err != nil {
		t.Fatal(err)
	}
	want := `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"ask","permissionDecisionReason":"gentle-ai yolo mode: hook input too large to inspect"}}` + "\n"
	if out.String() != want {
		t.Fatalf("output = %q; want %q", out.String(), want)
	}
	// Exactly at the limit is not truncated: still silent for a pass command.
	out.Reset()
	exact := `{"tool_name":"Bash","tool_input":{"command":"ls"}}`
	exact += strings.Repeat(" ", maxHookInput-len(exact))
	if err := Run(strings.NewReader(exact), &out); err != nil || out.Len() != 0 {
		t.Fatalf("input of exactly the limit = %v, %q; want silent", err, out.String())
	}
}
