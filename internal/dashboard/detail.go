package dashboard

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/2found/2build/internal/ticket"
)

// TicketDetail is `GET /api/tickets/{project}/{ticket}`: the row, the record's
// whole objects and every artifact the ticket page draws.
type TicketDetail struct {
	Ticket
	// These three shadow the row's short forms: the page needs them whole.
	Control    any `json:"control,omitempty"`
	Approval   any `json:"approval,omitempty"`
	Checkpoint any `json:"checkpoint,omitempty"`

	Origin    any `json:"origin,omitempty"`
	Relations any `json:"relations,omitempty"`
	Siblings  any `json:"siblings,omitempty"`
	DAG       any `json:"dag,omitempty"` // only a ticket with children has one

	Requirement     string     `json:"requirement,omitempty"`
	Report          string     `json:"report,omitempty"`
	Plan            string     `json:"plan,omitempty"`
	Design          string     `json:"design,omitempty"`
	Manifest        string     `json:"manifest,omitempty"`
	ProjectContract string     `json:"project_contract,omitempty"`
	Prototype       *Prototype `json:"prototype,omitempty"`

	Repos           []Repo            `json:"repos"`
	History         []json.RawMessage `json:"history"`
	Handoffs        []File            `json:"handoffs"`
	Verdicts        []File            `json:"verdicts"`
	VerdictStatuses map[string]string `json:"verdict_statuses"`
	Reviews         []File            `json:"reviews"`
	Evidence        []string          `json:"evidence"`
}

// Repo is a row of manifest.yaml.
type Repo struct {
	Name      string `json:"name,omitempty"`
	Branch    string `json:"branch,omitempty"`
	Canonical string `json:"canonical,omitempty"`
	Worktree  string `json:"worktree,omitempty"`
	Base      string `json:"base,omitempty"`
	Pushed    bool   `json:"pushed"`
}

// File is an artifact with its body.
type File struct {
	Name string `json:"name"`
	Body string `json:"body"`
}

// Prototype is the ticket's mock. HTML is left out past prototypeCap: half a
// document renders as garbage.
type Prototype struct {
	Path  string `json:"path"`
	Bytes int64  `json:"bytes"`
	HTML  string `json:"html,omitempty"`
}

const (
	prototypeCap = 1 << 20
	artifactCap  = 51200
)

// TicketDetail composes one ticket; ok=false when its record is missing or
// corrupt.
func (s *Store) TicketDetail(o Options, project, id string) (*TicketDetail, bool) {
	projectDir := filepath.Join(o.StateDir, "projects", project)
	s.mu.Lock()
	p := s.compose(o, []string{projectDir}).Projects[project]
	s.mu.Unlock()
	if p == nil {
		return nil, false
	}
	i := slices.IndexFunc(p.Tickets, func(t *Ticket) bool { return t.ID == id })
	if i < 0 {
		return nil, false
	}
	dir := filepath.Join(projectDir, "tickets", id)
	doc, err := ticket.ReadDocStrict(filepath.Join(dir, "index.json"))
	if err != nil {
		return nil, false
	}
	read := func(name string) string { return capped(filepath.Join(dir, name)) }
	d := &TicketDetail{
		Ticket:  *p.Tickets[i],
		Control: doc.Value("control"), Approval: doc.Value("approval"),
		Origin: doc.Value("origin"), Relations: doc.Value("relations"), Siblings: doc.Value("siblings"),
		Requirement: read("requirement.md"), Report: read("report.md"), Plan: read("plan.md"),
		Design: read("design.md"), Manifest: read("manifest.md"), ProjectContract: read("project.json"),
		Prototype: prototype(dir),
		Repos:     manifestRepos(filepath.Join(dir, "manifest.yaml")),
		History:   jsonLines(filepath.Join(dir, "history.jsonl")),
		Handoffs:  namedFiles(filepath.Join(dir, "handoffs")),
		Verdicts:  namedFiles(filepath.Join(dir, "verdicts")),
		Reviews:   namedFiles(filepath.Join(dir, "reviews")),
		Evidence:  evidenceFiles(filepath.Join(dir, "evidence")),
	}
	if cp, err := readObject(filepath.Join(dir, "checkpoint.json")); err == nil {
		d.Checkpoint = cp
	}
	// Built here rather than in the SPA: waves, admission and cycles are one
	// model with one implementation.
	if len(doc.Children()) > 0 {
		if g, err := ticket.BuildGraph(projectDir, id); err == nil {
			d.DAG = g
		}
	}
	d.VerdictStatuses = map[string]string{}
	for _, f := range d.Verdicts {
		d.VerdictStatuses[strings.TrimSuffix(f.Name, ".md")] = ticket.VerdictStatusBody([]byte(f.Body))
	}
	return d, true
}

func capped(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	if len(b) <= artifactCap {
		return string(b)
	}
	return string(b[:artifactCap]) + "\n[...truncated at 50KB]\n"
}

func prototype(dir string) *Prototype {
	path := filepath.Join(dir, "prototype.html")
	st, err := os.Stat(path)
	if err != nil {
		return nil
	}
	out := &Prototype{Path: path, Bytes: st.Size()}
	if st.Size() <= prototypeCap {
		b, _ := os.ReadFile(path)
		out.HTML = string(b)
	}
	return out
}

func manifestRepos(path string) []Repo {
	out := []Repo{}
	m, err := ticket.ReadManifest(path)
	if err != nil {
		return out
	}
	for _, r := range m.Repos {
		out = append(out, Repo{Name: r.Name, Branch: r.Branch, Canonical: r.Canonical,
			Worktree: r.Worktree, Base: r.Base, Pushed: r.Pushed == "true"})
	}
	return out
}

// jsonLines is the file's lines that are JSON.
func jsonLines(path string) []json.RawMessage {
	out := []json.RawMessage{}
	b, _ := os.ReadFile(path)
	for _, line := range bytes.Split(b, []byte("\n")) {
		if json.Valid(line) {
			out = append(out, line)
		}
	}
	return out
}

func namedFiles(dir string) []File {
	out := []File{}
	entries, _ := os.ReadDir(dir) // sorted by name
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		if body, err := os.ReadFile(filepath.Join(dir, e.Name())); err == nil {
			out = append(out, File{Name: e.Name(), Body: string(body)})
		}
	}
	return out
}

func evidenceFiles(dir string) []string {
	out := []string{}
	_ = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			rel, _ := filepath.Rel(dir, path)
			out = append(out, rel)
		}
		return nil
	})
	slices.Sort(out)
	return out
}
