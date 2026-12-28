package factory

import (
	"embed"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

//go:embed default
var defaultFiles embed.FS

var builtin = sync.OnceValue(func() *Factory {
	sub, err := fs.Sub(defaultFiles, "default")
	if err != nil {
		panic(err) // the path is a constant of this package
	}
	f, _ := parse(sub) // TestDefaultFactory keeps the problems at none
	return f
})

// Load reads repoDir's factory files. It never returns nil: without a folder,
// or with repoDir "", it is the built-in default. The problems are those of
// reading the files; Check finds the rest.
func Load(repoDir string) (*Factory, []Problem) {
	if repoDir == "" {
		return builtin(), nil
	}
	dir := filepath.Join(repoDir, Folder)
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		return builtin(), nil
	}
	f, problems := parse(os.DirFS(dir))
	f.Dir = dir
	return f, problems
}

// files lists what a factory folder is made of, default workflow first.
func files(fsys fs.FS) (roles, workflows []string) {
	roles, _ = fs.Glob(fsys, "roles/*.yaml") // the only Glob error is a bad pattern
	workflows, _ = fs.Glob(fsys, "workflows/*.yaml")
	if i := slices.Index(workflows, floorFile); i > 0 {
		workflows = append([]string{floorFile}, slices.Delete(workflows, i, i+1)...)
	}
	return roles, workflows
}

func parse(fsys fs.FS) (*Factory, []Problem) {
	f := &Factory{}
	var problems []Problem
	roleFiles, workflowFiles := files(fsys)

	const meta = "factory.yaml"
	if _, err := fs.Stat(fsys, meta); !errors.Is(err, fs.ErrNotExist) {
		r := &reader{file: meta, problems: &problems}
		if doc, ok := r.document(fsys); ok {
			r.meta(doc, f)
		}
	}

	for _, file := range roleFiles {
		id := strings.TrimSuffix(path.Base(file), ".yaml")
		r := &reader{file: file, role: id, problems: &problems}
		role := Role{ID: id, Label: Text{En: id}}
		if doc, ok := r.document(fsys); ok {
			r.readRole(doc, &role)
		} else {
			f.brokenRole = true
		}
		f.Roles = append(f.Roles, role)
	}

	for _, file := range workflowFiles {
		r := &reader{file: file, problems: &problems}
		doc, ok := r.document(fsys)
		if !ok {
			continue
		}
		w := Workflow{ID: strings.TrimSuffix(path.Base(file), ".yaml"), File: file}
		r.readWorkflow(doc, &w)
		f.Workflows = append(f.Workflows, w)
	}
	if !slices.Contains(workflowFiles, floorFile) {
		problems = append(problems, Problem{Code: MissingDefault, File: floorFile,
			Text: "a factory folder needs " + floorFile + ", the workflow the floor draws"})
	}

	// A role file's problem also names the stage that role works on.
	floor := f.Floor()
	for i, p := range problems {
		if p.Role == "" || p.Stage != "" {
			continue
		}
		if j := slices.IndexFunc(floor.Stages, func(s Stage) bool { return s.Worker == p.Role }); j >= 0 {
			problems[i].Stage = floor.Stages[j].ID
		}
	}
	return f, problems
}
