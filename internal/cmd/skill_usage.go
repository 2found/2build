package cmd

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// skillModelUsage is one (thread, model, effort) share of a skill run.
type skillModelUsage struct {
	Thread           string `json:"thread"` // main | subagent
	Model            string `json:"model"`
	Effort           string `json:"effort,omitempty"`
	Runs             int    `json:"runs"` // transcripts: 1 for main, one per subagent
	Turns            int    `json:"turns"`
	InputTokens      int64  `json:"input_tokens"`
	OutputTokens     int64  `json:"output_tokens"`
	CacheReadTokens  int64  `json:"cache_read_tokens"`
	CacheWriteTokens int64  `json:"cache_write_tokens"`
}

type claudeTurn struct {
	model, effort                 string
	input, output, cacheR, cacheW int64
}

// claudeTranscript locates the running Claude Code session's log.
func claudeTranscript() string {
	id := os.Getenv("CLAUDE_CODE_SESSION_ID")
	if id == "" || safeTicket(id) != id {
		return ""
	}
	root := os.Getenv("CLAUDE_CONFIG_DIR")
	if root == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		root = filepath.Join(home, ".claude")
	}
	if found, _ := filepath.Glob(filepath.Join(root, "projects", "*", id+".jsonl")); len(found) > 0 {
		return found[0]
	}
	return ""
}

// claudeTurns reads the model turns a transcript logged at or after since. A
// message is logged once per content block; the last copy has its final usage.
func claudeTurns(path string, since time.Time) map[string]claudeTurn {
	turns := map[string]claudeTurn{}
	f, err := os.Open(path)
	if err != nil {
		return turns
	}
	defer f.Close()
	r := bufio.NewReaderSize(f, 1<<20)
	for {
		line, err := r.ReadBytes('\n')
		if bytes.Contains(line, []byte(`"usage"`)) && bytes.Contains(line, []byte(`"assistant"`)) {
			var row struct {
				Type      string    `json:"type"`
				Timestamp time.Time `json:"timestamp"`
				Effort    string    `json:"effort"`
				Message   struct {
					ID    string `json:"id"`
					Model string `json:"model"`
					Usage *struct {
						Input  int64 `json:"input_tokens"`
						Output int64 `json:"output_tokens"`
						CacheR int64 `json:"cache_read_input_tokens"`
						CacheW int64 `json:"cache_creation_input_tokens"`
					} `json:"usage"`
				} `json:"message"`
			}
			if json.Unmarshal(line, &row) == nil && row.Type == "assistant" && row.Message.Usage != nil &&
				!row.Timestamp.Before(since) && !strings.HasPrefix(row.Message.Model, "<") {
				u := row.Message.Usage
				turns[row.Message.ID] = claudeTurn{model: row.Message.Model, effort: row.Effort,
					input: u.Input, output: u.Output, cacheR: u.CacheR, cacheW: u.CacheW}
			}
		}
		if err != nil {
			return turns
		}
	}
}

// claudeUsageSince totals what the session spent from since until now, its
// subagents included. It is the session's window, not the skill's own share:
// a skill that ran inside another is counted in both rows. ok is false when
// the harness left no readable log.
func claudeUsageSince(since time.Time) (rows []skillModelUsage, ok bool) {
	main := claudeTranscript()
	if main == "" || since.IsZero() {
		return nil, false
	}
	totals := map[[3]string]*skillModelUsage{}
	add := func(thread, path string) {
		seen := map[[3]string]bool{}
		for _, t := range claudeTurns(path, since) {
			key := [3]string{thread, t.model, t.effort}
			row := totals[key]
			if row == nil {
				row = &skillModelUsage{Thread: thread, Model: t.model, Effort: t.effort}
				totals[key] = row
			}
			if !seen[key] {
				seen[key] = true
				row.Runs++
			}
			row.Turns++
			row.InputTokens += t.input
			row.OutputTokens += t.output
			row.CacheReadTokens += t.cacheR
			row.CacheWriteTokens += t.cacheW
		}
	}
	add("main", main)
	subs, _ := filepath.Glob(filepath.Join(strings.TrimSuffix(main, ".jsonl"), "subagents", "agent-*.jsonl"))
	for _, path := range subs {
		if info, err := os.Stat(path); err == nil && !info.ModTime().Before(since) {
			add("subagent", path)
		}
	}
	for _, row := range totals {
		rows = append(rows, *row)
	}
	sort.Slice(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		return a.Thread+a.Model+a.Effort < b.Thread+b.Model+b.Effort
	})
	return rows, len(rows) > 0
}

// observedClaudeUsage folds the per-model rows into the record's usage.
func observedClaudeUsage(since time.Time) (skillUsage, bool) {
	rows, ok := claudeUsageSince(since)
	if !ok {
		return skillUsage{}, false
	}
	var input, output, total int64
	for _, r := range rows {
		input += r.InputTokens + r.CacheReadTokens + r.CacheWriteTokens
		output += r.OutputTokens
	}
	total = input + output
	return skillUsage{Available: true, InputTokens: &input, OutputTokens: &output, TotalTokens: &total,
		Source: "claude_session_window", ByModel: rows}, true
}

// claudeSessionModel is the model of the session's latest turn. A skill that
// a subagent runs shares the session id, so this is the session's model; the
// exit row's by_model names what each thread really ran on.
func claudeSessionModel() string {
	path := claudeTranscript()
	if path == "" {
		return ""
	}
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	const tail = 4 << 20 // the last turn is near the end of a long log
	if info, err := f.Stat(); err == nil && info.Size() > tail {
		_, _ = f.Seek(-tail, io.SeekEnd)
	}
	data, _ := io.ReadAll(f)
	lines := bytes.Split(data, []byte("\n"))
	for i := len(lines) - 1; i >= 0; i-- {
		if !bytes.Contains(lines[i], []byte(`"assistant"`)) {
			continue
		}
		var row struct {
			Type    string `json:"type"`
			Message struct {
				Model string `json:"model"`
			} `json:"message"`
		}
		if json.Unmarshal(lines[i], &row) == nil && row.Type == "assistant" &&
			row.Message.Model != "" && !strings.HasPrefix(row.Message.Model, "<") {
			return row.Message.Model
		}
	}
	return ""
}
