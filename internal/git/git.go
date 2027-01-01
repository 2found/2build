// Package git wraps the handful of read-only git invocations the ported bins
// need. Each helper returns "" on any failure, mirroring the bash scripts'
// `git ... 2>/dev/null || true` idiom — shelling out to git is intentional
// (the bins do), only jq/yq are replaced by native Go.
package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// runIn is `git <args>` executed in dir, or in the process cwd when dir is "".
// Every helper funnels through it so the dir-scoped and cwd-scoped forms cannot
// drift apart.
func runIn(dir string, args ...string) (string, bool) {
	out, err := Run(dir, args...)
	if err != nil {
		return "", false
	}
	return strings.TrimRight(string(out), "\n"), true
}

// Input is `git <args>` in dir with stdin, and returns raw stdout.
func Input(dir, stdin string, args ...string) ([]byte, error) {
	c := exec.Command("git", args...)
	c.Dir, c.Stdin = dir, strings.NewReader(stdin)
	return c.Output()
}

// RemoteURLIn returns `git remote get-url <name>` run in dir, or "" if git fails
// (no repo, no such remote). Trailing newline is stripped to match `$(...)` capture.
func RemoteURLIn(dir, name string) string {
	out, _ := runIn(dir, "remote", "get-url", name)
	return out
}

// CurrentBranchIn returns `git rev-parse --abbrev-ref HEAD` run in dir, or ""
// outside a repo.
func CurrentBranchIn(dir string) string {
	out, _ := runIn(dir, "rev-parse", "--abbrev-ref", "HEAD")
	return out
}

// PrimaryWorktree returns the first entry of `git worktree list --porcelain`,
// which is always the primary checkout. This is the consistency anchor from
// the retired bbs-slug script: a linked worktree must resolve the same project home as its
// primary checkout. The bool is false when git itself failed (not a repo) —
// bbs-slug crashes here under `set -euo pipefail`, so callers replicate
// that hard exit rather than falling back.
func PrimaryWorktree() (string, bool) { return PrimaryWorktreeIn("") }

// PrimaryWorktreeIn is PrimaryWorktree scoped to dir. For a submodule git lists
// the git dir (.git/modules/<name>) as the main worktree, from the submodule and
// from its linked worktrees alike; the checkout core.worktree names is returned.
func PrimaryWorktreeIn(dir string) (string, bool) {
	out, ok := runIn(dir, "worktree", "list", "--porcelain")
	if !ok {
		return "", false
	}
	for _, ln := range strings.Split(out, "\n") {
		if v, ok := strings.CutPrefix(ln, "worktree "); ok {
			return checkoutOfGitDir(v), true
		}
	}
	return "", true
}

// checkoutOfGitDir is the working tree of dir when dir is a git dir that names
// one, else dir.
func checkoutOfGitDir(dir string) string {
	if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
		return dir
	}
	config := filepath.Join(dir, "config")
	if _, err := os.Stat(config); err != nil {
		return dir
	}
	worktree, ok := runIn(dir, "config", "--file", config, "--get", "core.worktree")
	if !ok || worktree == "" {
		return dir
	}
	if !filepath.IsAbs(worktree) {
		worktree = filepath.Join(dir, worktree)
	}
	return filepath.Clean(worktree)
}

// MergedTips is the set of commits that base took in through a merge: every
// non-first parent of every merge commit reachable from base, run in dir.
//
// This is the "landed" signal, and it is deliberately narrower than
// `git branch --merged`. That command answers "is this branch's tip reachable
// from base", which is vacuously true for a branch freshly cut from base and
// for one that never got a commit — so it reports every ticket as finished the
// moment its branch exists. A branch appears here only if base actually merged
// it, which is what a human's --no-ff merge of a PR branch records.
//
// A squash-merged PR is not in this set: squashing discards the second parent,
// so nothing local records where the commit came from. Those tickets rest at
// in_review on their PR pointer.
//
// nil on any failure (not a repo, no such base) and callers must read that as
// "unknown", never as "not merged": reconcile only ever advances a status, so a
// missed signal costs one tick while a wrong one strands a live ticket at done.
func MergedTips(dir, base string) map[string]bool {
	if base == "" {
		return nil
	}
	out, ok := runIn(dir, "rev-list", "--merges", "--parents", base)
	if !ok {
		return nil
	}
	set := map[string]bool{}
	for _, ln := range strings.Split(out, "\n") {
		// "<merge> <parent1> <parent2>…" — parent1 is base's own history.
		if f := strings.Fields(ln); len(f) > 2 {
			for _, p := range f[2:] {
				set[p] = true
			}
		}
	}
	return set
}

// RevParseIn is `git rev-parse <ref>` in dir, or "" when the ref does not
// resolve.
func RevParseIn(dir, ref string) string {
	out, ok := runIn(dir, "rev-parse", "--verify", "--quiet", ref)
	if !ok {
		return ""
	}
	return strings.TrimSpace(out)
}

// CommonDirIn is `git rev-parse --git-common-dir` in dir, resolved to an
// absolute path — the shared .git that holds worktrees/, so every checkout of
// the repo agrees on it. From the primary checkout git answers relative
// (".git"), so the result is joined against dir before absolutizing. "" on any
// failure (not a repo, git missing).
func CommonDirIn(dir string) string {
	out, ok := runIn(dir, "rev-parse", "--git-common-dir")
	if !ok || out == "" {
		return ""
	}
	d := strings.TrimSpace(out)
	if !filepath.IsAbs(d) {
		d = filepath.Join(dir, d)
	}
	// dir may be "" (process cwd) or relative — absolutize against the cwd the
	// command actually ran in.
	if abs, err := filepath.Abs(d); err == nil {
		d = abs
	}
	return filepath.Clean(d)
}
