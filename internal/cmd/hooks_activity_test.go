package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

func readActivity(t *testing.T, babysitHome, key string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(babysitHome, "activity", key+".json"))
	if err != nil {
		return ""
	}
	var rec activityRecord
	if err := json.Unmarshal(b, &rec); err != nil {
		t.Fatalf("activity %s: %v\n%s", key, err, b)
	}
	return rec.Kind
}

func TestActivityFileHoldsOnlyKindAndTime(t *testing.T) {
	_, babysitHome := gateEnv(t)
	const secret = "sk-live-FAKESECRET"
	command := "cd /srv/private-project && TOKEN=" + secret + " go test ./internal/billing"
	payload, _ := json.Marshal(map[string]any{
		"session_id": "s1", "cwd": "/srv/private-project",
		"tool_input": map[string]any{"command": command},
	})
	var out, errb bytes.Buffer
	runPreToolGate(payload, &out, &errb)
	runSessionWriter(sessionPayload(t, map[string]any{
		"session_id": "s2", "cwd": t.TempDir(), "tool_name": "Write", "hook_event_name": "PreToolUse",
		"tool_input": map[string]any{"file_path": "/srv/private-project/.env", "content": secret},
	}))

	for key, kind := range map[string]string{"cc-s1": "test", "cc-s2": "edit"} {
		b, err := os.ReadFile(filepath.Join(babysitHome, "activity", key+".json"))
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]any
		if err := json.Unmarshal(b, &fields); err != nil {
			t.Fatal(err)
		}
		var keys []string
		for k := range fields {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		at, _ := fields["at"].(string)
		if _, err := time.Parse(time.RFC3339, at); err != nil || strings.Join(keys, ",") != "at,kind,v" ||
			fields["v"] != float64(1) || fields["kind"] != kind {
			t.Fatalf("%s = %s, want v 1, kind %s, an RFC3339 at and nothing else", key, b, kind)
		}
		for _, leak := range []string{secret, "private-project", "billing", ".env"} {
			if strings.Contains(string(b), leak) {
				t.Fatalf("%s leaks %q: %s", key, leak, b)
			}
		}
	}
}

// The gate's output is a contract with every host: recording activity must not
// change a byte of it, whether or not the file can be written.
func TestGateOutputUnchangedByActivity(t *testing.T) {
	gone := filepath.Join(t.TempDir(), "gone")
	cases := []struct {
		name, stdout, stderr, workdir, command, kind string
	}{
		{name: "pass", command: "go test ./...", stderr: "pre-tool-gate: not a hard-stage command\n", kind: "test"},
		{name: "deny", command: "git push", workdir: gone,
			stdout: `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":` +
				strconv.Quote("pre-tool-gate: cannot inspect working directory "+gone) + "}}\n"},
	}
	for _, writable := range []bool{true, false} {
		for _, c := range cases {
			_, babysitHome := gateEnv(t)
			if !writable {
				// A file where the directory belongs fails every write, even as root.
				mustWrite(t, filepath.Join(babysitHome, "activity"), "x")
			}
			payload, _ := json.Marshal(map[string]any{
				"session_id": "s1", "tool_input": map[string]any{"command": c.command, "workdir": c.workdir},
			})
			var out, errb bytes.Buffer
			runPreToolGate(payload, &out, &errb)
			if out.String() != c.stdout || errb.String() != c.stderr {
				t.Fatalf("%s (writable %v): stdout %q stderr %q", c.name, writable, out.String(), errb.String())
			}
			want := ""
			if writable {
				want = c.kind // a denied command never ran, so it is not recorded
			}
			if got := readActivity(t, babysitHome, "cc-s1"); got != want {
				t.Fatalf("%s (writable %v): activity %q, want %q", c.name, writable, got, want)
			}
		}
	}
}

