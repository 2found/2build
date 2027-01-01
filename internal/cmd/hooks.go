package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/2found/2build/internal/identity"
	"github.com/2found/2build/internal/ticket"
	"github.com/spf13/cobra"
)

// newHooksCmd is the Go port of the plugin hooks (pre-tool-gate,
// session-writer, worker-report-gate) as `bbs hooks <name>` — one compiled
// implementation for every OS, so the plugin hooks no longer require bash or
// jq on PATH (audit bs-b3m7rnkw #2). The hooks are compiled subcommands now:
// manifests call `bbs hooks <name>` directly.
//
// Payload contract (unchanged): hook JSON arrives on stdin, or via
// `--payload <json>` / `--payload=<json>` for callers that cannot pipe stdin
// (OMP's pi.exec has no stdin channel — argv carries data, never shell code).
func newHooksCmd() *cobra.Command {
	return &cobra.Command{
		Use:                "hooks",
		Short:              "plugin hooks (pre-tool-gate/session-writer/worker-report-gate)",
		DisableFlagParsing: true,
		Args:               cobra.ArbitraryArgs,
		RunE: func(_ *cobra.Command, args []string) error {
			if len(args) == 0 {
				hooksUsage()
				os.Exit(2)
			}
			// pre-commit reads the git index, not a JSON payload — dispatch it
			// before hookPayload would try stdin.
			if args[0] == "pre-commit" {
				runPreCommitHook()
				return nil
			}
			if args[0] == "pre-push" {
				os.Exit(runPrePushHook(".", os.Stdin, os.Stderr))
			}
			if args[0] == "session-rules" {
				fmt.Print(sessionRules)
				return nil
			}
			payload := hookPayload(args[1:])
			switch args[0] {
			case "-h", "--help", "help":
				hooksUsage()
				os.Exit(0)
			case "pre-tool-gate":
				runPreToolGate(payload, os.Stdout, os.Stderr)
			case "session-writer":
				injectSessionRules(payload, os.Stdout)
				runSessionWriter(payload)
			case "worker-report-gate":
				runWorkerReportGate(payload, os.Stdout)
				recordStopActivity(payload)
			default:
				fmt.Fprintf(os.Stderr, "unknown hook: %s\n", args[0])
				os.Exit(2)
			}
			return nil
		},
	}
}

func hooksUsage() {
	fmt.Fprint(os.Stderr, `usage: bbs hooks <hook> [--payload <json>]

  pre-tool-gate   PreToolUse(Bash) release gate — reads hook JSON, emits a
                  native deny decision, or nothing when it has no objection
  session-writer  session tracker — refreshes
                  ~/.babysit/sessions/<agent>-<id>.yaml and records what the
                  session is doing (a kind and a time), always exits 0; at a
                  session or subagent start it also returns the working rules
  session-rules   print those working rules
  worker-report-gate  Stop check — reminds an Orca worker once per stop to
                  report its open Dispatch; never sends a report itself
  pre-commit      git pre-commit check — lints staged workflow files and
                  qa.yaml credential literals; installed by bbs setup
  pre-push        git pre-push check — refuses pushing a landed Team phase
                  before its QA passed; installed by bbs team land

Payload comes from stdin, or --payload when the caller cannot pipe stdin.
`)
}

// hookPayload returns the hook JSON: --payload wins (present even when empty),
// else stdin — but only when stdin is a pipe/file, so an interactive
// `bbs hooks <name>` never blocks on the terminal.
func hookPayload(args []string) []byte {
	for i, a := range args {
		if a == "--payload" {
			if i+1 < len(args) {
				return []byte(args[i+1])
			}
			return []byte{}
		}
		if strings.HasPrefix(a, "--payload=") {
			return []byte(strings.TrimPrefix(a, "--payload="))
		}
	}
	if fi, err := os.Stdin.Stat(); err == nil && fi.Mode()&os.ModeCharDevice == 0 {
		if b, err := io.ReadAll(os.Stdin); err == nil {
			return b
		}
	}
	return nil
}

// ─── pre-tool-gate ─────────────────────────────────────────────────────────

// gateDecision is the gate's outcome: pass emits nothing (the call falls
// through to the host's own permission rules); deny emits the host's
// native decision JSON. "defer" is never produced — Claude Code honors it as
// "pause the session" in every non-interactive context (github issue #21).
type gateDecision struct {
	action string // "pass" | "deny"
	reason string // pass: stderr trail; deny: decision reason
}

var gateExeRe = regexp.MustCompile(`(git|gh|glab)\.exe`)

