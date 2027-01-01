package cmd

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestInjectSessionRules(t *testing.T) {
	t.Chdir(t.TempDir()) // in a repository with a delivery block the rules say more
	for _, event := range []string{"SessionStart", "SubagentStart"} {
		var out bytes.Buffer
		injectSessionRules([]byte(`{"session_id":"s","hook_event_name":"`+event+`"}`), &out)
		var got struct {
			HookSpecificOutput struct{ HookEventName, AdditionalContext string }
		}
		if err := json.Unmarshal(out.Bytes(), &got); err != nil {
			t.Fatalf("%s: %v in %q", event, err, out.String())
		}
		if got.HookSpecificOutput.HookEventName != event ||
			got.HookSpecificOutput.AdditionalContext != strings.TrimSpace(sessionRules) {
			t.Errorf("%s: got %+v", event, got.HookSpecificOutput)
		}
	}
	for _, payload := range []string{
		"", "not json", "null",
		`{"hook_event_name":"PreToolUse","tool_name":"Read"}`,
		`{"hook_event_name":"PostToolUse","tool_name":"Bash"}`,
		`{"hookEventName":"SessionStart"}`,
		`{"hook_event_name":"SessionStart","agent":"grok"}`,
	} {
		var out bytes.Buffer
		injectSessionRules([]byte(payload), &out)
		if out.Len() != 0 {
			t.Errorf("%q printed %q", payload, out.String())
		}
	}
}

// Every session and subagent pays for this text on every turn.
func TestSessionRulesStayShort(t *testing.T) {
	if n := len(sessionRules); n > 1000 {
		t.Errorf("session_rules.txt is %d bytes; keep it under 1000 (about 250 tokens)", n)
	}
}

// Plans came back for missed cases while the skill that lists them stayed
// unopened: this text is the one thing every author gets.
func TestSessionRulesCheckAPlanBeforeHandingItIn(t *testing.T) {
	var out bytes.Buffer
	injectSessionRules([]byte(`{"hook_event_name":"SessionStart"}`), &out)
	for _, want := range []string{
		"Before handing in a plan", "each point asked", "other callers",
		"empty or zero values", "retries", "old data", "the way back",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("session start does not say %q", want)
		}
	}
}
