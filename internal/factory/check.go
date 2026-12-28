package factory

import (
	"fmt"
	"slices"
	"strings"
)

// Check reports what is wrong between the files of a loaded factory. It is
// static and offline, and every walk of a workflow visits a stage once, so
// cycles end.
func Check(f *Factory) []Problem {
	var out []Problem
	for _, w := range f.Workflows {
		out = append(out, f.checkWorkflow(w)...)
	}
	return out
}

func (f *Factory) checkWorkflow(w Workflow) []Problem {
	var out []Problem
	report := func(code string, line int, stage, role, format string, args ...any) {
		out = append(out, Problem{Code: code, File: w.File, Line: line, Stage: stage, Role: role, Text: fmt.Sprintf(format, args...)})
	}
	if len(w.Stages) == 0 {
		return nil // the reader has said why
	}
	has := func(id string) bool { return w.stageIndex(id) >= 0 }

	// References.
	var starts []string
	for _, e := range w.Start {
		if has(e.To) {
			starts = append(starts, e.To)
		} else if e.To != endStage {
			report(MissingStage, e.Line, e.To, "", "`start.to` names stage %q, which this workflow does not have", e.To)
		}
	}
	if len(w.Start) == 0 {
		report(MissingStage, w.Line, "", "", "`start.to` is missing, so no stage is reached")
	}
	steps := map[string]string{}
	for _, s := range w.Stages {
		for _, e := range s.To {
			if e.To != endStage && !has(e.To) {
				report(MissingStage, e.Line, s.ID, "", "`to` names stage %q, which this workflow does not have", e.To)
			}
		}
		if _, ok := f.role(s.Worker); s.Worker != "" && !ok {
			report(MissingRole, s.Line, s.ID, s.Worker, "worker %q has no roles/%s.yaml", s.Worker, s.Worker)
		}
		for _, step := range s.Steps {
			key := strings.ToLower(step)
			if other, ok := steps[key]; ok && other != s.ID {
				report(DuplicateStep, s.Line, s.ID, "", "step %q is already listed by stage %s", step, other)
				continue
			}
			steps[key] = s.ID
		}
	}
	for _, g := range w.Gates {
		if g.After == "" {
			report(MissingStage, g.Line, "", "", "gate %q has no `after`", g.ID)
		} else if !has(g.After) {
			report(MissingStage, g.Line, g.After, "", "gate %q comes after stage %q, which this workflow does not have", g.ID, g.After)
		}
	}

	// Paths.
	reached := map[string]bool{}
	for queue := starts; len(queue) > 0; queue = queue[1:] {
		i := w.stageIndex(queue[0])
		if i < 0 || reached[queue[0]] {
			continue
		}
		reached[queue[0]] = true
		for _, e := range w.Stages[i].To {
			queue = append(queue, e.To)
		}
	}
	for _, s := range w.Stages {
		if len(starts) > 0 && !reached[s.ID] {
			report(Unreachable, s.Line, s.ID, "", "nothing leads to this stage")
		}
		switch {
		case len(s.To) == 0:
			report(NoWayOut, s.Line, s.ID, "", "this stage has no `to`")
		case w.pathToEnd(s.ID, nil) == nil:
			report(NoWayOut, s.Line, s.ID, "", "no path from this stage reaches `end`")
		}
		author, ok := f.role(s.Worker)
		if !ok || len(author.Edits) == 0 || f.brokenRole {
			continue
		}
		// A reviewer's own fixes are part of its review, but only of somebody
		// else's work: `reviews: true` on the builder must not excuse it.
		if author.Reviews && !w.reaches(starts, s.ID, func(t Stage) bool {
			r, ok := f.role(t.Worker)
			return ok && r.ID != author.ID && covers(r.Edits, author.Edits)
		}) {
			continue
		}
		reviewed := func(t Stage) bool {
			r, ok := f.role(t.Worker)
			return ok && r.ID != author.ID && r.Reviews
		}
		if path := w.pathToEnd(s.ID, reviewed); path != nil {
			report(UnreviewedEdit, s.Line, s.ID, author.ID,
				"nobody but %s sees the edit on the path %s", author.ID, strings.Join(path, " → "))
		}
	}
	slices.SortStableFunc(out, func(a, b Problem) int { return a.Line - b.Line })
	return out
}

// covers reports whether an editor of `by` may have written all that `of` may.
func covers(by, of []string) bool {
	return slices.Contains(by, "**") || !slices.ContainsFunc(of, func(p string) bool { return !slices.Contains(by, p) })
}

// reaches reports whether `to` can be entered from starts without passing a
// stage `stop` accepts.
func (w Workflow) reaches(starts []string, to string, stop func(Stage) bool) bool {
	seen := map[string]bool{}
	for queue := slices.Clone(starts); len(queue) > 0; queue = queue[1:] {
		if queue[0] == to {
			return true
		}
		i := w.stageIndex(queue[0])
		if i < 0 || seen[queue[0]] || stop(w.Stages[i]) {
			continue
		}
		seen[queue[0]] = true
		for _, e := range w.Stages[i].To {
			queue = append(queue, e.To)
		}
	}
	return false
}

// pathToEnd returns a shortest path from stage `from` to end that enters no
// stage `stop` accepts, or nil when there is none.
func (w Workflow) pathToEnd(from string, stop func(Stage) bool) []string {
	before := map[string]string{from: ""}
	for queue := []string{from}; len(queue) > 0; queue = queue[1:] {
		for _, e := range w.Stages[w.stageIndex(queue[0])].To {
			if e.To == endStage {
				path := []string{endStage}
				for id := queue[0]; id != ""; id = before[id] {
					path = append(path, id)
				}
				slices.Reverse(path)
				return path
			}
			i := w.stageIndex(e.To)
			if _, seen := before[e.To]; seen || i < 0 || (stop != nil && stop(w.Stages[i])) {
				continue
			}
			before[e.To] = queue[0]
			queue = append(queue, e.To)
		}
	}
	return nil
}
