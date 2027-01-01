package cmd

// The working rules every session and subagent starts with. session_rules.txt
// is their only copy: the hook injects it, and `bbs hooks session-rules` prints
// it for a harness whose hooks cannot add context.

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/2found/2build/internal/delivery"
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
	rules := strings.TrimSpace(sessionRules)
	if lines := deliveryRules(payloadString(body, "cwd")); lines != "" {
		rules += "\n\n" + lines
	}
	out, err := json.Marshal(map[string]any{"hookSpecificOutput": map[string]any{
		"hookEventName":     event,
		"additionalContext": rules,
	}})
	if err == nil {
		fmt.Fprintln(stdout, string(out))
	}
}

// deliveryRules says how work travels in the repository at dir, in the words an
// agent acts on: "" when RELEASE.md says nothing, one line when what it says is
// not valid. A factory job gets none: the factory lands its work itself. It
// reads commits that are here and never fetches.
func deliveryRules(dir string) string {
	if os.Getenv("SOOT_FACTORY_JOB") != "" {
		return ""
	}
	d := deliveryIn(dir)
	if d.Err != nil {
		return "How work lands here cannot be read: " + d.Err.Error() + ". Tell the owner; land and release nothing until it is fixed."
	}
	if d.Settings == nil {
		return ""
	}
	u := d.Use
	checks := strings.Join(u.Check, "`, `")
	if len(checks) > 300 {
		checks = "bbs delivery show` lists " + fmt.Sprint(len(u.Check)) + " checks; `all of them"
	}
	lines := []string{"How work lands in this repository (" + delivery.File + "; `bbs delivery show`). A skill, team or job that lands the work for you wins over the first three."}
	add := func(format string, args ...any) { lines = append(lines, "- "+fmt.Sprintf(format, args...)) }
	switch {
	case d.Pull:
		add("Start from origin/%s, in a worktree and on a branch of your own. Never commit on %s.", d.Base, branches(d.Base, u.Production))
		add("Push the branch with your first commit, so others working here see which files you change. Never force-push.")
		who := "merges it once every check passed"
		if u.Land == delivery.LandAsk {
			who = "leaves it to a person to merge: never merge it yourself"
		}
		if checks != "" {
			checks = " It runs the checks first: `" + checks + "`."
		}
		add("Finished and committed: `bbs delivery land` opens the pull request into %s and %s.%s", d.Base, who, checks)
	default:
		add("Start from %s, in a worktree and on a branch of your own.", d.Base)
		who := ""
		if u.Land == delivery.LandAsk {
			who = ", once a person said yes"
		}
		add("Finished work is merged into %s on this machine, with no pull request%s. Never force-push.", d.Base, who)
		if checks != "" {
			add("Run first: `%s`.", checks)
		}
	}
	when := map[string]string{"each": "after each change that lands", "daily": "at most once a day", "weekly": "on " + u.Release.On + " at " + u.Release.At, "manual": "when a person asks"}[u.Release.When]
	by := map[string]string{"ci": "CI", "local": "this machine"}[u.Release.By]
	add("%s is live. A release is proposed %s, built by %s, and needs the owner's yes every time. Landing work is not that yes.", u.Production, when, by)
	return strings.Join(lines, "\n")
}

func branches(base, production string) string {
	if base == production {
		return base
	}
	return base + " or " + production
}
