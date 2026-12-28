package factory

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// The files are read node by node so a problem has its line, an unknown key is
// named and the order of stages and gates is kept. The walk is as deep as the
// format, never as deep as the input, so aliases cannot make it loop.

type reader struct {
	file        string
	stage, role string // the subject of the problems found now
	problems    *[]Problem
}

type entry struct {
	key        string
	keyAt, val *yaml.Node
}

func (r *reader) report(code string, line int, format string, args ...any) {
	*r.problems = append(*r.problems, Problem{Code: code, File: r.file, Line: line,
		Stage: r.stage, Role: r.role, Text: fmt.Sprintf(format, args...)})
}

func (r *reader) bad(n *yaml.Node, format string, args ...any) {
	r.report(BadYAML, n.Line, format, args...)
}

var yamlLine = regexp.MustCompile(`line (\d+): `)

// document returns the file's one YAML document.
func (r *reader) document(fsys fs.FS) (*yaml.Node, bool) {
	b, err := fs.ReadFile(fsys, r.file)
	if err != nil {
		r.report(BadYAML, 0, "cannot read the file: %v", errors.Unwrap(err))
		return nil, false
	}
	dec := yaml.NewDecoder(bytes.NewReader(b))
	var doc, more yaml.Node
	err = dec.Decode(&doc)
	if errors.Is(err, io.EOF) {
		return &yaml.Node{Kind: yaml.MappingNode, Line: 1}, true
	}
	if err == nil {
		if err = dec.Decode(&more); errors.Is(err, io.EOF) {
			return doc.Content[0], true
		}
		if err == nil {
			r.bad(&more, "one YAML document per file")
			return nil, false
		}
	}
	msg, line := strings.TrimPrefix(err.Error(), "yaml: "), 0
	if m := yamlLine.FindStringSubmatch(msg); m != nil {
		line, _ = strconv.Atoi(m[1])
		msg = strings.Replace(msg, m[0], "", 1)
	}
	r.report(BadYAML, line, "%s", msg)
	return nil, false
}

func resolve(n *yaml.Node) *yaml.Node {
	if n.Kind == yaml.AliasNode && n.Alias != nil {
		return n.Alias
	}
	return n
}

func isNull(n *yaml.Node) bool { return n.Kind == yaml.ScalarNode && n.Tag == "!!null" }

// entries lists a mapping's keys in file order, leaving out `x-*` ones. With
// known keys given, any other is a problem. A null value is an empty mapping.
func (r *reader) entries(n *yaml.Node, what string, known ...string) []entry {
	n = resolve(n)
	if isNull(n) {
		return nil
	}
	if n.Kind != yaml.MappingNode {
		r.bad(n, "%s must be a mapping", what)
		return nil
	}
	var out []entry
	seen := map[string]bool{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k := n.Content[i]
		switch {
		case strings.HasPrefix(k.Value, "x-"):
		case seen[k.Value]:
			r.bad(k, "%q is written twice in %s", k.Value, what)
		case len(known) > 0 && !slices.Contains(known, k.Value):
			r.report(UnknownField, k.Line, "unknown field %q in %s", k.Value, what)
		default:
			seen[k.Value] = true
			out = append(out, entry{k.Value, k, resolve(n.Content[i+1])})
		}
	}
	return out
}

func (r *reader) items(n *yaml.Node, what string) []*yaml.Node {
	n = resolve(n)
	if isNull(n) {
		return nil
	}
	if n.Kind != yaml.SequenceNode {
		r.bad(n, "%s must be a list", what)
		return nil
	}
	out := make([]*yaml.Node, len(n.Content))
	for i, c := range n.Content {
		out[i] = resolve(c)
	}
	return out
}

func (r *reader) str(n *yaml.Node, what string) string {
	n = resolve(n)
	if n.Kind != yaml.ScalarNode || isNull(n) || n.Value == "" {
		r.bad(n, "%s must be a word or a sentence", what)
		return ""
	}
	return n.Value
}

