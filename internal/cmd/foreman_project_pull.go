package cmd

// A phase in a repository whose work goes through pull requests. `bbs team
// land` runs twice: first it opens the pull request of the phase commit, phase
// QA runs on that commit, and then it merges, so unverified work never reaches
// the base branch others share. The merge is a squash, as the factory's: base
// gains one commit, and the candidate is moved onto it, which is what a later
// fix, phase or release compares with.

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/2found/2build/internal/delivery"
	"github.com/2found/2build/internal/ticket"
)

type projectPull struct {
	Branch string `json:"branch"`
	Number int    `json:"number,omitempty"`
	URL    string `json:"url,omitempty"`
	// Commit is the phase commit the pull request was opened or updated for,
	// Head what was pushed for it.
	Commit string `json:"commit,omitempty"`
	Head   string `json:"head,omitempty"`
	Land   string `json:"land,omitempty"`
	Merged bool   `json:"merged,omitempty"`
}

// landed: the phase commit is on the base branch that counts for this
// repository, origin's where work goes through pull requests.
func (r projectCandidateRepo) landed() bool {
	ref := "refs/heads/" + r.Base
	if r.Pull != nil {
		ref = "refs/remotes/origin/" + r.Base
	}
	return gitOKIn(r.Canonical, "merge-base", "--is-ancestor", r.Commit, ref)
}

func localRepos(c *projectCandidate) []projectCandidateRepo {
	var out []projectCandidateRepo
	for _, r := range c.Repos {
		if r.Pull == nil {
			out = append(out, r)
		}
	}
	return out
}

// projectProposed: everything of c that has not landed is in an open pull
// request at exactly this commit, so phase QA may run on it.
func projectProposed(c *projectCandidate) bool {
	if c == nil {
		return false
	}
	open := false
	for _, r := range c.Repos {
		if r.Pull != nil && !r.Pull.Merged && r.Pull.Commit == r.Commit {
			open = true
		} else if !r.landed() {
			return false
		}
	}
	return open
}

// pullForPerson is an open pull request of c that only a person merges, or "".
func pullForPerson(c *projectCandidate) string {
	if c == nil {
		return ""
	}
	for _, r := range c.Repos {
		if r.Pull != nil && !r.Pull.Merged && r.Pull.URL != "" && r.Pull.Land == delivery.LandAsk {
			return r.Pull.URL
		}
	}
	return ""
}

// phaseBase is what a phase of the repository is composed on.
func phaseBase(canonical string) (base, head string, pull bool, err error) {
	d := deliveryIn(canonical)
	if d.Err != nil {
		return "", "", false, fmt.Errorf("%s: %w", canonical, d.Err)
	}
	ref := "refs/heads/" + d.Base
	if d.Pull {
		// Offline, the last fetched one still composes; land reads it again.
		_ = fetchBase(canonical, d.Base)
		ref = "refs/remotes/origin/" + d.Base
	}
	if head = gitOutIn(canonical, "rev-parse", "--verify", "-q", ref+"^{commit}"); head == "" {
		if d.Pull {
			return "", "", false, fmt.Errorf("%s: origin has no base branch %s", canonical, d.Base)
		}
		return "", "", false, fmt.Errorf("%s: local base branch %s not found", canonical, d.Base)
	}
	return d.Base, head, d.Pull, nil
}

// nextPull carries the pull request of an earlier build of the phase, or names
// the branch of a new one: a fix after a merge needs its own.
func nextPull(parent, phase, canonical string, last projectCandidate) *projectPull {
	branch := "phase/" + parent + "_" + phase
	for _, r := range last.Repos {
		if r.Canonical != canonical || r.Pull == nil {
			continue
		}
		if !r.Pull.Merged {
			kept := *r.Pull
			return &kept
		}
		n := 2
		if _, tail, ok := strings.Cut(r.Pull.Branch, branch+"-fix"); ok {
			n = int(parseIntOr(tail, 1)) + 1
		}
		return &projectPull{Branch: fmt.Sprintf("%s-fix%d", branch, n)}
	}
	return &projectPull{Branch: branch}
}

