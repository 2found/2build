package cmd

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/2found/2build/internal/foreman"
	"github.com/2found/2build/internal/identity"
	"github.com/2found/2build/internal/learnings"
	"github.com/2found/2build/internal/ticket"
)

// Standing consent: a caller that runs agents where nobody sits (a Soot
// factory) says the owner agreed beforehand, so the run may approve its own
// spec and plan. .claude/skills/references/standing-consent.md owns the rule.
// Both variables come from the caller; nothing here infers either of them.
const (
	consentEnv   = "BABYSIT_STANDING_CONSENT" // who agreed, and where
	startedByEnv = "BABYSIT_STARTED_BY"       // inside | outside
	consentActor = "agent:standing-consent"
)

type standingConsent struct{ By, StartedBy string }

func readStandingConsent() standingConsent {
	return standingConsent{
		By:        strings.TrimSpace(os.Getenv(consentEnv)),
		StartedBy: strings.ToLower(strings.TrimSpace(os.Getenv(startedByEnv))),
	}
}

// needsPerson says why this work waits for a person whoever holds the
// approval, or "". An origin the caller left out counts as outside.
func (c standingConsent) needsPerson() string {
	if c.StartedBy == "outside" {
		return "somebody outside began this work; a person answers its approvals"
	}
	if c.By != "" && c.StartedBy != "inside" {
		return fmt.Sprintf("%s is set but %s is %q, not inside; a person answers", consentEnv, startedByEnv, c.StartedBy)
	}
	return ""
}

func (c standingConsent) covers(kind string) bool {
	return c.By != "" && (kind == "spec" || kind == "plan")
}

// A spec has no layout or code to judge yet, so it answers fewer lines than a
// plan. Both name their assumptions: nobody else will ask about them.
var (
	assumptionsKey  = rubricKey{canon: "assumptions", match: "assumption", nullable: true}
	consentSpecKeys = []rubricKey{{canon: "coverage", match: "coverage"}, {canon: "scope", match: "scope"}, assumptionsKey}
	consentPlanKeys = append(append([]rubricKey{}, rubricKeys...), assumptionsKey)
)

// freshRead is the report of a subagent that knew nothing of the work.
type freshRead struct {
	Verdict  string `json:"verdict"`
	Revision string `json:"revision"`
	Why      string `json:"why"`
	Report   string `json:"report"`
}

var freshReadLine = regexp.MustCompile(`(?i)^[\s*_#-]*(verdict|revision|why)[*_]*\s*:[ \t*_]*(.+?)[\s*_]*$`)

// parseFreshRead takes the three fields from the last three lines and nowhere
// else: a "Verdict: accept" quoted from the plan further up answers nothing.
func parseFreshRead(report string) (r freshRead, ok bool) {
	r.Report = strings.TrimSpace(report)
	var lines []string
	for _, l := range strings.Split(r.Report, "\n") {
		if strings.TrimSpace(l) != "" {
			lines = append(lines, l)
		}
	}
	for _, l := range lines[max(0, len(lines)-3):] {
		m := freshReadLine.FindStringSubmatch(l)
		if m == nil {
			return r, false
		}
		switch strings.ToLower(m[1]) {
		case "verdict":
			r.Verdict = strings.ToLower(m[2])
		case "revision":
			r.Revision = strings.ToLower(m[2])
		case "why":
			r.Why = m[2]
		}
	}
	return r, r.Verdict != "" && r.Revision != "" && r.Why != ""
}

// consentFloor is what floorPattern leaves out. There a miss still meets a
// person later; here nobody follows, so the open spellings and Vietnamese count
// too. Go's \b knows ASCII letters only, so the Vietnamese words go without it.
var consentFloor = regexp.MustCompile(`(?i)\b(sign|log)(s|ged|ging|ing)?[ -](in|up|out)\b|\bpay(s|ing)?\b|` +
	`đăng nhập|đăng ký|đăng xuất|mật khẩu|phân quyền|thanh toán|trả tiền|thu tiền|hoàn tiền|hóa đơn|hoá đơn|giá bán|` +
	`xóa|xoá|ghi đè|di trú|không hoàn tác|không lấy lại`)

func consentFloorHits(text string) []string {
	hits := floorHits(text)
	for _, m := range consentFloor.FindAllString(text, -1) {
		if m = strings.ToLower(m); !slices.Contains(hits, m) {
			hits = append(hits, m)
		}
	}
	return hits
}

// designRevision names the exact text a fresh read was about.
func designRevision(st *ticket.Store) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(designText(st, ""))))[:12]
}

// hasDesignDoc: the document the approval is about is on the ticket. Without it
// the floor would be checked against nothing.
func hasDesignDoc(st *ticket.Store, kind string) bool {
	name, pointer := "requirement.md", "pointers.requirement"
	if kind == "plan" {
		name, pointer = "plan.md", "pointers.plan"
	}
	for _, p := range []string{name, strings.TrimSpace(ticket.ReadDoc(st.IndexPath()).Get(pointer))} {
		if p == "" {
			continue
		}
		if b, err := os.ReadFile(artifactPath(st, p)); err == nil && strings.TrimSpace(string(b)) != "" {
			return true
		}
	}
	return false
}