// classifyGateStage mirrors the bash case block: merge before a bare push so
// `gh pr merge` isn't mis-read as a push. `.exe` suffixes are stripped first —
// Windows shells invoke git.exe / gh.exe and must not bypass the gate.
func classifyGateStage(cmd string) string {
	norm := gateExeRe.ReplaceAllString(cmd, "$1")
	switch {
	case strings.Contains(norm, "gh pr merge"), strings.Contains(norm, "glab mr merge"), strings.Contains(norm, "bbs delivery land"):
		return "merge"
	case strings.Contains(norm, "gh pr create"), strings.Contains(norm, "glab mr create"):
		return "pr"
	case strings.Contains(norm, "git push"), gateGitCPush(norm):
		return "push"
	}
	return ""
}

// gateGitCPush mirrors the bash glob `*"git -C "*" push"*` — a `git -C "…"`
// invocation whose remainder contains `" push"`. A bare `git -C "d" status`
// must not classify as a push.
func gateGitCPush(norm string) bool {
	i := strings.Index(norm, `git -C "`)
	return i >= 0 && strings.Contains(norm[i+len(`git -C "`):], `" push`)
}

// gateCommand extracts .tool_input.command (or the Grok/Codex spellings).
// jq picks ONE input object — (.tool_input // .toolInput // .input // {}) —
// then reads .command // .cmd inside it: `//` falls through only on
// null/false, so an empty-string command wins over cmd, and a non-string
// scalar prints verbatim (jq -r).
func gateCommand(payload map[string]any) string {
	for _, key := range []string{"tool_input", "toolInput", "input"} {
		ti, ok := payload[key].(map[string]any)
		if !ok {
			continue
		}
		if c, present := ti["command"]; present && c != nil && c != false {
			return jsonScalar(c)
		}
		if c, present := ti["cmd"]; present && c != nil && c != false {
			return jsonScalar(c)
		}
		return ""
	}
	return ""
}

// gateWorkdir mirrors `.tool_input.workdir // .toolInput.workdir // .cwd`:
// `//` falls through only on null/false — a present non-string value prints
// verbatim under jq -r and then fails cd (deny), so it is returned as-is.
func gateWorkdir(payload map[string]any) string {
	for _, key := range []string{"tool_input", "toolInput"} {
		ti, ok := payload[key].(map[string]any)
		if !ok {
			continue
		}
		if w, present := ti["workdir"]; present && w != nil && w != false {
			return jsonScalar(w)
		}
	}
	if w, ok := payload["cwd"].(string); ok {
		return w
	}
	return ""
}

// evaluateGate is the whole decision, separated from I/O so tests drive it
// directly. It may chdir into the payload's workdir — the same contract the
// bash hook had (hooks can run outside the tool's working directory).
func evaluateGate(payload []byte) gateDecision {
	var body map[string]any
	if len(payload) > 0 {
		// A malformed payload yields no command → pass, like the bash jq -r
		// extraction returning empty.
		_ = json.Unmarshal(payload, &body)
	}
	command := gateCommand(body)
	if command == "" {
		return gateDecision{"pass", "no command"}
	}
	stage := classifyGateStage(command)
	if stage == "" {
		return gateDecision{"pass", "not a hard-stage command"}
	}

	if wd := gateWorkdir(body); wd != "" {
		if err := os.Chdir(wd); err != nil {
			return gateDecision{"deny", fmt.Sprintf("pre-tool-gate: cannot inspect working directory %s", wd)}
		}
	}

	// Resolve the ticket in-process — the gate IS bbs, so the bash resolver's
	// "GATE OFFLINE" case (no runnable bbs-ticket anywhere) cannot occur: if
	// this code runs, the binary exists. Only identity conflicts deny.
	env, rerr := ticket.ResolveLadder()
	if rerr != nil {
		return gateDecision{"deny", fmt.Sprintf("pre-tool-gate: ticket identity could not be resolved (%v). Resolve the identity conflict before %s.", rerr, stage)}
	}
	if env.Ticket == "" {
		return gateDecision{"pass", "no ticket resolved"}
	}
	ticketID := env.Ticket

	// The shared readiness evaluator is the whole decision. An evaluator error
	// is a closed gate, never a fallback to verdict prose.
	action := stage
	if action == "merge" {
		action = "land"
	}
	res, err := evaluateReadiness(env, action)
	if err != nil {
		code := "READINESS_ERROR"
		var se *snapshotError
		if errors.As(err, &se) && se.Code != "" {
			code = se.Code
		}
		return gateDecision{"deny", fmt.Sprintf("Readiness failed on %s (%s: %v); blocking %s.", ticketID, code, err, stage)}
	}
	if !res.Ready {
		return gateDecision{"deny", fmt.Sprintf("%s is not ready for %s (%s). Run the missing gate with bbs autopilot verification.", ticketID, stage, strings.Join(res.ReasonCodes, ","))}
	}
	return gateDecision{"pass", fmt.Sprintf("readiness=ready — ok for %s", stage)}
}

