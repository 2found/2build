package delivery

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/2found/2build/internal/git"
)

// Found is what a repository says, and where it was read.
type Found struct {
	// Settings as written; nil when the repository has no block, or an invalid
	// one (Err).
	Settings *Settings
	// Ref and Commit hold the RELEASE.md that was read.
	Ref, Commit string
	Err         error
}

// Read finds the block of the repository at dir. It reads commits, never the
// working tree, so a change under review cannot loosen its own checks, and it
// never fetches.
//
// The first branch that has the block, of the default branch (origin/HEAD, else
// main, else master) and develop, where a block waits for the release that
// takes it to the default branch. That block names the base branch. When the
// base branch has a block too, that one counts, whole, its own base included;
// it is followed no further. A person's override names the base branch itself
// and is read first. A branch is read at origin/<branch> as last fetched, and
// at the local branch only when origin has none.
func Read(dir, override string) Found {
	names := []string{branchMain, "master", branchDevelop}
	if override != "" {
		names = append(names, override)
	}
	refs := refsOf(dir, names)
	if f := readAt(dir, refs.at[override]); f.has() {
		return f
	}
	start := branchMain
	for _, b := range []string{refs.head, branchMain, "master"} {
		if refs.at[b].sha != "" {
			start = b
			break
		}
	}
	for _, b := range []string{start, branchDevelop} {
		first := readAt(dir, refs.at[b])
		if !first.has() {
			continue
		}
		if first.Err != nil {
			return first
		}
		base := first.Settings.BaseBranch()
		if base == "" || base == b {
			return first
		}
		if _, known := refs.at[base]; !known {
			refs.at[base] = refsOf(dir, []string{base}).at[base]
		}
		if second := readAt(dir, refs.at[base]); second.has() {
			return second
		}
		return first
	}
	return Found{}
}

func (f Found) has() bool { return f.Settings != nil || f.Err != nil }

type tip struct{ ref, sha string }

type refSet struct {
	head string // the branch origin/HEAD names
	at   map[string]tip
}

func refsOf(dir string, branches []string) refSet {
	args := []string{"for-each-ref", "--format=%(refname) %(objectname) %(symref)", "refs/remotes/origin/HEAD"}
	for _, b := range branches {
		args = append(args, "refs/remotes/origin/"+b, "refs/heads/"+b)
	}
	out, _ := git.Run(dir, args...)
	got, set := map[string]string{}, refSet{at: map[string]tip{}}
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		got[f[0]] = f[1]
		if f[0] == "refs/remotes/origin/HEAD" && len(f) == 3 {
			set.head = strings.TrimPrefix(f[2], "refs/remotes/origin/")
			set.at[set.head] = tip{f[2], f[1]}
		}
	}
	for _, b := range branches {
		for _, ref := range []string{"refs/remotes/origin/" + b, "refs/heads/" + b} {
			if got[ref] != "" {
				set.at[b] = tip{ref, got[ref]}
				break
			}
		}
	}
	return set
}

func readAt(dir string, t tip) Found {
	if t.sha == "" {
		return Found{}
	}
	out, err := git.Input(dir, t.sha+":"+File+"\n", "cat-file", "--batch")
	where := strings.TrimPrefix(strings.TrimPrefix(t.ref, "refs/remotes/"), "refs/heads/")
	head, body, _ := strings.Cut(string(out), "\n")
	f := strings.Fields(head)
	switch {
	case err != nil:
		return Found{Ref: t.ref, Commit: t.sha, Err: fmt.Errorf("%s of %s cannot be read: %w", File, where, err)}
	case len(f) != 3 || f[1] != "blob":
		return Found{} // missing, or a folder of that name
	}
	if n, err := strconv.Atoi(f[2]); err == nil && n <= len(body) {
		body = body[:n]
	}
	s, err := Parse(body)
	if err != nil {
		return Found{Ref: t.ref, Commit: t.sha, Err: fmt.Errorf("%s of %s: %w", File, where, err)}
	}
	if s == nil {
		return Found{}
	}
	return Found{Settings: s, Ref: t.ref, Commit: t.sha}
}