// projectLandPulls takes the phase's pull requests one step further. done: the
// command has nothing else to do now. Otherwise local repositories follow.
func projectLandPulls(st *ticket.Store, s projectSnapshot, p projectPhaseState) (c *projectCandidate, done bool, err error) {
	c = p.Candidate
	if len(localRepos(c)) == len(c.Repos) {
		return c, false, nil
	}
	save := func() error { return writeJSONAtomic(projectCandidatePath(st, p.ID), *c) }

	// Base moved before anything was proposed: nothing is tested yet, so the
	// phase is composed again on what base has now.
	for _, r := range c.Repos {
		if r.Pull == nil || r.Pull.Commit == r.Commit || r.landed() {
			continue
		}
		if _, head, _, err := phaseBase(r.Canonical); err != nil {
			return c, false, err
		} else if head != r.BaseHead {
			if c, err = projectComposePhase(st, s, p, c.Message); err != nil {
				return c, false, fmt.Errorf("base moved since phase %s was integrated; composing it again on the new tip: %v", p.ID, err)
			}
			fmt.Println("REINTEGRATED=" + p.ID)
			break
		}
	}
	for i := range c.Repos {
		r := &c.Repos[i]
		if r.Pull == nil || r.landed() {
			continue
		}
		if err := openPhasePull(st, p, c, r); err != nil {
			return c, false, fmt.Errorf("phase %s: %w", p.ID, err)
		}
		if err := save(); err != nil {
			return c, false, err
		}
		fmt.Println("PR=" + r.Pull.URL)
	}
	for _, r := range localRepos(c) {
		if !r.landed() {
			return c, false, nil
		}
	}
	next := "phase QA on the phase commit: bbs team evidence " + st.Env.Ticket + " --phase " + p.ID + " --begin --file spec.json; land merges the pull request once it passed"
	if p.Integrated {
		waits := ""
		for i := range c.Repos {
			r := &c.Repos[i]
			if r.Pull == nil || r.landed() {
				continue
			}
			merged, err := mergePhasePull(st, p, c, r)
			if err != nil {
				_ = save() // what was pushed on the way
				return c, false, fmt.Errorf("phase %s: %w", p.ID, err)
			}
			if !merged {
				waits = r.Pull.URL
				continue
			}
			if err := save(); err != nil {
				return c, false, err
			}
		}
		next = "a person merges " + waits + "; run land again after that"
		if waits == "" {
			c.LandedAt = isoNow()
			if err := save(); err != nil {
				return c, false, err
			}
			projectEvent(st, "phase_landed", p.ID, "", p.Subject)
			projectCleanupVerifiedPhase(st, p.ID)
			next = "bbs team next " + st.Env.Ticket
		}
	}
	printV2Envelope(map[string]interface{}{"phase": p.ID, "landed": c.Repos, "next": next})
	return c, true, nil
}

func phaseLanding(r *projectCandidateRepo, c *projectCandidate) (*pullLanding, error) {
	d := deliveryIn(r.Canonical)
	if d.Err != nil {
		return nil, d.Err
	}
	if _, err := os.Stat(r.Worktree); err != nil {
		return nil, fmt.Errorf("the phase worktree %s is gone: run bbs team integrate again", r.Worktree)
	}
	_, body, _ := strings.Cut(gitOutIn(r.Canonical, "log", "-1", "--format=%B", r.Commit), "\n")
	return &pullLanding{dir: r.Worktree, use: d.Use, branch: r.Pull.Branch, title: c.Message, body: strings.TrimSpace(body),
		rebuilt: true, known: r.Pull.Head, until: time.Now().Add(9 * time.Minute)}, nil
}

// openPhasePull checks the phase commit and puts it in its pull request.
func openPhasePull(st *ticket.Store, p projectPhaseState, c *projectCandidate, r *projectCandidateRepo) error {
	l, err := phaseLanding(r, c)
	if err != nil {
		return err
	}
	r.Pull.Land = l.use.Land
	if r.Pull.Commit == r.Commit {
		return nil
	}
	if gitOutIn(r.Worktree, "rev-parse", "HEAD") != r.Commit {
		return fmt.Errorf("%s is not at the phase commit: run bbs team integrate again", r.Worktree)
	}
	if err := runLandChecks(r.Worktree, l.use.Check); err != nil {
		return err
	}
	v, err := l.open()
	if err != nil {
		return err
	}
	r.Pull.Number, r.Pull.URL, r.Pull.Head, r.Pull.Commit = v.Number, v.URL, v.Head, r.Commit
	projectEvent(st, "phase_proposed", p.ID, "", v.URL)
	return nil
}

