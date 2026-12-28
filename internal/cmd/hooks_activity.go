package cmd

// Activity is what a session is doing now, for the factory floor: a kind and a
// time. A command, path, prompt or any other payload text never reaches the
// file. The hooks that write it run on every tool call, so writing is one small
// file, no process, and every failure is silent.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/2found/2build/internal/identity"
)

const (
	activityThrottle = 10 * time.Second
	activityMaxAge   = 120 * time.Minute
)

type activityRecord struct {
	V    int    `json:"v"`
	Kind string `json:"kind"`
	At   string `json:"at"`
}

func activityDir() string { return filepath.Join(identity.BabysitHome(), "activity") }

// recordActivity writes ~/.babysit/activity/<session key>.json, unless it
// already holds this kind and is under 10 s old.
func recordActivity(sessionKey, kind string, now time.Time) {
	defer func() { _ = recover() }()
	// The key becomes a filename, so it follows the session id rule.
	if kind == "" || sessionKey == "" || sessionKey == "." || sessionKey == ".." || !sessionIDRe.MatchString(sessionKey) {
		return
	}
	dir := activityDir()
	file := filepath.Join(dir, sessionKey+".json")
	if b, err := os.ReadFile(file); err == nil {
		var prior activityRecord
		if json.Unmarshal(b, &prior) == nil && prior.Kind == kind {
			if at, err := time.Parse(time.RFC3339, prior.At); err == nil {
				if age := now.Sub(at); age >= 0 && age < activityThrottle {
					return
				}
			}
		}
	}
	b, err := json.Marshal(activityRecord{V: 1, Kind: kind, At: now.UTC().Format(time.RFC3339)})
	if err != nil || os.MkdirAll(dir, 0o755) != nil {
		return
	}
	tmp, err := os.CreateTemp(dir, ".activity.*")
	if err != nil {
		return
	}
	_, werr := tmp.Write(b)
	if cerr := tmp.Close(); werr != nil || cerr != nil || os.Rename(tmp.Name(), file) != nil {
		_ = os.Remove(tmp.Name())
	}
}