// runPreToolGate emits the decision: pass → stderr trail only, empty stdout;
// deny → the host's native decision JSON ({decision:"deny"} under Grok) — the
// missing check goes back to the agent instead of silently allowing.
func runPreToolGate(payload []byte, stdout, stderr io.Writer) {
	d := evaluateGate(payload)
	if d.action == "pass" {
		fmt.Fprintf(stderr, "pre-tool-gate: %s\n", d.reason)
		// After the decision is out, so recording can change neither.
		recordGateActivity(payload)
		return
	}
	grok := os.Getenv("GROK_HOOK_EVENT") != ""
	if !grok {
		var body map[string]any
		if json.Unmarshal(payload, &body) == nil {
			_, grok = body["hookEventName"]
		}
	}
	if grok {
		out, _ := json.Marshal(map[string]any{"decision": "deny", "reason": d.reason})
		fmt.Fprintln(stdout, string(out))
		return
	}
	out, _ := json.Marshal(map[string]any{
		"hookSpecificOutput": map[string]any{
			"hookEventName":            "PreToolUse",
			"permissionDecision":       d.action,
			"permissionDecisionReason": d.reason,
		},
	})
	fmt.Fprintln(stdout, string(out))
}

// ─── session-writer ────────────────────────────────────────────────────────

// sessionIDRe is the bash `*[!a-zA-Z0-9._-]*` rejection: session IDs become
// filenames, so a path or YAML fragment is never accepted.
var sessionIDRe = regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)

// sessionPrefix maps the payload/env agent hints to the file prefix, in the
// bash order: env defaults first, then the payload's explicit agent wins.
func sessionPrefix(payload map[string]any) string {
	prefix := "cc"
	if os.Getenv("CODEX_SESSION_ID") != "" || os.Getenv("CODEX_THREAD_ID") != "" {
		prefix = "cx"
	}
	if os.Getenv("GROK_SESSION_ID") != "" {
		prefix = "grok"
	}
	// jq `.agent // (...)`: null/false falls through to the hookEventName
	// probe; any other non-string value prints verbatim and matches no case,
	// keeping the env prefix.
	agent := ""
	if av, present := payload["agent"]; present && av != nil && av != false {
		s, ok := av.(string)
		if !ok {
			return prefix
		}
		agent = s
	}
	if agent == "" {
		if _, ok := payload["hookEventName"]; ok {
			agent = "grok"
		} else if _, ok := payload["turn_id"]; ok {
			agent = "codex"
		}
	}
	switch agent {
	case "claude":
		prefix = "cc"
	case "codex":
		prefix = "cx"
	case "grok":
		prefix = "grok"
	case "omp":
		prefix = "omp"
	}
	return prefix
}

// deriveSessionTicket mirrors the bash ladder: $BABYSIT_TICKET, then the
// cwd's worktree dir name (<ticket>_<slug>), then the branch regex incl. the
// sub-ticket shape <prefix>/<parent>/<pos>_<ticket>_<slug>.
func deriveSessionTicket(cwd string) string {
	if t := os.Getenv("BABYSIT_TICKET"); t != "" {
		return t
	}
	// Native Windows agents report C:\… paths — normalize to slashes so the
	// worktree pattern matches on either separator.
	norm := strings.ReplaceAll(cwd, "\\", "/")
	// bash ${var##*/.babysit/worktrees/} strips the LONGEST prefix → last
	// occurrence; ${WT%%/*} keeps up to the first '/'; ${WT%%_*} keeps up to
	// the first '_' — and yields the whole dirname when there is none.
	if i := strings.LastIndex(norm, "/.babysit/worktrees/"); i >= 0 {
		wt := norm[i+len("/.babysit/worktrees/"):]
		if j := strings.Index(wt, "/"); j >= 0 {
			wt = wt[:j]
		}
		if j := strings.Index(wt, "_"); j >= 0 {
			return wt[:j]
		}
		return wt
	}
	if cwd == "" {
		return ""
	}
	br := gitOutIn(cwd, "branch", "--show-current")
	switch strings.SplitN(br, "/", 2)[0] {
	case "feat", "fix", "chore", "bug", "refactor", "hotfix":
	default:
		return ""
	}
	seg := br[strings.LastIndex(br, "/")+1:]
	// Sub-ticket: drop the leading <pos>_ segment (three digits + underscore).
	if len(seg) > 4 && seg[3] == '_' && seg[0] >= '0' && seg[0] <= '9' && seg[1] >= '0' && seg[1] <= '9' && seg[2] >= '0' && seg[2] <= '9' {
		seg = seg[4:]
	}
	if j := strings.Index(seg, "_"); j >= 0 {
		return seg[:j]
	}
	return seg
}

