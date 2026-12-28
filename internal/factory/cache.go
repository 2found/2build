package factory

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Cache serves factories to a process that stays up. It rereads a project when
// a file's mtime or the file list changes and keeps the last good version in
// memory only. The zero value is ready.
type Cache struct {
	mu      sync.Mutex
	entries map[string]*cached
}

type cached struct {
	sig      string
	good     *Factory // the last version with no problems
	problems []Problem
}

// Get returns a factory that passed the check, the problems of the files as
// they are now, and what stands in for them: "" nothing, "last" the version
// before they broke, "builtin" the default.
func (c *Cache) Get(repoDir string) (good *Factory, problems []Problem, fallback string) {
	sig := signature(repoDir)
	c.mu.Lock()
	defer c.mu.Unlock()
	e := c.entries[repoDir]
	if e == nil || e.sig != sig {
		if e == nil {
			if c.entries == nil {
				c.entries = map[string]*cached{}
			}
			e = &cached{}
			c.entries[repoDir] = e
		}
		f, found := Load(repoDir)
		e.sig, e.problems = sig, append(found, Check(f)...)
		if len(e.problems) == 0 {
			e.good = f
		}
	}
	switch {
	case len(e.problems) == 0:
		return e.good, nil, ""
	case e.good != nil && e.good.Dir != "":
		return e.good, e.problems, "last"
	}
	return builtin(), e.problems, "builtin"
}

// signature changes when the files Load would read change.
func signature(repoDir string) string {
	if repoDir == "" {
		return ""
	}
	dir := filepath.Join(repoDir, Folder)
	if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		return ""
	}
	fsys := os.DirFS(dir)
	roles, workflows := files(fsys)
	var b strings.Builder
	b.WriteString("folder")
	for _, name := range append(append([]string{"factory.yaml"}, roles...), workflows...) {
		if info, err := fs.Stat(fsys, name); err == nil {
			fmt.Fprintf(&b, "\n%s %d %d", name, info.ModTime().UnixNano(), info.Size())
		}
	}
	return b.String()
}