func (r *reader) strs(n *yaml.Node, what string) []string {
	var out []string
	for _, c := range r.items(n, what) {
		if s := r.str(c, "an entry of "+what); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func (r *reader) text(n *yaml.Node, what string) Text {
	n = resolve(n)
	if n.Kind != yaml.MappingNode {
		return Text{En: r.str(n, what)}
	}
	var t Text
	for _, e := range r.entries(n, what, "en", "vi") {
		if e.key == "en" {
			t.En = r.str(e.val, what+".en")
		} else {
			t.Vi = r.str(e.val, what+".vi")
		}
	}
	if t.En == "" {
		r.bad(n, "%s needs `en`", what)
	}
	return t
}

func (r *reader) meta(doc *yaml.Node, f *Factory) {
	schema := false
	for _, e := range r.entries(doc, "factory.yaml", "schema", "name") {
		switch e.key {
		case "schema":
			schema = true
			if e.val.Value != "1" {
				r.bad(e.val, "schema must be 1")
			}
		case "name":
			f.Name = r.text(e.val, "name")
		}
	}
	if !schema {
		r.bad(doc, "schema must be 1")
	}
}

func (r *reader) readRole(doc *yaml.Node, role *Role) {
	for _, e := range r.entries(doc, "a role", "name", "does", "edits", "records", "reviews", "never") {
		switch e.key {
		case "name":
			role.Label = r.text(e.val, "name")
		case "does":
			role.Does = r.text(e.val, "does")
		case "edits":
			role.Edits = r.strs(e.val, "edits")
		case "records":
			role.Records = r.strs(e.val, "records")
		case "reviews":
			if e.val.Tag != "!!bool" || e.val.Decode(&role.Reviews) != nil {
				r.bad(e.val, "reviews must be true or false")
			}
		case "never":
			for _, c := range r.items(e.val, "never") {
				role.Never = append(role.Never, r.text(c, "an entry of never"))
			}
		}
	}
}

func (r *reader) readWorkflow(doc *yaml.Node, w *Workflow) {
	var blueprint *yaml.Node
	for _, e := range r.entries(doc, "a workflow file", "blueprint") {
		blueprint, w.Line = e.val, e.keyAt.Line
	}
	if blueprint == nil {
		r.bad(doc, "no `blueprint`")
		return
	}
	for _, e := range r.entries(blueprint, "blueprint", "start", "stages", "gates") {
		switch e.key {
		case "start":
			for _, s := range r.entries(e.val, "start", "to") {
				w.Start = r.edges(s.val)
			}
		case "stages":
			for _, s := range r.entries(e.val, "stages") {
				if s.key == endStage {
					r.bad(s.keyAt, "`end` is reserved and cannot name a stage")
					continue
				}
				w.Stages = append(w.Stages, r.readStage(s))
			}
		case "gates":
			for _, g := range r.entries(e.val, "gates") {
				w.Gates = append(w.Gates, r.readGate(g))
			}
		}
	}
	if len(w.Stages) == 0 {
		r.bad(blueprint, "blueprint has no stages")
	}
}

func (r *reader) readStage(s entry) Stage {
	r.stage = s.key
	defer func() { r.stage = "" }()
	stage := Stage{ID: s.key, Label: Text{En: s.key}, Line: s.keyAt.Line}
	for _, e := range r.entries(s.val, "a stage", "displayName", "worker", "steps", "to", "prompt") {
		switch e.key {
		case "displayName":
			stage.Label = r.text(e.val, "displayName")
		case "worker":
			stage.Worker = r.str(e.val, "worker")
		case "steps":
			stage.Steps = r.strs(e.val, "steps")
		case "to":
			stage.To = r.edges(e.val)
		case "prompt":
			stage.Prompt = r.text(e.val, "prompt")
		}
	}
	return stage
}

// edges reads `to`: a stage id, or a list of ids and {stage, when}.
func (r *reader) edges(n *yaml.Node) []Edge {
	n = resolve(n)
	nodes := []*yaml.Node{n}
	if n.Kind != yaml.ScalarNode {
		nodes = r.items(n, "to")
	} else if isNull(n) {
		nodes = nil
	}
	var out []Edge
	for _, c := range nodes {
		edge := Edge{Line: c.Line}
		if c.Kind == yaml.MappingNode {
			for _, e := range r.entries(c, "a `to` entry", "stage", "when") {
				if e.key == "stage" {
					edge.To = r.str(e.val, "stage")
				} else {
					edge.When = r.text(e.val, "when")
				}
			}
			if edge.To == "" {
				r.bad(c, "a `to` entry needs `stage`")
				continue
			}
		} else if edge.To = r.str(c, "a `to` entry"); edge.To == "" {
			continue
		}
		out = append(out, edge)
	}
	return out
}

func (r *reader) readGate(g entry) Gate {
	gate := Gate{ID: g.key, Label: Text{En: g.key}, Line: g.keyAt.Line}
	for _, e := range r.entries(g.val, "a gate", "displayName", "after", "when", "prompt", "approval") {
		switch e.key {
		case "displayName":
			gate.Label = r.text(e.val, "displayName")
		case "after":
			gate.After = r.str(e.val, "after")
		case "when":
			gate.When = r.text(e.val, "when")
		case "prompt":
			gate.Prompt = r.text(e.val, "prompt")
		case "approval":
			gate.Approval = r.strs(e.val, "approval")
		}
	}
	return gate
}
