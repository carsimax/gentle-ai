package claudeguard

import "testing"

func TestVerifierProbes(t *testing.T) {
	for _, tt := range []struct {
		command string
		want    Decision
	}{
		{`git commit -m "x" && git push -u origin feat`, None},
		{`gh pr create --fill`, None},
		{`rm file.txt`, None},
		{`grep -r "rm -rf" .`, None},
		{`echo "git reset --hard"`, None},
		{`git push origin main`, None},
		{`git push origin HEAD:main`, None},
		{`git push --follow-tags`, None},
		{`git commit -m "remove rm -rf usage"`, None},
		{`npm run publish`, None},
		{`git branch -d x`, None},
		{`psql -c "DELETE FROM t WHERE id=1"`, None},
		{`rm -i a`, None},
		{"cat <<EOF\nrm -rf x\nEOF", None},
		{"cat <<'EOF'\nrm -rf x\nEOF", None},
		{"cat <<-EOF\n\trm -rf x\n\tEOF", None},
		{"cat <<EOF\nrm -rf x\nEOF\nls", None},
		{`rm -rf build`, Ask},
		{`rm -r -f x`, Ask},
		{`rm -fr x`, Ask},
		{`/bin/rm -rf x`, Ask},
		{`find . -delete`, Ask},
		{`psql -c "DROP TABLE t"`, Ask},
		{`psql -c "DELETE FROM t"`, Ask},
		{`mysql -e "drop database x"`, Ask},
		{`git branch -D x`, Ask},
		{`git stash clear`, Ask},
		{`git checkout -- f`, Ask},
		{`git restore f`, Ask},
		{`npm publish`, Ask},
		{`yarn publish`, Ask},
		{`sudo rm -rf x`, Ask},
		{`bash -c "rm -rf x"`, Ask},
		{`cd a && rm -rf b`, Ask},
		{`FOO=1 rm -rf x`, Ask},
		{`echo x | xargs rm -rf`, Ask},
		{`echo $(rm -rf x)`, Ask},
		{"echo `rm -rf x`", Ask},
		{"find . -name x -exec rm -rf {} \\;", Ask},
		{"find . -name x -execdir rm -rf {} \\;", Ask},
		{`timeout 5 rm -rf x`, Ask},
		{`doas rm -rf x`, Ask},
		{`echo "rm -rf x" | sh`, Ask},
		{`echo "rm -rf x" | bash`, Ask},
		{`npm --workspace x publish`, Ask},
		{`npm -w x publish`, Ask},
		{`pnpm --filter x publish`, Ask},
		{"sh <<EOF\nrm -rf x\nEOF", Ask},
		{"bash <<EOF\nls\nEOF", Ask},
		{`git reset --hard`, Deny},
		{`git -C repo reset --hard HEAD~1`, Deny},
		{`git push -f`, Deny},
		{`git push origin main --force`, Deny},
		{`git push --force-with-lease`, Deny},
		{`git push origin +main`, Deny},
		{`git clean -fdx`, Deny},
		{`git clean -xdf`, Deny},
		{`git -c core.x=1 push -f`, Deny},
		{`sh -lc "git reset --hard"`, Deny},
		{`rm -rf x && git push -f`, Deny},
	} {
		t.Run(tt.command, func(t *testing.T) {
			if got, reason := Classify(tt.command); got != tt.want {
				t.Fatalf("Classify(%q) = %q (%s); want %q", tt.command, got, reason, tt.want)
			}
		})
	}
}

func TestHereStringIsNotAHeredoc(t *testing.T) {
	for _, tt := range []struct {
		command string
		want    Decision
	}{
		{"cat <<< \"x\"\nrm -rf y", Ask},
		{"cat <<< x", None},
		{"cat <<< x\nls", None},
		{"cat <<EOF\nrm -rf x\nEOF", None},
	} {
		if got, reason := Classify(tt.command); got != tt.want {
			t.Fatalf("Classify(%q) = %q (%s); want %q", tt.command, got, reason, tt.want)
		}
	}
}
