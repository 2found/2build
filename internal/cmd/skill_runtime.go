package cmd

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/2found/2build/internal/agent"
	"github.com/2found/2build/internal/config"
	"github.com/2found/2build/internal/ticket"
	"github.com/spf13/cobra"
)

type skillUsage struct {
	Available    bool   `json:"available"`
	InputTokens  *int64 `json:"input_tokens"`
	OutputTokens *int64 `json:"output_tokens"`
	TotalTokens  *int64 `json:"total_tokens"`
	Reason       string `json:"reason,omitempty"`
	// Source names where observed usage came from; ByModel splits it.
	Source  string            `json:"source,omitempty"`
	ByModel []skillModelUsage `json:"by_model,omitempty"`
}

type skillRuntimeRecord struct {
	TS           string     `json:"ts"`
	Skill        string     `json:"skill"`
	Event        string     `json:"event"`
	InvocationID string     `json:"invocation_id"`
	Session      string     `json:"session"`
	Repo         string     `json:"repo"`
	Branch       string     `json:"branch"`
	Invoker      string     `json:"invoker"`
	Harness      string     `json:"harness"`
	Model        *string    `json:"model"`
	Effort       string     `json:"effort,omitempty"`
	AgentSession string     `json:"agent_session,omitempty"`
	Outcome      string     `json:"outcome,omitempty"`
	DurationS    *float64   `json:"duration_s,omitempty"`
	Usage        skillUsage `json:"provider_usage"`
}

func newSkillRuntimeCmd() *cobra.Command {
	return &cobra.Command{
		Use:                "skill {enter|exit} ...",
		Short:              "bootstrap skills and record local invocation lifecycle",
		DisableFlagParsing: true,
		RunE: func(_ *cobra.Command, args []string) error {
			runSkillRuntime(args)
			return nil
		},
	}
}

func runSkillRuntime(args []string) {
	if len(args) == 0 {
		failV2("USAGE", "skill needs enter|exit", false, nil, 2)
	}
	switch args[0] {
	case "enter":
		skillEnter(args[1:])
	case "exit":
		skillExit(args[1:])
	default:
		failV2("USAGE", "skill needs enter|exit", false, nil, 2)
	}
}

func skillEnter(args []string) {
	name := argValue(args, "--name")
	if name == "" || safeTicket(name) != name {
		failV2("USAGE", "skill enter requires --name NAME [--json]", false, nil, 2)
	}
	rec := currentSkillRuntimeRecord(name)
	if harness := strings.TrimSpace(argValue(args, "--harness")); harness != "" {
		rec.Harness = harness
	}
	if model := strings.TrimSpace(argValue(args, "--model")); model != "" {
		rec.Model = &model
	}
	rec.Event = "start"
	rec.InvocationID = newInvocationID()
	rec.Session = rec.InvocationID
	if !hasArg(args, "--json") {
		skillPreamble(rec)
		return
	}
	if err := appendSkillRuntime(rec); err != nil {
		failV2("IO_ERROR", err.Error(), false, nil, 1)
	}
	printV2Envelope(map[string]interface{}{
		"invocation_id": rec.InvocationID, "started_at": rec.TS, "harness": rec.Harness,
		"model": rec.Model, "provider_usage": rec.Usage, "telemetry": telemetryMode(),
	})
}

func skillExit(args []string) {
	id, outcome := argValue(args, "--invocation"), argValue(args, "--outcome")
	if open := argValue(args, "--name"); id == "" && open != "" {
		if id = openSkillInvocation(open); id == "" {
			failV2("NOT_FOUND", "no open "+open+" run in this session or repository", false, nil, 1)
		}
	}
	if id == "" || outcome == "" || safeTicket(id) != id {
		failV2("USAGE", "skill exit requires --invocation ID (or --name SKILL when the ID was lost) and --outcome STATUS", false, nil, 2)
	}
	rec := endedSkillRecord(id, outcome)
	inputText, outputText := argValue(args, "--input-tokens"), argValue(args, "--output-tokens")
	if inputText != "" || outputText != "" {
		input, inputErr := strconv.ParseInt(inputText, 10, 64)
		output, outputErr := strconv.ParseInt(outputText, 10, 64)
		if inputErr != nil || outputErr != nil || input < 0 || output < 0 {
			failV2("USAGE", "observed usage requires non-negative --input-tokens and --output-tokens", false, nil, 2)
		}
		total := input + output
		rec.Usage = skillUsage{Available: true, InputTokens: &input, OutputTokens: &output, TotalTokens: &total}
	}
	if duration := argValue(args, "--duration-s"); duration != "" {
		value, err := strconv.ParseFloat(duration, 64)
		if err != nil || value < 0 {
			failV2("USAGE", "--duration-s must be non-negative", false, nil, 2)
		}
		rec.DurationS = &value
	}
	if err := appendSkillRuntime(rec); err != nil {
		failV2("IO_ERROR", err.Error(), false, nil, 1)
	}
	_ = os.Remove(filepath.Join(ticket.SessionsDir(), id+".active"))
	printV2Envelope(map[string]interface{}{
		"invocation_id": id, "outcome": rec.Outcome, "duration_s": rec.DurationS,
		"provider_usage": rec.Usage, "telemetry": telemetryMode(),
	})
}

