package cmd

// The working rules every session and subagent starts with. session_rules.txt
// is their only copy: the hook injects it, and `bbs hooks session-rules` prints
// it for a harness whose hooks cannot add context.

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

//go:embed session_rules.txt
var sessionRules string

// injectSessionRules answers a session or subagent start with the rules, in the
// one shape Claude Code and Codex document for both events; hooks/omp.ts reads
// it too. Any other event, and Grok, whose support is unconfirmed, get nothing.
// It rides on session-writer because an older bbs exits 2 on an unknown hook
// name, which a host shows as an error in every session.
func injectSessionRules(payload []byte, stdout io.Writer) {
	defer func() { _ = recover() }()
	var body map[string]any
	if json.Unmarshal(payload, &body) != nil || sessionPrefix(body) == "grok" {
		return
	}
	event := payloadString(body, "hook_event_name")
	if event != "SessionStart" && event != "SubagentStart" {
		return
	}
	out, err := json.Marshal(map[string]any{"hookSpecificOutput": map[string]any{
		"hookEventName":     event,
		"additionalContext": strings.TrimSpace(sessionRules),
	}})
	if err == nil {
		fmt.Fprintln(stdout, string(out))
	}
}
