// Package claudeguard classifies Bash commands for the Claude Code PreToolUse
// hook used by the yolo permission mode. Classification is lexical: it
// splits a command into segments and inspects each segment's words. It is a
// guard against accidents, not a sandbox.
package claudeguard

import (
	"regexp"
	"strings"
)

// Decision is the guard verdict for a command.
type Decision string

const (
	None Decision = ""
	Ask  Decision = "ask"
	Deny Decision = "deny"
)

// dataCommands only read or print their arguments; text after them never
// triggers the guard.
var dataCommands = map[string]bool{
	"grep": true, "rg": true, "echo": true, "printf": true, "cat": true,
	"head": true, "tail": true, "jq": true, "wc": true,
}

// wrappers run the command that follows them.
var wrappers = map[string]bool{
	"sudo": true, "env": true, "command": true, "nohup": true, "time": true,
	"exec": true, "xargs": true, "nice": true,
}

// shellKeywords may precede a command inside compound statements.
var shellKeywords = map[string]bool{
	"then": true, "do": true, "else": true, "if": true, "while": true,
	"until": true, "!": true, "{": true, "}": true,
}

var envAssignment = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)

// Classify returns the strongest decision for command and a human-readable
// reason. A deny in any segment wins over an ask.
func Classify(command string) (Decision, string) {
	return classify(command, 0)
}

func classify(command string, depth int) (Decision, string) {
	best, bestReason := None, ""
	for _, words := range splitSegments(command) {
		decision, reason := classifySegment(words, depth)
		if decision == Deny {
			return Deny, reason
		}
		if decision == Ask && best == None {
			best, bestReason = Ask, reason
		}
	}
	return best, bestReason
}

// splitSegments splits on &&, ||, ;, |, &, newlines and parentheses outside
// quotes, returning each segment as unquoted words.
func splitSegments(command string) [][]string {
	var segments [][]string
	var words []string
	var word strings.Builder
	inWord := false
	flushWord := func() {
		if inWord {
			words = append(words, word.String())
			word.Reset()
			inWord = false
		}
	}
	flushSegment := func() {
		flushWord()
		if len(words) > 0 {
			segments = append(segments, words)
			words = nil
		}
	}
	runes := []rune(command)
	for i := 0; i < len(runes); i++ {
		c := runes[i]
		switch {
		case c == '\\' && i+1 < len(runes):
			i++
			word.WriteRune(runes[i])
			inWord = true
		case c == '\'':
			inWord = true
			for i++; i < len(runes) && runes[i] != '\''; i++ {
				word.WriteRune(runes[i])
			}
		case c == '"':
			inWord = true
			for i++; i < len(runes) && runes[i] != '"'; i++ {
				if runes[i] == '\\' && i+1 < len(runes) {
					i++
				}
				word.WriteRune(runes[i])
			}
		case c == ' ' || c == '\t' || c == '\r':
			flushWord()
		case c == '\n' || c == ';' || c == '|' || c == '&' || c == '(' || c == ')':
			flushSegment()
		default:
			word.WriteRune(c)
			inWord = true
		}
	}
	flushSegment()
	return segments
}

func baseName(word string) string {
	if i := strings.LastIndex(word, "/"); i >= 0 {
		return word[i+1:]
	}
	return word
}

func classifySegment(words []string, depth int) (Decision, string) {
	i := 0
	for i < len(words) {
		word := words[i]
		switch {
		case envAssignment.MatchString(word), shellKeywords[word]:
			i++
		case wrappers[baseName(word)]:
			wrapper := baseName(word)
			i++
			for i < len(words) && (strings.HasPrefix(words[i], "-") || envAssignment.MatchString(words[i])) {
				// sudo -u/-g and xargs -n/-I take a value.
				takesValue := (wrapper == "sudo" && (words[i] == "-u" || words[i] == "-g")) ||
					(wrapper == "xargs" && (words[i] == "-n" || words[i] == "-I" || words[i] == "-P"))
				i++
				if takesValue && i < len(words) {
					i++
				}
			}
		default:
			return classifyCommand(baseName(word), words[i+1:], depth)
		}
	}
	return None, ""
}

