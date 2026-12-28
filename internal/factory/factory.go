// Package factory owns the factory files: the roles and workflows a project
// declares under .babysit/factory/, the built-in default that describes what
// 2factory does without them, the static check, the mapping from a workflow step
// to a stage, and the view the dashboard draws.
//
// A *Factory may be shared between callers (the built-in default and everything
// a Cache returns are). Treat it as read-only.
package factory

import (
	"encoding/json"
	"slices"
	"strings"
	"time"
)

// Folder is where a project keeps its factory, relative to the repository root.
const Folder = ".babysit/factory"

const (
	endStage  = "end" // reserved `to` target: the work is over
	floorID   = "default"
	floorFile = "workflows/" + floorID + ".yaml"
)

// Text is a string, or an English string with its Vietnamese one.
type Text struct{ En, Vi string }

// MarshalJSON keeps the two shapes of the files: "x" or {"en":"x","vi":"y"}.
func (t Text) MarshalJSON() ([]byte, error) {
	if t.Vi == "" {
		return json.Marshal(t.En)
	}
	return json.Marshal(map[string]string{"en": t.En, "vi": t.Vi})
}

func (t Text) String() string { return t.En }

// Factory is one project's roles and workflows.
type Factory struct {
	Name      Text   // empty when factory.yaml names none: callers show the project slug
	Dir       string // the factory folder; "" for the built-in default
	Roles     []Role
	Workflows []Workflow // workflows/default.yaml first, then by file name

	brokenRole bool // a role file did not parse, so who reviews is unknown
}

// Role is roles/<id>.yaml: who does a stage's work and what they may change.
type Role struct {
	ID      string
	Label   Text
	Does    Text
	Edits   []string
	Records []string // bookkeeping files; not edits that need review
	Reviews bool
	Never   []Text
}

// Workflow is workflows/<id>.yaml.
type Workflow struct {
	ID, File string
	Line     int
	Start    []Edge
	Stages   []Stage // file order is room order
	Gates    []Gate
}

// Stage is one station of a workflow.
type Stage struct {
	ID     string
	Label  Text
	Worker string   // a role id; "" when nobody works here
	Steps  []string // checkpoint steps and task kinds, `*` matching any run
	To     []Edge
	Prompt Text
	Line   int
}

// Edge is one `to` entry: a stage id or "end".
type Edge struct {
	To   string
	When Text
	Line int
}

// Gate is a place where a person is asked, after a stage.
type Gate struct {
	ID       string
	Label    Text
	After    string
	When     Text
	Prompt   Text
	Approval []string // approval kinds that wait at this gate
	Line     int
}

// Problem is one thing `bbs factory check` found. File is relative to Folder.
type Problem struct {
	Code  string `json:"code,omitempty"`
	File  string `json:"file,omitempty"`
	Line  int    `json:"line,omitempty"`
	Stage string `json:"stage,omitempty"`
	Role  string `json:"role,omitempty"`
	Text  string `json:"text,omitempty"`
}

// The problem codes.
const (
	UnknownField   = "unknown_field"
	BadYAML        = "bad_yaml"
	MissingStage   = "missing_stage"
	MissingRole    = "missing_role"
	Unreachable    = "unreachable"
	NoWayOut       = "no_way_out"
	UnreviewedEdit = "unreviewed_edit"
	DuplicateStep  = "duplicate_step"
	MissingDefault = "missing_default"
)

// Floor is the workflow the floor draws; the zero Workflow when the files have
// no readable workflows/default.yaml.
func (f *Factory) Floor() Workflow {
	if len(f.Workflows) > 0 && f.Workflows[0].ID == floorID {
		return f.Workflows[0]
	}
	return Workflow{}
}

func (f *Factory) role(id string) (Role, bool) {
	i := slices.IndexFunc(f.Roles, func(r Role) bool { return r.ID == id })
	if i < 0 {
		return Role{}, false
	}
	return f.Roles[i], true
}

func (w Workflow) stageIndex(id string) int {
	return slices.IndexFunc(w.Stages, func(s Stage) bool { return s.ID == id })
}

// View is the `factory` object of UI contract v1. fallback is what Cache.Get
// returned; problems are those of the files, which after a fallback are not the
// files drawn. An unnamed factory has name "": the caller puts the slug there.
// A zero at leaves check.at out: the poll carries no clock.
func (f *Factory) View(problems []Problem, fallback string, at time.Time) map[string]any {
	floor := f.Floor()

	roles := []map[string]any{}
	for _, r := range f.rolesInFloorOrder() {
		never := append([]Text{}, r.Never...)
		row := map[string]any{"id": r.ID, "label": r.Label, "edits": append([]string{}, r.Edits...), "reviews": r.Reviews, "never": never}
		if len(r.Records) > 0 {
			row["records"] = slices.Clone(r.Records)
		}
		roles = append(roles, row)
	}

	stages := []map[string]any{}
	for i, s := range floor.Stages {
		next, fail := []string{}, ""
		for _, e := range s.To {
			j := floor.stageIndex(e.To)
			if j < 0 || slices.Contains(next, e.To) {
				continue
			}
			next = append(next, e.To)
			if j < i && fail == "" {
				fail = e.To
			}
		}
		row := map[string]any{"id": s.ID, "label": s.Label, "next": next}
		if s.Worker != "" {
			row["role"] = s.Worker
		}
		if fail != "" {
			row["fail"] = fail
		}
		stages = append(stages, row)
	}

	gates := []map[string]any{}
	for _, g := range floor.Gates {
		gates = append(gates, map[string]any{"id": g.ID, "after": g.After, "label": g.Label})
	}

	found := []map[string]any{}
	for _, p := range problems {
		row := map[string]any{"code": p.Code, "file": p.File, "text": p.Text}
		if p.Line > 0 {
			row["line"] = p.Line
		}
		if p.Stage != "" {
			row["stage"] = p.Stage
		}
		found = append(found, row)
	}

	// The folder is named relative to the repository: the view reaches pages
	// that must not learn where a checkout sits on this machine.
	var source any
	if f.Dir != "" {
		source = Folder + "/"
	}
	check := map[string]any{"problems": found}
	if !at.IsZero() {
		check["at"] = at.UTC().Format(time.RFC3339)
	}
	view := map[string]any{
		"name": f.Name, "source": source,
		"roles": roles, "stages": stages, "gates": gates, "check": check,
	}
	if fallback != "" {
		view["fallback"] = fallback
	}
	return view
}

// rolesInFloorOrder lists the roles as the floor meets them, the rest by id.
func (f *Factory) rolesInFloorOrder() []Role {
	stages := f.Floor().Stages
	at := func(r Role) int {
		if i := slices.IndexFunc(stages, func(s Stage) bool { return s.Worker == r.ID }); i >= 0 {
			return i
		}
		return len(stages)
	}
	roles := slices.Clone(f.Roles)
	slices.SortStableFunc(roles, func(a, b Role) int {
		if d := at(a) - at(b); d != 0 {
			return d
		}
		return strings.Compare(a.ID, b.ID)
	})
	return roles
}