// consentGate is the ordered gate under standing consent. rec is the team that
// was named, or nil; its hold and grant bounds still count. A plan on the floor
// passes only with a fresh read of exactly the text on the ticket now.
func consentGate(st *ticket.Store, env identity.Env, c standingConsent, rec *foreman.Record, rubric, report string) (code int, filled map[string]string, read *freshRead, reason string) {
	kind := ticket.ReadDoc(st.IndexPath()).Get("approval.kind")
	if why := c.needsPerson(); why != "" {
		return exitGrant, nil, nil, why
	}
	if !c.covers(kind) {
		return exitGrant, nil, nil, fmt.Sprintf("standing consent covers a spec or a plan, not %q; relay it to a person", kind)
	}
	if isProjectGate(kind) {
		return exitGrant, nil, nil, fmt.Sprintf("%q is a gate this project declares for a person", kind)
	}
	if rec != nil {
		if ok, why := rec.Allows(env.Ticket, time.Now()); !ok {
			return exitGrant, nil, nil, why
		}
	}
	keys := consentSpecKeys
	if kind == "plan" {
		keys = consentPlanKeys
	}
	filled, missing := parseRubricKeys(rubric, keys)
	if !hasDesignDoc(st, kind) {
		missing = append(missing, "the "+kind+" itself (no document on the ticket)")
	}
	if len(missing) > 0 {
		return exitRubric, nil, nil, "unfilled: " + strings.Join(missing, ", ")
	}
	if kind != "plan" {
		return 0, filled, nil, ""
	}
	hits := consentFloorHits(designText(st, rubric))
	if report == "" && len(hits) == 0 {
		return 0, filled, nil, ""
	}
	want := designRevision(st)
	if report == "" {
		return exitFloor, nil, nil, fmt.Sprintf("the plan touches %s: it needs a fresh subagent's read of revision %s first (--read-file)", strings.Join(hits, ", "), want)
	}
	r, ok := parseFreshRead(report)
	if !ok {
		return exitRubric, nil, nil, "the fresh read must end with exactly its Verdict:, Why: and Revision: lines"
	}
	if r.Revision != want {
		return exitFloor, nil, nil, fmt.Sprintf("the read is of revision %q and the ticket holds %s: have it read again", r.Revision, want)
	}
	switch {
	case r.Verdict == "person":
		return exitGrant, nil, nil, "the fresh read passes this to a person: " + r.Why
	case r.Verdict != "accept":
		return exitRubric, nil, nil, fmt.Sprintf("the fresh read says %q: %s", r.Verdict, r.Why)
	case len([]rune(r.Why)) < 8:
		return exitRubric, nil, nil, "the fresh read gives no reason on its Why: line"
	}
	return 0, filled, &r, ""
}

// runConsentSelfResolve is self-resolve under standing consent.
func runConsentSelfResolve(st *ticket.Store, env identity.Env, c standingConsent, rec *foreman.Record, rubric, report string) {
	code, filled, read, reason := consentGate(st, env, c, rec, rubric, report)
	if code != 0 {
		fmt.Fprintf(os.Stderr, "CONSENT: %s is not approved: %s\n", env.Ticket, reason)
		fmt.Println(map[int]string{exitFloor: "read", exitRubric: "incomplete", exitGrant: "escalate"}[code])
		os.Exit(code)
	}
	note := fmt.Sprintf("approved by the agent under standing consent from %s (%s)", c.By, consentEnv)
	kind := ticket.ReadDoc(st.IndexPath()).Get("approval.kind")
	extra := map[string]interface{}{
		"consent":  map[string]string{"signal": consentEnv, "from": c.By, "started_by": c.StartedBy},
		"evidence": filled,
		"revision": designRevision(st),
	}
	if read != nil {
		extra["read"] = read
	}
	state, missing, err := approvalResolveWith(st, "approve", note, consentActor, extra)
	if err != nil {
		fmt.Fprintf(os.Stderr, "approval self-resolve: %v\n", err)
		os.Exit(1)
	}
	if missing {
		fmt.Fprintf(os.Stderr, "%s: no approval pending\n", env.Ticket)
		os.Exit(2)
	}
	if rec != nil && rec.Grant != nil {
		if err := foreman.Consume(rec.ID); err != nil {
			fmt.Fprintf(os.Stderr, "approval self-resolve: warning — grant budget not updated (%v)\n", err)
		}
	}
	detail, _ := json.Marshal(extra)
	line, _ := json.Marshal(map[string]string{
		"ts": learnings.Timestamp(), "skill": "autopilot", "tier": "taste",
		"type": "design-checkpoint", "ticket": env.Ticket,
		"choice":    kind + " auto-approved under standing consent",
		"rationale": note, "state": string(detail),
	})
	learnings.Append(learnings.AnalyticsDir(), string(line)+"\n")
	fmt.Fprintf(os.Stderr, "%s\nassumptions to name in your answer: %s\n", note, filled[assumptionsKey.canon])
	fmt.Println(state)
	os.Exit(0)
}