func TestActivityKind(t *testing.T) {
	tools := map[string]string{
		"Edit": "edit", "Write": "edit", "MultiEdit": "edit", "NotebookEdit": "edit", "apply_patch": "edit",
		"search_replace": "edit", "hashline_edit": "edit", "ast_edit": "edit", "edit": "edit",
		"Read": "read", "Grep": "read", "Glob": "read", "read_file": "read", "list_dir": "read", "find": "read", "lsp": "read",
		"WebFetch": "browse", "WebSearch": "browse", "web_search": "browse",
		"Task": "think", "Agent": "think", "spawn_agent": "think", "spawn_subagent": "think",
		"eval": "run", "TodoWrite": "", "mcp__db__write": "", "": "",
	}
	for tool, want := range tools {
		if got := activityKind(tool, ""); got != want {
			t.Errorf("activityKind(%q) = %q, want %q", tool, got, want)
		}
	}
	commands := map[string]string{
		"": "", "  ": "",
		"go test ./...": "test", "scripts/go-test.sh ./internal/cmd -run X": "test", "./scripts/go-test.sh": "test",
		"pytest -q": "test", "python3 -m pytest tests": "test", "vitest run": "test", "npx vitest": "test",
		"jest": "test", "npx playwright test": "test", "cargo test": "test",
		"npm test": "test", "npm --prefix web test -- src": "test", "pnpm run test:unit": "test",
		"yarn test": "test", "bun test tests/x.ts": "test",
		"xcodebuild -scheme Lohi -destination 'platform=iOS' test": "test",
		"cd web && pnpm test": "test", `cd "a dir" && CI=1 npm test`: "test", "cd a; cd b\ngo test": "test",
		`FOO="a b" BAR=$(date) go test`: "test", "export_x=1; pytest": "test",
		"agent-browser open http://localhost": "browse",
		"rg foo":                              "read", "grep -r x .": "read", "ls": "read", "cat a|head": "read", "head -5 a": "read",
		"tail -f log": "read", "sed -n 1,5p f": "read", "find . -name x": "read",
		"git status": "read", "git log --oneline": "read", "git -C /r diff": "read", "git --no-pager show": "read",
		"sed -i s/a/b/ f": "run", "git push": "run", "go build ./...": "run", "npm install": "run",
		"bun run typecheck && bun run test": "run", "echo go test": "run", "cd web": "run", "make": "run",
		"xcodebuild build": "run", "python3 test.py": "run", "lsof -i": "run",
	}
	for command, want := range commands {
		for _, tool := range []string{"Bash", "run_terminal_command", "bash"} {
			if got := activityKind(tool, command); got != want {
				t.Errorf("activityKind(%q, %q) = %q, want %q", tool, command, got, want)
			}
		}
	}
}

