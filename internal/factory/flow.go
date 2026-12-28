package factory

// Flow numbers: what a repository shipped in the last 7 days against the 7
// before, read from the first-parent history of its base branch.
//
// A change is one first-parent commit. A merge says when its work started (the
// oldest author time it brought in); a direct commit says nothing about that, so
// it is counted as untimed and never given a time. A squash merge leaves no
// trace of its branch: it is a direct commit here, and nothing is guessed.

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	flowWindowDays = 7
	flowWindow     = flowWindowDays * 24 * time.Hour
	flowEnough     = 5 // fewer in either window is too few to judge
	// The log walk stops at the first commit older than its limit, so it reads
	// this much further back than it counts: a commit dated by a slow clock
	// does not hide the ones below it.
	flowSlack = flowWindow
)

// Figure is one number for the last window and the one before. Now and Before
// are null when the history cannot say; Few says the numbers are too few to
// judge.
type Figure struct {
	Now    *float64 `json:"now"`
	Before *float64 `json:"before"`
	Few    bool     `json:"few"`
}

// LeadFigure is the median minutes from first commit to landed. Untimed counts
// the changes of the last window that have no start time.
type LeadFigure struct {
	Figure
	Untimed int `json:"untimed"`
}

// FlowReport is projects.<slug>.flow and `bbs factory flow --json`.
type FlowReport struct {
	WindowDays int        `json:"window_days"`
	At         string     `json:"at"`
	Ref        string     `json:"ref"`
	Shipped    Figure     `json:"shipped"`
	Lead       LeadFigure `json:"lead"`
	Repair     Figure     `json:"repair"` // share of shipped, 0..1
}

type flowSample struct {
	shipped, repairs, typed int
	leads                   []float64
}

// Flow measures the repository holding repoDir as of now. The error is one
// sentence for a person.
func Flow(ctx context.Context, repoDir string, now time.Time) (FlowReport, error) {
	var none FlowReport
	if repoDir == "" {
		return none, errors.New("no folder to read the history of")
	}
	git := func(args ...string) (string, error) { return flowGit(ctx, repoDir, args...) }
	shallow, err := git("rev-parse", "--is-shallow-repository")
	if err != nil {
		return none, flowFailure(ctx, repoDir, err)
	}
	ref, name := flowRef(git)
	if ref == "" {
		if ctx.Err() != nil {
			return none, flowFailure(ctx, repoDir, ctx.Err())
		}
		return none, fmt.Errorf("%s has no commits yet", repoDir)
	}
	since := now.Add(-2*flowWindow - flowSlack).UTC().Format(time.RFC3339)
	log, err := git("log", "--no-show-signature", "--first-parent", "--since="+since,
		"--format=%ct%x1f%P%x1f%s", ref, "--")
	if err != nil {
		return none, flowFailure(ctx, repoDir, err)
	}

	var samples [2]flowSample // the last window, the one before
	for line := range strings.SplitSeq(log, "\n") {
		f := strings.SplitN(line, "\x1f", 3)
		if len(f) != 3 || strings.HasPrefix(f[2], "chore(release)") {
			continue
		}
		unix, err := strconv.ParseInt(f[0], 10, 64)
		if err != nil {
			continue
		}
		landed := time.Unix(unix, 0)
		var s *flowSample
		switch age := now.Sub(landed); {
		case age < flowWindow: // includes a clock that runs ahead
			s = &samples[0]
		case age < 2*flowWindow:
			s = &samples[1]
		default:
			continue
		}
		subject, parents := f[2], strings.Fields(f[1])
		if len(parents) > 1 {
			started, first, err := mergedWork(git, parents, shallow == "true")
			if err != nil {
				return none, flowFailure(ctx, repoDir, err)
			}
			// A start after the landing (rebase, clock skew) is no start time.
			if !started.IsZero() && !started.After(landed) {
				s.leads = append(s.leads, landed.Sub(started).Minutes())
			}
			// git's own "Merge …" subject says nothing about the change.
			if strings.HasPrefix(subject, "Merge ") {
				subject = first
			}
		}
		s.shipped++
		repair, typed := subjectKind(subject)
		if repair {
			s.repairs++
		}
		if typed {
			s.typed++
		}
	}

	// A shallow clone may not hold a whole window: then that window is unknown.
	covered := [2]bool{true, true}
	if shallow == "true" {
		root, err := git("log", "--no-show-signature", "--first-parent", "--max-parents=0", "-n1", "--format=%ct", ref, "--")
		if err != nil {
			return none, flowFailure(ctx, repoDir, err)
		}
		unix, _ := strconv.ParseInt(root, 10, 64)
		for i := range covered {
			covered[i] = unix > 0 && now.Sub(time.Unix(unix, 0)) >= time.Duration(i+1)*flowWindow
		}
	}

	r := flowReport(samples, covered)
	r.At, r.Ref = now.UTC().Format(time.RFC3339), name
	return r, nil
}