// sweepStaleSessions removes session files older than 120 minutes — the Go
// port of `find "$SESS_DIR" -mmin +120 -type f ! -name ".*" -delete`, with no
// find.exe to shadow on Windows (audit bs-b3m7rnkw #9).
func sweepStaleSessions(dir string, now time.Time) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.Type().IsRegular() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if now.Sub(info.ModTime()) > 120*time.Minute {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

// jsonScalar renders a JSON value the way jq -r prints it: strings verbatim,
// numbers trimmed (1.5 → "1.5", 2.0 → "2"), booleans as true/false, and
// objects/arrays as compact JSON.
func jsonScalar(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case json.Number:
		return x.String()
	case bool:
		return strconv.FormatBool(x)
	case map[string]any, []any:
		if b, err := json.Marshal(x); err == nil {
			return string(b)
		}
	}
	return ""
}

// runSessionWriter persists ~/.babysit/sessions/<prefix>-<sid>.yaml, throttled
// to one write per 60s per session. Always exits 0 — tracking is advisory and
// must never block tool execution.
func runSessionWriter(payload []byte) {
	// A panic exits 2, which a host running this before a tool reads as deny.
	defer func() { _ = recover() }()
	var body map[string]any
	if len(payload) > 0 {
		_ = json.Unmarshal(payload, &body)
	}
	key := payloadSessionKey(body)
	if key == "" {
		return
	}
	// Before the session throttle: activity has its own, shorter one.
	recordActivity(key, toolActivity(body), time.Now())
	cwd, _ := body["cwd"].(string)

	sessDir := filepath.Join(identity.BabysitHome(), "sessions")
	sf := filepath.Join(sessDir, key+".yaml")
	if err := os.MkdirAll(sessDir, 0o755); err != nil {
		return
	}

	// Throttle: this hook fires on every tool call; once a minute is plenty
	// for a last-seen heartbeat.
	if info, err := os.Stat(sf); err == nil && time.Since(info.ModTime()) < 60*time.Second {
		return
	}

	writeSessionRecord(sessDir, key, cwd, deriveSessionTicket(cwd), false)
	if cwd != "" {
		recordProjectDir(cwd)
	}
	// Same once-a-minute cadence: every working agent doubles as the
	// watcher's check-in while a Foreman batch is open.
	ensureWatcher()
	startAutoUpdate()
}

// writeSessionRecord also serves skill bootstrap and checkpoint binding, which
// refresh without throttling. bind says the ticket was named, not read off the
// folder or branch.
func writeSessionRecord(sessDir, sid, cwd, ticketID string, bind bool) {
	if sid == "" || sid == "." || sid == ".." || !sessionIDRe.MatchString(sid) {
		return
	}
	if err := os.MkdirAll(sessDir, 0o755); err != nil {
		return
	}
	sf := filepath.Join(sessDir, sid+".yaml")

	// Preserve started_at across refreshes; mint it on first write. A session on
	// a base branch derives no ticket, so keep the one it was bound to; one read
	// off a branch ends with that branch.
	now := time.Now().UTC().Format("2006-01-02T15:04:05Z")
	started, last, bound := now, "", false
	if b, err := os.ReadFile(sf); err == nil {
		for _, ln := range strings.Split(string(b), "\n") {
			if v, ok := strings.CutPrefix(ln, "ticket: "); ok {
				last = strings.TrimSpace(v)
			}
			bound = bound || ln == "bound: true"
			if strings.HasPrefix(ln, "started_at:") {
				started = ln
				break
			}
		}
	}
	if bound && (ticketID == "" || ticketID == last) {
		ticketID, bind = last, true
	}
	if !strings.HasPrefix(started, "started_at:") {
		started = "started_at: " + now
	}

	var sb strings.Builder
	sb.WriteString("version: 1\n")
	sb.WriteString("session_id: " + sid + "\n")
	sb.WriteString("ticket: " + ticketID + "\n")
	if bind {
		sb.WriteString("bound: true\n")
	}
	sb.WriteString(started + "\n")
	sb.WriteString("last_seen_at: " + now + "\n")
	sb.WriteString("pid: \n")
	sb.WriteString("cwd: " + cwd + "\n")
	if h := os.Getenv("ORCA_TERMINAL_HANDLE"); h != "" {
		sb.WriteString("terminal: " + h + "\n")
	}

	tmp, err := os.CreateTemp(sessDir, ".session.*")
	if err != nil {
		return
	}
	tmpName := tmp.Name()
	if _, err := tmp.WriteString(sb.String()); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return
	}
	// os.Rename refuses to replace an existing file on Windows; the advisory
	// session file tolerates the remove+rename fallback there.
	if err := os.Rename(tmpName, sf); err != nil {
		_ = os.Remove(sf)
		if err := os.Rename(tmpName, sf); err != nil {
			os.Remove(tmpName)
			return
		}
	}

	sweepStaleSessions(sessDir, time.Now())
	sweepStaleActivity(time.Now())
}