func classifyCommand(name string, args []string, depth int) (Decision, string) {
	if dataCommands[name] {
		return None, ""
	}
	switch name {
	case "bash", "sh", "zsh":
		if depth < 3 {
			for i, arg := range args {
				if strings.HasPrefix(arg, "-") && strings.Contains(arg, "c") && i+1 < len(args) {
					return classify(args[i+1], depth+1)
				}
			}
		}
	case "rm":
		for _, arg := range args {
			if arg == "--" {
				break
			}
			if arg == "--recursive" || (strings.HasPrefix(arg, "-") && !strings.HasPrefix(arg, "--") && strings.ContainsAny(arg, "rR")) {
				return Ask, "recursive rm can delete whole directory trees"
			}
		}
	case "find":
		for _, arg := range args {
			if arg == "-delete" {
				return Ask, "find -delete removes every match"
			}
		}
	case "psql", "mysql", "mariadb", "sqlite3":
		return classifySQL(args)
	case "git":
		return classifyGit(args)
	case "npm", "pnpm", "yarn":
		for _, arg := range args {
			if strings.HasPrefix(arg, "-") {
				continue
			}
			if arg == "publish" {
				return Ask, name + " publish releases a package"
			}
			break
		}
	}
	return None, ""
}

var (
	sqlDrop     = regexp.MustCompile(`\bdrop\s+(table|database|schema|index|view|column|user|role)\b`)
	sqlTruncate = regexp.MustCompile(`\btruncate\b`)
	sqlDelete   = regexp.MustCompile(`\bdelete\s+from\b`)
	sqlWhere    = regexp.MustCompile(`\bwhere\b`)
)

func classifySQL(args []string) (Decision, string) {
	for _, arg := range args {
		text := strings.ToLower(arg)
		if sqlDrop.MatchString(text) {
			return Ask, "SQL DROP destroys schema objects"
		}
		if sqlTruncate.MatchString(text) {
			return Ask, "SQL TRUNCATE removes every row"
		}
		for _, statement := range strings.Split(text, ";") {
			if sqlDelete.MatchString(statement) && !sqlWhere.MatchString(statement) {
				return Ask, "SQL DELETE without WHERE removes every row"
			}
		}
	}
	return None, ""
}

// gitGlobalOptionsWithValue are git options that consume the next word.
var gitGlobalOptionsWithValue = map[string]bool{
	"-C": true, "-c": true, "--git-dir": true, "--work-tree": true, "--namespace": true,
}

func classifyGit(args []string) (Decision, string) {
	i := 0
	for i < len(args) && strings.HasPrefix(args[i], "-") {
		if gitGlobalOptionsWithValue[args[i]] {
			i++
		}
		i++
	}
	if i >= len(args) {
		return None, ""
	}
	sub, rest := args[i], args[i+1:]
	hasFlag := func(long string, shorts string) bool {
		for _, arg := range rest {
			if arg == "--" {
				break
			}
			if arg == long || strings.HasPrefix(arg, long+"=") {
				return true
			}
			if shorts != "" && strings.HasPrefix(arg, "-") && !strings.HasPrefix(arg, "--") && strings.ContainsAny(arg, shorts) {
				return true
			}
		}
		return false
	}
	switch sub {
	case "reset":
		if hasFlag("--hard", "") {
			return Deny, "git reset --hard discards uncommitted work"
		}
	case "clean":
		if hasFlag("--force", "f") {
			return Deny, "git clean -f deletes untracked files"
		}
	case "push":
		if hasFlag("--force", "f") || hasFlag("--force-with-lease", "") || hasFlag("--force-if-includes", "") {
			return Deny, "force push rewrites remote history"
		}
		for _, arg := range rest {
			if strings.HasPrefix(arg, "+") && len(arg) > 1 {
				return Deny, "a +ref refspec force pushes"
			}
		}
	case "branch":
		for _, arg := range rest {
			if arg == "-D" {
				return Ask, "git branch -D deletes a branch even if unmerged"
			}
		}
	case "checkout":
		for _, arg := range rest {
			if arg == "--" {
				return Ask, "git checkout -- discards working tree changes"
			}
		}
	case "restore":
		return Ask, "git restore discards changes"
	case "stash":
		if len(rest) > 0 && (rest[0] == "drop" || rest[0] == "clear") {
			return Ask, "git stash " + rest[0] + " deletes stashed work"
		}
	}
	return None, ""
}
