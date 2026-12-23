package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func usageLine(id, ts, model, effort string, in, out, read, write int) string {
	return fmt.Sprintf(`{"type":"assistant","timestamp":%q,"effort":%q,"message":{"id":%q,"model":%q,"usage":{"input_tokens":%d,"output_tokens":%d,"cache_read_input_tokens":%d,"cache_creation_input_tokens":%d},"content":[{"type":"text","text":"SECRET"}]}}`+"\n",
		ts, effort, id, model, in, out, read, write)
}

func seedClaudeSession(t *testing.T, since time.Time) {
	t.Helper()
	root := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", root)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "sess-1")
	t.Setenv("CLAUDE_EFFORT", "medium")
	for _, key := range []string{"BABYSIT_MODEL", "CODEX_MODEL", "ANTHROPIC_MODEL", "OPENAI_MODEL"} {
		t.Setenv(key, "")
	}
	before, after := since.Add(-time.Hour).Format(time.RFC3339), since.Add(time.Second).Format(time.RFC3339)
	dir := filepath.Join(root, "projects", "p")
	if err := os.MkdirAll(filepath.Join(dir, "sess-1", "subagents"), 0o755); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(dir, "sess-1.jsonl"),
		usageLine("old", before, "claude-opus-5-6", "high", 999, 999, 999, 999)+
			// One message, logged once per content block: counted once.
			usageLine("m1", after, "claude-opus-5-6", "medium", 1, 1, 100, 10)+
			usageLine("m1", after, "claude-opus-5-6", "medium", 1, 5, 100, 10)+
			usageLine("err", after, "<synthetic>", "", 0, 0, 0, 0))
	mustWrite(t, filepath.Join(dir, "sess-1", "subagents", "agent-a.jsonl"),
		usageLine("s1", after, "claude-sonnet-5-6", "high", 2, 3, 0, 50)+
			usageLine("s2", after, "claude-sonnet-5-6", "high", 2, 3, 50, 0))
	mustWrite(t, filepath.Join(dir, "sess-1", "subagents", "agent-b.jsonl"),
		usageLine("s3", after, "claude-sonnet-5-6", "medium", 1, 1, 0, 0))
}

func TestSkillExitObservesClaudeSessionWindow(t *testing.T) {
	since := time.Now().Add(-time.Minute)
	seedClaudeSession(t, since)
	usage, ok := observedClaudeUsage(since)
	if !ok || len(usage.ByModel) != 3 {
		t.Fatalf("usage = %+v ok=%v", usage, ok)
	}
	want := []skillModelUsage{
		{Thread: "main", Model: "claude-opus-5-6", Effort: "medium", Runs: 1, Turns: 1, InputTokens: 1, OutputTokens: 5, CacheReadTokens: 100, CacheWriteTokens: 10},
		{Thread: "subagent", Model: "claude-sonnet-5-6", Effort: "high", Runs: 1, Turns: 2, InputTokens: 4, OutputTokens: 6, CacheReadTokens: 50, CacheWriteTokens: 50},
		{Thread: "subagent", Model: "claude-sonnet-5-6", Effort: "medium", Runs: 1, Turns: 1, InputTokens: 1, OutputTokens: 1},
	}
	for i := range want {
		if usage.ByModel[i] != want[i] {
			t.Errorf("row %d = %+v, want %+v", i, usage.ByModel[i], want[i])
		}
	}
	if *usage.InputTokens != 216 || *usage.OutputTokens != 12 || *usage.TotalTokens != 228 {
		t.Errorf("totals = %d/%d/%d", *usage.InputTokens, *usage.OutputTokens, *usage.TotalTokens)
	}
	rec := currentSkillRuntimeRecord("qa")
	if rec.Model == nil || *rec.Model != "claude-opus-5-6" || rec.Effort != "medium" || rec.AgentSession != "sess-1" {
		t.Errorf("record = %+v", rec)
	}
}

func TestSkillUsageStaysUnavailableWithoutALog(t *testing.T) {
	seedClaudeSession(t, time.Now())
	for _, session := range []string{"", "missing", "../sess-1"} {
		t.Setenv("CLAUDE_CODE_SESSION_ID", session)
		if usage, ok := observedClaudeUsage(time.Now().Add(-time.Hour)); ok {
			t.Errorf("session %q fabricated usage: %+v", session, usage)
		}
	}
}

func TestOpenSkillRunIsFoundWithoutItsID(t *testing.T) {
	t.Setenv("BABYSIT_STATE_DIR", t.TempDir())
	t.Setenv("BABYSIT_ANALYTICS_DIR", t.TempDir())
	start := func(id, session, repo string) {
		rec := currentSkillRuntimeRecord("team")
		rec.Event, rec.InvocationID, rec.AgentSession = "start", id, session
		if repo != "" {
			rec.Repo = repo
		}
		if err := appendSkillRuntime(rec); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("CLAUDE_CODE_SESSION_ID", "mine")
	start("run-mine", "mine", "")
	start("run-other-session", "theirs", "")
	start("run-other-repo", "theirs", "elsewhere")
	if got := openSkillInvocation("team"); got != "run-mine" {
		t.Fatalf("open run = %q, want this session's", got)
	}
	closeOpenSkillRun("team", "DONE")
	if got := openSkillInvocation("team"); got != "run-other-session" {
		t.Fatalf("open run = %q, want this repository's", got)
	}
	closeOpenSkillRun("team", "success")
	if got := openSkillInvocation("team"); got != "" {
		t.Fatalf("open run = %q, want none", got)
	}
	closeOpenSkillRun("team", "success") // nothing open: no row, no error
	b, err := os.ReadFile(skillUsagePath())
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(string(b), "\n"); got != 5 {
		t.Fatalf("rows = %d, want 3 starts and 2 ends", got)
	}
}