// flowReport turns the two samples into figures; a window that is not covered
// has none.
func flowReport(samples [2]flowSample, covered [2]bool) FlowReport {
	r := FlowReport{WindowDays: flowWindowDays}
	var shipped, lead, repair [2]*float64
	var few, fewLead bool
	for i, s := range samples {
		if !covered[i] {
			few, fewLead = true, true
			continue
		}
		few = few || s.shipped < flowEnough
		fewLead = fewLead || len(s.leads) < flowEnough
		shipped[i] = number(float64(s.shipped))
		if len(s.leads) > 0 {
			lead[i] = number(math.Round(median(s.leads)))
		}
		// Without a single typed subject a repair cannot be told from a feature.
		if s.typed > 0 {
			repair[i] = number(math.Round(100*float64(s.repairs)/float64(s.shipped)) / 100)
		}
	}
	r.Shipped = Figure{shipped[0], shipped[1], few}
	r.Lead = LeadFigure{Figure: Figure{lead[0], lead[1], fewLead}}
	if covered[0] {
		r.Lead.Untimed = samples[0].shipped - len(samples[0].leads)
	}
	r.Repair = Figure{repair[0], repair[1], few || repair[0] == nil || repair[1] == nil}
	return r
}

func number(v float64) *float64 { return &v }

func median(values []float64) float64 {
	sorted := slices.Sorted(slices.Values(values))
	mid := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[mid]
	}
	return (sorted[mid-1] + sorted[mid]) / 2
}

var conventionalSubject = regexp.MustCompile(`^([A-Za-z]+)(\([^)]*\))?!?:\s`)

// subjectKind reports whether a subject names a repair, and whether it says
// what kind of change it is at all.
func subjectKind(subject string) (repair, typed bool) {
	if strings.HasPrefix(subject, `Revert "`) {
		return true, true
	}
	m := conventionalSubject.FindStringSubmatch(subject)
	if m == nil {
		return false, false
	}
	switch strings.ToLower(m[1]) {
	case "fix", "hotfix", "bugfix", "revert":
		return true, true
	}
	return false, true
}

// mergedWork reads what a merge brought in: the oldest author time and the
// subject of that commit, merges aside. The time is zero when the history does
// not hold the whole branch.
func mergedWork(git func(...string) (string, error), parents []string, shallow bool) (time.Time, string, error) {
	args := []string{"log", "--no-show-signature", "--format=%at%x1f%P%x1f%s"}
	args = append(args, parents[1:]...)
	out, err := git(append(args, "^"+parents[0], "--")...)
	if err != nil {
		return time.Time{}, "", err
	}
	var oldest, oldestPlain int64
	subject, cut := "", false
	for line := range strings.SplitSeq(out, "\n") {
		f := strings.SplitN(line, "\x1f", 3)
		if len(f) != 3 {
			continue
		}
		unix, err := strconv.ParseInt(f[0], 10, 64)
		if err != nil {
			continue
		}
		n := len(strings.Fields(f[1]))
		cut = cut || shallow && n == 0
		if oldest == 0 || unix < oldest {
			oldest = unix
		}
		if n < 2 && (oldestPlain == 0 || unix <= oldestPlain) {
			oldestPlain, subject = unix, f[2]
		}
	}
	if oldest == 0 || cut {
		return time.Time{}, subject, nil
	}
	return time.Unix(oldest, 0), subject, nil
}

// flowRef is the branch work lands on: the ref to read and the name to show.
func flowRef(git func(...string) (string, error)) (ref, name string) {
	for _, ref := range []string{"refs/remotes/origin/HEAD", "refs/remotes/origin/main", "refs/remotes/origin/master",
		"refs/heads/main", "refs/heads/master", "HEAD"} {
		if _, err := git("rev-parse", "--verify", "--quiet", ref+"^{commit}"); err != nil {
			continue
		}
		full := ref
		if target, err := git("symbolic-ref", "--quiet", ref); err == nil && ref != "HEAD" {
			full = target
		}
		name = strings.TrimPrefix(strings.TrimPrefix(full, "refs/remotes/"), "refs/heads/")
		return ref, name
	}
	return "", ""
}

// flowGit runs one read-only git command in dir. It is not git.Run: that one
// cannot be stopped by ctx, and none of these answers may be remembered.
func flowGit(ctx context.Context, dir string, args ...string) (string, error) {
	c := exec.CommandContext(ctx, "git", args...)
	c.Dir = dir
	c.WaitDelay = time.Second
	// An inherited GIT_DIR would answer for one repository whatever dir says.
	c.Env = slices.DeleteFunc(os.Environ(), func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		return name == "GIT_DIR" || name == "GIT_WORK_TREE" || name == "GIT_COMMON_DIR"
	})
	out, err := c.Output()
	return strings.TrimRight(string(out), "\n"), err
}

func flowFailure(ctx context.Context, dir string, err error) error {
	var exit *exec.ExitError
	switch {
	case ctx.Err() != nil:
		return fmt.Errorf("reading the history of %s took too long", dir)
	case errors.As(err, &exit):
		said, _, _ := strings.Cut(strings.TrimSpace(string(exit.Stderr)), "\n")
		if strings.Contains(said, "not a git repository") {
			return fmt.Errorf("%s is not a git repository", dir)
		}
		return fmt.Errorf("git cannot read %s: %s", dir, strings.TrimPrefix(said, "fatal: "))
	}
	return fmt.Errorf("git cannot read %s: %w", dir, err)
}