func TestActivityThrottle(t *testing.T) {
	_, babysitHome := gateEnv(t)
	file := filepath.Join(babysitHome, "activity", "cc-s1.json")
	start := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	at := func() string {
		t.Helper()
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	recordActivity("cc-s1", "read", start)
	first := at()
	recordActivity("cc-s1", "read", start.Add(9*time.Second))
	if at() != first {
		t.Fatalf("same kind under 10 s rewrote: %s", at())
	}
	recordActivity("cc-s1", "edit", start.Add(9*time.Second))
	if !strings.Contains(at(), `"kind":"edit","at":"2026-01-02T03:04:14Z"`) {
		t.Fatalf("new kind not written: %s", at())
	}
	recordActivity("cc-s1", "edit", start.Add(19*time.Second))
	if !strings.Contains(at(), "03:04:24Z") {
		t.Fatalf("same kind after 10 s not written: %s", at())
	}
	// A damaged file, or a time from the future, is replaced and not trusted.
	for _, bad := range []string{"{", `{"v":1,"kind":"edit","at":"2099-01-01T00:00:00Z"}`} {
		mustWrite(t, file, bad)
		recordActivity("cc-s1", "edit", start)
		if at() != `{"v":1,"kind":"edit","at":"2026-01-02T03:04:05Z"}` {
			t.Fatalf("after %q: %s", bad, at())
		}
	}
	recordActivity("../out", "edit", start)
	recordActivity("cc-s2", "", start)
	entries, err := os.ReadDir(filepath.Join(babysitHome, "activity"))
	if err != nil || len(entries) != 1 {
		t.Fatalf("want only cc-s1.json, no temp files: %v %v", entries, err)
	}
	if _, err := os.Stat(filepath.Join(babysitHome, "out.json")); !os.IsNotExist(err) {
		t.Fatal("a key escaped the activity directory")
	}
}

func TestSessionWriterActivity(t *testing.T) {
	_, babysitHome := gateEnv(t)
	cwd := t.TempDir()
	write := func(fields map[string]any) {
		t.Helper()
		fields["cwd"] = cwd
		runSessionWriter(sessionPayload(t, fields))
	}
	write(map[string]any{"session_id": "s1", "hook_event_name": "SessionStart"})
	if got := readActivity(t, babysitHome, "cc-s1"); got != "" {
		t.Fatalf("SessionStart recorded %q", got)
	}
	// The session file now exists and is fresh: activity is recorded all the same.
	for _, step := range []struct{ event, tool, want string }{
		{"PreToolUse", "Read", "read"},
		{"PostToolUse", "Bash", "think"},
		{"PreToolUse", "Edit", "edit"},
		{"PreToolUse", "Bash", "edit"},   // the gate owns the shell kind
		{"PostToolUse", "Write", "edit"}, // only a finished shell command is thinking
		{"PreToolUse", "TodoWrite", "edit"},
	} {
		write(map[string]any{"session_id": "s1", "hook_event_name": step.event, "tool_name": step.tool})
		if got := readActivity(t, babysitHome, "cc-s1"); got != step.want {
			t.Fatalf("%s %s: activity %q, want %q", step.event, step.tool, got, step.want)
		}
	}
	// Grok's camelCase spelling, with its own tool names and event values.
	write(map[string]any{"sessionId": "g1", "hookEventName": "pre_tool_use", "toolName": "read_file"})
	if got := readActivity(t, babysitHome, "grok-g1"); got != "read" {
		t.Fatalf("grok pre: %q", got)
	}
	write(map[string]any{"sessionId": "g1", "hookEventName": "post_tool_use", "toolName": "run_terminal_command"})
	if got := readActivity(t, babysitHome, "grok-g1"); got != "think" {
		t.Fatalf("grok post: %q", got)
	}
	// Payloads of odd shapes never panic or record.
	for _, raw := range []string{"", "null", "[]", `{"session_id":{"a":1}}`, `{"session_id":"s9","tool_name":7}`} {
		runSessionWriter([]byte(raw))
	}
}

func TestStopRecordsIdleActivity(t *testing.T) {
	_, babysitHome := gateEnv(t)
	cmd := newHooksCmd()
	if err := cmd.RunE(cmd, []string{"worker-report-gate", "--payload", `{"session_id":"s1","hook_event_name":"Stop"}`}); err != nil {
		t.Fatal(err)
	}
	if got := readActivity(t, babysitHome, "cc-s1"); got != "idle" {
		t.Fatalf("activity = %q, want idle", got)
	}
}

func TestSessionWriterSweepsStaleActivity(t *testing.T) {
	_, babysitHome := gateEnv(t)
	dir := filepath.Join(babysitHome, "activity")
	mustMkdirAll(t, dir)
	old := time.Now().Add(-121 * time.Minute)
	for _, name := range []string{"cc-old.json", ".activity.123", "cc-new.json"} {
		mustWrite(t, filepath.Join(dir, name), "{}")
		if name != "cc-new.json" {
			if err := os.Chtimes(filepath.Join(dir, name), old, old); err != nil {
				t.Fatal(err)
			}
		}
	}
	runSessionWriter(sessionPayload(t, map[string]any{"session_id": "s1", "cwd": t.TempDir()}))
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != "cc-new.json" {
		t.Fatalf("after sweep: %v %v", entries, err)
	}
}

// The gate records inside every Bash call, so recording starts no process.
func TestActivityRunsNoExec(t *testing.T) {
	b, err := os.ReadFile("hooks_activity.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, banned := range []string{"os/exec", "exec.", "gitOut", "git.Run", "spawnDetached", "spawnWatcher", "StartProcess"} {
		if strings.Contains(string(b), banned) {
			t.Errorf("hooks_activity.go uses %q", banned)
		}
	}
	_, babysitHome := gateEnv(t)
	t.Setenv("PATH", "")
	runPreToolGate([]byte(`{"session_id":"s1","tool_input":{"command":"ls"}}`), &bytes.Buffer{}, &bytes.Buffer{})
	if got := readActivity(t, babysitHome, "cc-s1"); got != "read" {
		t.Fatalf("with no PATH: activity %q", got)
	}
}

func TestSessionWriterKeepsBoundTicket(t *testing.T) {
	_, babysitHome := gateEnv(t)
	repo := gitRepo(t, "main")
	t.Chdir(repo)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "s1")
	bindSession(currentSessionKey(), "bs-bound")
	if got := readSession(t, babysitHome, "cc-s1.yaml"); !strings.Contains(got, "ticket: bs-bound\n") {
		t.Fatalf("not bound:\n%s", got)
	}
	old := time.Now().Add(-61 * time.Second)
	if err := os.Chtimes(filepath.Join(babysitHome, "sessions", "cc-s1.yaml"), old, old); err != nil {
		t.Fatal(err)
	}
	// On main the hook derives no ticket, and must not erase the bound one.
	runSessionWriter(sessionPayload(t, map[string]any{"session_id": "s1", "cwd": repo}))
	if got := readSession(t, babysitHome, "cc-s1.yaml"); !strings.Contains(got, "ticket: bs-bound\n") {
		t.Fatalf("hook erased the bound ticket:\n%s", got)
	}
	// A ticket the cwd does name still wins.
	wt := filepath.Join(t.TempDir(), ".babysit", "worktrees", "bs-other_slug")
	mustMkdirAll(t, wt)
	writeSessionRecord(filepath.Join(babysitHome, "sessions"), "cc-s1", wt, deriveSessionTicket(wt), false)
	if got := readSession(t, babysitHome, "cc-s1.yaml"); !strings.Contains(got, "ticket: bs-other\n") {
		t.Fatalf("derived ticket did not win:\n%s", got)
	}
	// One read off a folder or branch ends with it.
	writeSessionRecord(filepath.Join(babysitHome, "sessions"), "cc-s1", repo, "", false)
	if got := readSession(t, babysitHome, "cc-s1.yaml"); !strings.Contains(got, "ticket: \n") {
		t.Fatalf("a branch's ticket outlived the branch:\n%s", got)
	}
}

func TestCurrentSessionKey(t *testing.T) {
	gateEnv(t)
	if got := currentSessionKey(); got != "" {
		t.Fatalf("no harness = %q", got)
	}
	t.Setenv("PI_SESSION_ID", "p")
	if got := currentSessionKey(); got != "omp-p" {
		t.Fatalf("omp = %q", got)
	}
	t.Setenv("CLAUDE_CODE_SESSION_ID", "c")
	if got := currentSessionKey(); got != "cc-c" {
		t.Fatalf("claude = %q", got)
	}
	t.Setenv("BABYSIT_SESSION", "given")
	if got := currentSessionKey(); got != "given" {
		t.Fatalf("explicit = %q", got)
	}
}