// sweepStaleActivity removes activity files, and temp files a killed hook left,
// older than the session window.
func sweepStaleActivity(now time.Time) {
	dir := activityDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.Type().IsRegular() {
			continue
		}
		if info, err := e.Info(); err == nil && now.Sub(info.ModTime()) > activityMaxAge {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

// payloadSessionKey is the session file name a hook payload belongs to, or ""
// without a safe id. jq -r printed scalars verbatim, so a numeric id counts.
func payloadSessionKey(body map[string]any) string {
	sid := jsonScalar(body["session_id"])
	if sid == "" {
		sid = jsonScalar(body["sessionId"])
	}
	if sid == "" || sid == "." || sid == ".." || !sessionIDRe.MatchString(sid) {
		return ""
	}
	return sessionPrefix(body) + "-" + sid
}

func payloadString(body map[string]any, keys ...string) string {
	for _, k := range keys {
		if s, ok := body[k].(string); ok && s != "" {
			return s
		}
	}
	return ""
}

// isShellTool names the shell tool of Claude, Codex, OMP ("bash") and Grok.
func isShellTool(tool string) bool {
	t := strings.ToLower(tool)
	return t == "bash" || t == "run_terminal_command"
}

// activityKind maps a tool call to a kind; "" means do not record. The names are
// Claude's and Codex's, Grok's native ones and OMP's, compared without case.
func activityKind(tool, command string) string {
	if isShellTool(tool) {
		return shellKind(command)
	}
	switch strings.ToLower(tool) {
	case "edit", "write", "multiedit", "notebookedit", "apply_patch", "search_replace", "hashline_edit", "ast_edit":
		return "edit"
	case "read", "grep", "glob", "read_file", "hashline_read", "list_dir", "find", "lsp", "ast_grep":
		return "read"
	case "webfetch", "websearch", "web_fetch", "web_search":
		return "browse"
	case "task", "agent", "spawn_agent", "spawn_subagent":
		return "think"
	case "eval", "debug":
		return "run"
	}
	return ""
}

var (
	shellCdRe     = regexp.MustCompile(`^cd(?:\s+(?:"[^"]*"|'[^']*'|[^\s;&|]+))?\s*(?:&&|;|\n)\s*`)
	shellAssignRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=(?:"[^"]*"|'[^']*'|\$\([^)]*\)|[^\s"';&|]*)(?:\s*(?:&&|;|\n)\s*|\s+)`)
)

// shellKind looks at the first words of a command, after any leading `cd … &&`
// and `VAR=…`. It is a label for a picture, not a shell parser.
func shellKind(command string) string {
	rest := strings.TrimSpace(command)
	if rest == "" {
		return ""
	}
	for {
		loc := shellCdRe.FindStringIndex(rest)
		if loc == nil {
			loc = shellAssignRe.FindStringIndex(rest)
		}
		if loc == nil {
			break
		}
		rest = rest[loc[1]:]
	}
	words := firstCommandWords(rest)
	if len(words) > 0 && (words[0] == "npx" || words[0] == "bunx") {
		words = words[1:]
	}
	if len(words) == 0 {
		return "run"
	}
	name, args := filepath.Base(words[0]), words[1:]
	arg := func(i int) string {
		if i < len(args) {
			return args[i]
		}
		return ""
	}
	has := func(match func(string) bool) bool {
		for _, a := range args {
			if match(a) {
				return true
			}
		}
		return false
	}
	switch name {
	case "go-test.sh", "pytest", "vitest", "jest":
		return "test"
	case "go", "cargo", "playwright":
		if arg(0) == "test" {
			return "test"
		}
	case "python", "python3":
		if arg(0) == "-m" && arg(1) == "pytest" {
			return "test"
		}
	case "npm", "pnpm", "yarn", "bun":
		if has(func(a string) bool { return strings.HasPrefix(a, "test") }) {
			return "test"
		}
	case "xcodebuild":
		if has(func(a string) bool { return a == "test" }) {
			return "test"
		}
	case "agent-browser":
		return "browse"
	case "rg", "grep", "ls", "cat", "head", "tail", "find":
		return "read"
	case "sed":
		if arg(0) == "-n" {
			return "read"
		}
	case "git":
		i := 0
		for arg(i) == "-C" || arg(i) == "-c" || arg(i) == "--no-pager" {
			if arg(i) != "--no-pager" {
				i++
			}
			i++
		}
		switch arg(i) {
		case "status", "log", "diff", "show":
			return "read"
		}
	}
	return "run"
}

// firstCommandWords is the start of the first simple command: its first line, up
// to a separator, bounded so a long command costs no more than a short one.
func firstCommandWords(command string) []string {
	if len(command) > 1024 {
		command = command[:1024]
	}
	line, _, _ := strings.Cut(command, "\n")
	var words []string
	for _, w := range strings.Fields(line) {
		if w == "&" {
			break
		}
		if i := strings.IndexAny(w, ";|"); i >= 0 || w == "&&" {
			if i > 0 {
				words = append(words, w[:i])
			}
			break
		}
		words = append(words, w)
	}
	return words
}

// toolActivity is what the session-writer records: a finished shell command
// means the agent is thinking, and another tool about to run is its own kind.
// The shell tool's own kind comes from the gate, which already reads it.
func toolActivity(body map[string]any) string {
	tool := payloadString(body, "tool_name", "toolName")
	if tool == "" {
		return ""
	}
	// Grok spells the event "pre_tool_use" in hookEventName.
	event := strings.ToLower(strings.ReplaceAll(payloadString(body, "hook_event_name", "hookEventName"), "_", ""))
	switch {
	case event == "posttooluse" && isShellTool(tool):
		return "think"
	case event == "pretooluse" && !isShellTool(tool):
		return activityKind(tool, "")
	}
	return ""
}

// recordGateActivity records the shell command the gate just let through.
func recordGateActivity(payload []byte) {
	defer func() { _ = recover() }()
	var body map[string]any
	if json.Unmarshal(payload, &body) != nil {
		return
	}
	recordActivity(payloadSessionKey(body), shellKind(gateCommand(body)), time.Now())
}

// recordStopActivity marks a session whose turn ended.
func recordStopActivity(payload []byte) {
	defer func() { _ = recover() }()
	var body map[string]any
	if json.Unmarshal(payload, &body) != nil {
		return
	}
	recordActivity(payloadSessionKey(body), "idle", time.Now())
}
