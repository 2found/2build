package dashboard

// The history, `GET /api/log`: what happened to tickets, what agents decided,
// which skills ran. Too large and too rarely read for the poll.

import (
	"bytes"
	"cmp"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/2found/2build/internal/ticket"
)

// Log is the history of one project, or of all: newest first, each list cut at
// the limit; totals and rollup count everything.
type Log struct {
	Timeline  []json.RawMessage `json:"timeline"`
	Decisions []json.RawMessage `json:"decisions"`
	Skills    []json.RawMessage `json:"skills"`
	Journal   []string          `json:"journal"` // free text, never filtered
	Totals    Totals            `json:"totals"`
	Rollup    Rollup            `json:"rollup"`
}

// Totals counts the rows before the cut.
type Totals struct {
	Timeline  int `json:"timeline"`
	Decisions int `json:"decisions"`
	Skills    int `json:"skills"`
}

// Rollup sums the skill runs that reported an outcome.
type Rollup struct {
	PerSkill []SkillRuns    `json:"per_skill"`
	PerDay   []DayRuns      `json:"per_day"`
	Outcome  []OutcomeCount `json:"outcome"`
}

// SkillRuns is one skill's runs.
type SkillRuns struct {
	Skill   string  `json:"skill"`
	Runs    int     `json:"runs"`
	TotalS  float64 `json:"total_s"`
	Success int     `json:"success"`
	Error   int     `json:"error"`
}

// DayRuns is the runs of one day.
type DayRuns struct {
	Day  string `json:"day"`
	Runs int    `json:"runs"`
}

// OutcomeCount is the runs that ended one way.
type OutcomeCount struct {
	Outcome string `json:"outcome"`
	Count   int    `json:"count"`
}

// logRow is a JSONL line with what filtering, ordering and the rollup read.
type logRow struct {
	raw            json.RawMessage
	ts             string
	ticket, name   string // whose it is: a ticket, else a project or repo name
	skill, outcome string
	seconds        float64
}

// Log reads the history of project, "" for all.
func (s *Store) Log(stateDir, project string, limit int) Log {
	s.logMu.Lock()
	defer s.logMu.Unlock()

	var timeline []logRow
	owners := map[string][]string{} // ticket → the projects holding it
	for _, dir := range sortedDirs(filepath.Join(stateDir, "projects")) {
		slug := filepath.Base(dir)
		ids, _ := ticket.TicketIDs(dir)
		for _, id := range ids {
			owners[id] = append(owners[id], slug)
			if project != "" && project != slug {
				continue
			}
			rows, _ := Cached(&s.logs, filepath.Join(dir, "tickets", id, "history.jsonl"), func(path string) ([]logRow, error) {
				return readRows(path, map[string]any{"ticket": id, "project": slug})
			})
			timeline = append(timeline, rows...)
		}
	}
	global := func(name string) []logRow {
		rows, _ := Cached(&s.logs, filepath.Join(stateDir, name), func(path string) ([]logRow, error) {
			return readRows(path, nil)
		})
		if project == "" {
			return slices.Clone(rows)
		}
		var out []logRow
		for _, r := range rows {
			// A repo is named by its folder, the end of the project's slug.
			held, known := owners[r.ticket]
			if known && slices.Contains(held, project) ||
				!known && r.name != "" && (r.name == project || strings.HasSuffix(project, "-"+r.name)) {
				out = append(out, r)
			}
		}
		return out
	}
	decisions := global("analytics/decisions.jsonl")
	skills := global("analytics/skill-usage.jsonl")
	// A project's read leaves the other projects' histories untouched, so only
	// a read of all may drop what it did not ask for.
	if project == "" {
		s.logs.Sweep()
	}

	out := Log{
		Totals: Totals{Timeline: len(timeline), Decisions: len(decisions), Skills: len(skills)},
		Rollup: rollup(skills), Journal: []string{},
	}
	out.Timeline = newest(timeline, limit)
	out.Decisions = newest(decisions, limit)
	out.Skills = newest(skills, limit)
	b, _ := os.ReadFile(filepath.Join(stateDir, "journal.log"))
	if text := strings.TrimRight(string(b), "\n"); text != "" {
		lines := strings.Split(text, "\n")
		slices.Reverse(lines)
		out.Journal = lines[:min(limit, len(lines))]
	}
	return out
}

// readRows parses the lines that are JSON objects; add is stamped on each.
func readRows(path string, add map[string]any) ([]logRow, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out []logRow
	for _, line := range bytes.Split(b, []byte("\n")) {
		var m map[string]any
		if json.Unmarshal(line, &m) != nil || m == nil {
			continue
		}
		str := func(keys ...string) string {
			for _, k := range keys {
				if s, _ := m[k].(string); s != "" {
					return s
				}
			}
			return ""
		}
		r := logRow{raw: line, ts: str("ts", "timestamp"), ticket: str("ticket"),
			name: str("slug", "_repo_slug", "project", "repo"), skill: str("skill"), outcome: str("outcome")}
		r.seconds, _ = m["duration_s"].(float64)
		// A ticket's worktree is named <ticket>_<slug>.
		if id, _, ok := strings.Cut(r.name, "_"); ok && r.ticket == "" && strings.HasPrefix(id, "bs-") {
			r.ticket = id
		}
		if add != nil {
			maps.Copy(m, add)
			r.raw, _ = json.Marshal(m)
		}
		out = append(out, r)
	}
	return out, nil
}

// newest orders rows in place and returns the first limit.
func newest(rows []logRow, limit int) []json.RawMessage {
	slices.SortStableFunc(rows, func(a, b logRow) int { return cmp.Compare(b.ts, a.ts) })
	out := []json.RawMessage{}
	for _, r := range rows[:min(limit, len(rows))] {
		out = append(out, r.raw)
	}
	return out
}

func rollup(rows []logRow) Rollup {
	skills, days, outcomes := map[string]*SkillRuns{}, map[string]int{}, map[string]int{}
	for _, r := range rows {
		// A start row, and an audit row, is not a run.
		if r.skill == "" || r.outcome == "" {
			continue
		}
		e := skills[r.skill]
		if e == nil {
			e = &SkillRuns{Skill: r.skill}
			skills[r.skill] = e
		}
		e.Runs++
		e.TotalS += r.seconds
		switch r.outcome {
		case "success":
			e.Success++
		case "error":
			e.Error++
		}
		days[r.ts[:min(10, len(r.ts))]]++
		outcomes[r.outcome]++
	}
	out := Rollup{PerSkill: []SkillRuns{}, PerDay: []DayRuns{}, Outcome: []OutcomeCount{}}
	for _, k := range slices.Sorted(maps.Keys(skills)) {
		out.PerSkill = append(out.PerSkill, *skills[k])
	}
	slices.SortStableFunc(out.PerSkill, func(a, b SkillRuns) int { return b.Runs - a.Runs })
	for _, day := range slices.Sorted(maps.Keys(days)) {
		out.PerDay = append(out.PerDay, DayRuns{day, days[day]})
	}
	for _, o := range slices.Sorted(maps.Keys(outcomes)) {
		out.Outcome = append(out.Outcome, OutcomeCount{o, outcomes[o]})
	}
	slices.SortStableFunc(out.Outcome, func(a, b OutcomeCount) int { return b.Count - a.Count })
	return out
}
