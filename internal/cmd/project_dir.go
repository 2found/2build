package cmd

import (
	"os"
	"path/filepath"

	"github.com/2found/2build/internal/git"
	"github.com/2found/2build/internal/identity"
	"github.com/2found/2build/internal/slug"
)

// recordProjectDir writes down where the repository at cwd ("" for the process
// cwd) keeps its primary checkout, for a project that already has state: an
// agent passing through a repository does not make it a project, and one in a
// second clone does not move it. Advisory, so every failure is silent.
func recordProjectDir(cwd string) {
	info, err := slug.ResolveIn(cwd)
	if err != nil || info.Slug == "" || info.Slug == "unknown" || isDir(identity.ProjectDir(info.ProjectHome)) {
		return
	}
	dir, ok := git.PrimaryWorktreeIn(cwd)
	if !ok || dir == "" {
		return
	}
	// A bare repository has no checkout to work in.
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil || !isDir(info.ProjectHome) {
		return
	}
	_ = identity.SetProjectDir(info.ProjectHome, dir)
}