// endedSkillRecord builds the end row of a started run: its outcome, how long
// it took and what the session spent meanwhile.
func endedSkillRecord(id, outcome string) skillRuntimeRecord {
	name, started := findSkillStart(id)
	rec := currentSkillRuntimeRecord(name)
	rec.Event, rec.InvocationID, rec.Session, rec.Outcome = "end", id, id, normalizeSkillOutcome(outcome)
	if started.IsZero() {
		return rec
	}
	value := time.Since(started).Seconds()
	rec.DurationS = &value
	if usage, ok := observedClaudeUsage(started); ok {
		rec.Usage = usage
	}
	return rec
}

// closeOpenSkillRun logs the end of a skill's open run, for a command that
// is itself the end of the work. Telemetry never fails that command.
func closeOpenSkillRun(name, outcome string) {
	if id := openSkillInvocation(name); id != "" {
		_ = appendSkillRuntime(endedSkillRecord(id, outcome))
		_ = os.Remove(filepath.Join(ticket.SessionsDir(), id+".active"))
	}
}

// normalizeSkillOutcome folds the spellings skills pass to `bbs skill exit`
// (success, DONE, done, succeeded, BLOCKED, blocked, ...) into one lower-case
// vocabulary, so a success rate can be computed from the log. An outcome it
// does not know is kept, lower-cased: a telemetry row is never refused.
func normalizeSkillOutcome(raw string) string {
	s := strings.NewReplacer("-", "_", " ", "_").Replace(strings.ToLower(strings.TrimSpace(raw)))
	switch s {
	case "success", "succeeded", "done":
		return "success"
	case "error", "failed":
		return "error"
	case "abort", "aborted":
		return "abort"
	}
	return s
}

func currentSkillRuntimeRecord(name string) skillRuntimeRecord {
	harness := agent.Detect().Agent
	var model *string
	for _, key := range []string{"BABYSIT_MODEL", "CODEX_MODEL", "ANTHROPIC_MODEL", "OPENAI_MODEL"} {
		if value := strings.TrimSpace(os.Getenv(key)); value != "" {
			model = &value
			break
		}
	}
	if model == nil && telemetryMode() != "off" {
		if value := claudeSessionModel(); value != "" {
			model = &value
		}
	}
	repo, branch := filepath.Base(gitOut("rev-parse", "--show-toplevel")), gitOut("branch", "--show-current")
	if repo == "." || repo == "" {
		repo = "unknown"
	}
	if branch == "" {
		branch = "unknown"
	}
	return skillRuntimeRecord{
		TS: time.Now().UTC().Format(time.RFC3339), Skill: name, Repo: repo, Branch: branch,
		Invoker: actorRole(), Harness: harness, Model: model,
		Effort: os.Getenv("CLAUDE_EFFORT"), AgentSession: os.Getenv("CLAUDE_CODE_SESSION_ID"),
		Usage: skillUsage{Available: false, Reason: "provider_usage_unavailable"},
	}
}

func newInvocationID() string {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err == nil {
		return "skill-" + hex.EncodeToString(b)
	}
	return fmt.Sprintf("skill-%d", time.Now().UnixNano())
}

func telemetryMode() string {
	if value, ok := config.Get("telemetry"); ok && value == "off" {
		return "off"
	}
	return "local"
}

func skillUsagePath() string {
	if path := os.Getenv("BABYSIT_ANALYTICS_DIR"); path != "" {
		return filepath.Join(path, "skill-usage.jsonl")
	}
	return filepath.Join(config.Dir(), "analytics", "skill-usage.jsonl")
}

func appendSkillRuntime(rec skillRuntimeRecord) error {
	if telemetryMode() == "off" {
		return nil
	}
	path := skillUsagePath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(b, '\n'))
	return err
}

func findSkillStart(id string) (string, time.Time) {
	if telemetryMode() == "off" {
		return "unknown", time.Time{}
	}
	f, err := os.Open(skillUsagePath())
	if err != nil {
		return "unknown", time.Time{}
	}
	defer f.Close()
	name := "unknown"
	var started time.Time
	scanner := bufio.NewScanner(f)
	scanner.Buffer(nil, 1<<20) // an end row lists usage per model
	for scanner.Scan() {
		var row skillRuntimeRecord
		if json.Unmarshal(scanner.Bytes(), &row) == nil && row.InvocationID == id && row.Event == "start" {
			name = row.Skill
			started, _ = time.Parse(time.RFC3339, row.TS)
		}
	}
	return name, started
}

// openSkillInvocation finds the latest run of a skill that never logged its
// end: this agent session's first, else this repository's. A long run loses
// its invocation ID to compaction, and a Team lead closes days after it began.
func openSkillInvocation(name string) string {
	if telemetryMode() == "off" {
		return ""
	}
	f, err := os.Open(skillUsagePath())
	if err != nil {
		return ""
	}
	defer f.Close()
	here := currentSkillRuntimeRecord(name)
	var starts []skillRuntimeRecord
	ended := map[string]bool{}
	scanner := bufio.NewScanner(f)
	scanner.Buffer(nil, 1<<20)
	for scanner.Scan() {
		var row skillRuntimeRecord
		if json.Unmarshal(scanner.Bytes(), &row) != nil || row.Skill != name || row.InvocationID == "" {
			continue
		}
		if row.Event == "end" {
			ended[row.InvocationID] = true
		} else if row.Event == "start" {
			starts = append(starts, row)
		}
	}
	inRepo := ""
	for i := len(starts) - 1; i >= 0; i-- {
		row := starts[i]
		if ended[row.InvocationID] {
			continue
		}
		if here.AgentSession != "" && row.AgentSession == here.AgentSession {
			return row.InvocationID
		}
		if inRepo == "" && row.Repo == here.Repo {
			inRepo = row.InvocationID
		}
	}
	return inRepo
}
