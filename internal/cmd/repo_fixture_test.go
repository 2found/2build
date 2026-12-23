package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

// repoTemplates holds one built repository per fixture shape; TestMain removes
// them. Tests here never run in parallel, so the map needs no lock.
var repoTemplates = map[string]string{}

// copyRepo returns a fresh one-commit repository on main holding file. The
// repository is built once and copied: git init, config, add and commit are
// five processes, a copy is none.
func copyRepo(t *testing.T, file, body string) string {
	t.Helper()
	tpl, ok := repoTemplates[file]
	if !ok {
		dir, err := os.MkdirTemp("", "bbs-test-repo-")
		if err != nil {
			t.Fatal(err)
		}
		tpl = dir
		runGit(t, "", "init", "-q", "-b", "main", tpl)
		runGit(t, tpl, "config", "user.email", "test@example.com")
		runGit(t, tpl, "config", "user.name", "Test")
		mustWrite(t, filepath.Join(tpl, file), body)
		runGit(t, tpl, "add", file)
		runGit(t, tpl, "commit", "-q", "-m", "first")
		repoTemplates[file] = tpl
	}
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(tpl)); err != nil {
		t.Fatal(err)
	}
	return dir
}