// mergePhasePull merges the verified phase, or finds that a person did.
func mergePhasePull(st *ticket.Store, p projectPhaseState, c *projectCandidate, r *projectCandidateRepo) (bool, error) {
	l, err := phaseLanding(r, c)
	if err != nil {
		return false, err
	}
	v, err := l.view(r.Pull.URL)
	if err != nil {
		return false, err
	}
	onBase := v.MergeCommit.OID
	switch {
	case v.State == "MERGED":
	case r.Pull.Land == delivery.LandAsk && v.State == "OPEN":
		return false, nil
	default:
		// A conflict with base left the phase worktree on top of the commit;
		// what is resolved there is pushed like any other.
		v.Head = r.Pull.Head
		if gitOutIn(l.dir, "rev-parse", "HEAD") != r.Commit {
			if v.Head, err = l.push(); err != nil {
				return false, err
			}
		}
		onBase, err = l.merge(v)
		r.Pull.Head = l.known
		if err != nil {
			return false, err
		}
	}
	if err := fetchBase(r.Canonical, r.Base); err != nil {
		return false, err
	}
	followBase(r.Canonical, r.Base)
	if !gitOKIn(r.Canonical, "merge-base", "--is-ancestor", onBase, "refs/remotes/origin/"+r.Base) {
		return false, errors.New(r.Pull.URL + " says merged, and its commit is not on " + r.Base)
	}
	// From here the phase is the commit base got. What was composed stays as
	// Whole, which a fix is measured against.
	r.PhaseBase, r.Whole = orDefault(r.PhaseBase, r.BaseHead), orDefault(r.Whole, r.Commit)
	r.Commit, r.BaseHead = onBase, gitOutIn(r.Canonical, "rev-parse", onBase+"^1")
	r.Pull.Commit, r.Pull.Merged = onBase, true
	_, err = gitPlumb(r.Canonical, nil, "update-ref", phaseCandidateRef(st.Env.Ticket, p.ID), onBase)
	if err == nil {
		r.Worktree, err = checkoutDetached(r.Canonical, r.Worktree, st.Env.Ticket+"_phase-"+p.ID, onBase)
	}
	return err == nil, err
}

// unreleased is the range of commits a release of the repository would carry:
// what its upstream lacks where a release pushes base, and what is on GitHub's
// base beyond the live branch, or the last tag, where work lands there.
func (r projectCandidateRepo) unreleased() (from, to string) {
	if r.Pull == nil {
		from = gitOutIn(r.Canonical, "rev-parse", "--abbrev-ref", "--symbolic-full-name", r.Base+"@{upstream}")
		if from == "" && gitOKIn(r.Canonical, "rev-parse", "--verify", "-q", "refs/remotes/origin/"+r.Base) {
			from = "origin/" + r.Base
		}
		return from, "refs/heads/" + r.Base
	}
	to = "refs/remotes/origin/" + r.Base
	if live := "refs/remotes/origin/" + deliveryIn(r.Canonical).Use.Production; live != to && gitOKIn(r.Canonical, "rev-parse", "--verify", "-q", live) {
		return live, to
	}
	return gitOutIn(r.Canonical, "describe", "--tags", "--abbrev=0", to), to
}

// projectLandLocalGate is what a repository asks before work lands on this
// machine: its checks, and a person's yes where it says so.
func projectLandLocalGate(c *projectCandidate, approved string) error {
	for _, r := range localRepos(c) {
		d := deliveryIn(r.Canonical)
		switch {
		case d.Err != nil:
			return d.Err
		case d.Settings == nil || r.landed():
			continue
		case d.Use.Land == delivery.LandAsk && strings.TrimSpace(approved) == "":
			return fmt.Errorf("%s of %s says a person lets work in: show them the phase, then land again with --approved \"<their words>\"", delivery.File, r.Canonical)
		}
		if err := runLandChecks(r.Worktree, d.Use.Check); err != nil {
			return err
		}
	}
	return nil
}
