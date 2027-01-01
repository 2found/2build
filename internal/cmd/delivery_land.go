package cmd

// Finished work reaches base through a pull request the way Soot's factory does
// it (2agent docs/factory.md, "Pull request tự gộp"): take base in, run the
// repository's checks, push, open the pull request, and merge that exact commit
// once GitHub's checks passed, or leave it to a person. No force-push, and no
// branch on GitHub is deleted. `bbs delivery land` runs it for a session's branch, `bbs
// team land` for a phase commit (foreman_project_pull.go).

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/2found/2build/internal/delivery"
)

// Tests shorten these.
var (
	pullPoll = 15 * time.Second
	// A pull request with no check yet may still get one.
	pullGrace = 2 * time.Minute
)

// errStillWaiting: nothing is wrong, the same command picks it up again.
var errStillWaiting = errors.New("still waiting for the pull request's checks: run this again")

// pullLanding is one branch on its way into base.
type pullLanding struct {
	dir    string // the checkout whose HEAD lands
	use    delivery.Settings
	branch string // on origin
	title  string
	body   string
	// rebuilt: HEAD may be a commit made anew, not one on top of what was
	// pushed; known is the head pushed last, kept by push. See there.
	rebuilt bool
	known   string
	until   time.Time
}

type pullView struct {
	Number      int    `json:"number"`
	URL         string `json:"url"`
	State       string `json:"state"`
	Base        string `json:"baseRefName"`
	Head        string `json:"headRefOid"`
	Mergeable   string `json:"mergeable"`
	MergeState  string `json:"mergeStateStatus"`
	Review      string `json:"reviewDecision"`
	MergeCommit struct{ OID string }
	Checks      []pullCheck `json:"statusCheckRollup"`
}

type pullCheck struct {
	Name       string `json:"name"`
	Context    string `json:"context"`
	Workflow   string `json:"workflowName"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
	State      string `json:"state"`
	URL        string `json:"detailsUrl"`
	Target     string `json:"targetUrl"`
	StartedAt  string `json:"startedAt"`
}

const pullFields = "number,url,state,baseRefName,headRefOid,mergeable,mergeStateStatus,reviewDecision,mergeCommit,statusCheckRollup"

func gh(dir string, args ...string) (string, error) {
	c := exec.Command("gh", args...)
	c.Dir = dir
	var stderr strings.Builder
	c.Stderr = &stderr
	out, err := c.Output()
	if err != nil {
		return "", fmt.Errorf("gh %s: %v: %s", strings.Join(args[:min(2, len(args))], " "), err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(string(out)), nil
}

// fetchBase reads base from GitHub.
func fetchBase(dir, base string) error {
	_, err := gitPlumb(dir, nil, "fetch", "--quiet", "origin", "+refs/heads/"+base+":refs/remotes/origin/"+base)
	if err != nil && !gitOKIn(dir, "ls-remote", "--exit-code", "--heads", "origin", "refs/heads/"+base) {
		return fmt.Errorf("base %s cannot be read from origin. If it does not exist there yet, a person creates it from the live branch: %w", base, err)
	}
	return err
}

// followBase moves the local base branch up to origin's, forward only. One
// with commits or edits of its own in the way is left alone.
func followBase(dir, base string) {
	ref := "refs/heads/" + base
	old, now := gitOutIn(dir, "rev-parse", "-q", "--verify", ref), gitOutIn(dir, "rev-parse", "-q", "--verify", "refs/remotes/origin/"+base)
	if old == "" || now == "" || old == now || !gitOKIn(dir, "merge-base", "--is-ancestor", old, now) {
		return
	}
	if at := branchCheckout(dir, base); at != "" {
		_ = fastForwardCheckout(at, ref, old, now)
		return
	}
	_, _ = gitPlumb(dir, nil, "update-ref", ref, now, old)
}

// runLandChecks runs the repository's own checks, one after the other, through
// the machine's queue. Tests replace it.
var runLandChecks = func(dir string, checks []string) error {
	for _, c := range checks {
		switch code, err := runCheck([]string{"--run", c, "--dir", dir}); {
		case err != nil:
			return err
		case code == 3:
			return errStillWaiting
		case code != 0:
			return fmt.Errorf("check failed: %s. Fix it, commit, and land again", c)
		}
	}
	return nil
}

func (l *pullLanding) baseRef() string { return "refs/remotes/origin/" + l.use.Base }

// takeBase brings what base gained into the checkout and checks the result.
func (l *pullLanding) takeBase() error {
	if err := fetchBase(l.dir, l.use.Base); err != nil {
		return err
	}
	if !gitOKIn(l.dir, "merge-base", "--is-ancestor", l.baseRef(), "HEAD") {
		if _, err := gitPlumb(l.dir, commitIdentityEnv(l.dir), "merge", "--no-edit", "--quiet", l.baseRef()); err != nil {
			if files := gitOutIn(l.dir, "diff", "--name-only", "--diff-filter=U"); files != "" {
				return fmt.Errorf("%s conflicts with this work in %s: resolve it in %s keeping both sides' intent, commit, and land again", l.use.Base, strings.ReplaceAll(files, "\n", ", "), l.dir)
			}
			return err
		}
	}
	return runLandChecks(l.dir, l.use.Check)
}

// push puts HEAD on the branch without force and returns the head it has there.
func (l *pullLanding) push() (string, error) {
	head := gitOutIn(l.dir, "rev-parse", "HEAD")
	ref := "refs/heads/" + l.branch
	there, _, _ := strings.Cut(gitOutIn(l.dir, "ls-remote", "origin", ref), "\t")
	switch {
	case there == head:
		l.known = head
		return head, nil
	case there != "":
		if _, err := gitPlumb(l.dir, nil, "fetch", "--quiet", "origin", ref); err != nil {
			return "", err
		}
		switch {
		case gitOKIn(l.dir, "merge-base", "--is-ancestor", there, head):
		case l.rebuilt && treeOf(l.dir, there) == treeOf(l.dir, head):
			return there, nil
		case l.rebuilt && there == l.known:
			// The content of the new commit, on top of what is there.
			join, err := commitTree(l.dir, commitIdentityEnv(l.dir), treeOf(l.dir, head), "Update "+l.branch, there, head)
			if err != nil {
				return "", err
			}
			head = join
		default:
			return "", fmt.Errorf("somebody else pushed to %s: read those commits, take them in (git pull --no-rebase origin %s), and land again", l.branch, l.branch)
		}
	}
	if _, err := gitPlumb(l.dir, nil, "push", "--quiet", "origin", head+":"+ref); err != nil {
		return "", err
	}
	l.known = head
	return head, nil
}

// open pushes the branch and returns its pull request, a new one when it has
// none. One that was merged or closed for this very commit is returned as it is.
func (l *pullLanding) open() (pullView, error) {
	head, err := l.push()
	if err != nil {
		return pullView{}, err
	}
	out, err := gh(l.dir, "pr", "list", "--head", l.branch, "--state", "all", "--limit", "20", "--json", pullFields)
	if err != nil {
		return pullView{}, err
	}
	var all []pullView
	if err := json.Unmarshal([]byte(out), &all); err != nil {
		return pullView{}, fmt.Errorf("gh pr list: %w", err)
	}
	var found *pullView
	for i, v := range all {
		if v.State == "OPEN" || found == nil && v.Head == head {
			found = &all[i]
		}
	}
	if found == nil {
		url, err := gh(l.dir, "pr", "create", "--base", l.use.Base, "--head", l.branch, "--title", l.title, "--body", l.body)
		if err != nil {
			return pullView{}, err
		}
		v, err := l.view(url)
		if err != nil {
			return pullView{}, err
		}
		found = &v
	}
	found.Head = head
	switch {
	case found.Base != l.use.Base:
		return *found, fmt.Errorf("%s goes into %s, and work lands on %s here", found.URL, found.Base, l.use.Base)
	case found.State == "CLOSED":
		return *found, fmt.Errorf("a person closed %s without merging it: ask why before opening another", found.URL)
	}
	return *found, nil
}

func (l *pullLanding) view(pr string) (pullView, error) {
	var v pullView
	out, err := gh(l.dir, "pr", "view", pr, "--json", pullFields)
	if err == nil {
		err = json.Unmarshal([]byte(out), &v)
	}
	return v, err
}

// merge waits until everything about v passed and merges that exact commit. It
// returns the commit base got.
func (l *pullLanding) merge(v pullView) (string, error) {
	pr, head, since, tries := strconv.Itoa(v.Number), v.Head, time.Now(), 0
	wait := func() error {
		if time.Now().Add(pullPoll).After(l.until) {
			return errStillWaiting
		}
		time.Sleep(pullPoll)
		return nil
	}
	again := func() error {
		if err := l.takeBase(); err != nil {
			return err
		}
		pushed, err := l.push()
		if pushed != head {
			since = time.Now()
		}
		head = pushed
		return err
	}
	off, asked := false, false // off: GitHub runs no checks
	for {
		v, err := l.view(pr)
		if err != nil {
			return "", err
		}
		ci := rollup(v.Checks)
		quiet := time.Since(since)
		if len(ci.failed) > 0 && len(l.use.Check) > 0 {
			if why := notStarted(l.dir, ci.failed); why != "" {
				if !off {
					fmt.Println("CI did not run (" + why + "): the checks of " + delivery.File + " decide")
				}
				off, ci.failed, ci.passed = true, nil, 0
			}
		}
		if ci.passed == 0 && !ci.pending && len(ci.failed) == 0 && !off && !asked && len(l.use.Check) > 0 {
			asked = true
			if n, err := gh(l.dir, "api", "repos/{owner}/{repo}/actions/workflows?per_page=100", "--jq", `[.workflows[]|select(.state=="active")]|length`); err == nil && n == "0" {
				fmt.Println("no workflow is on at GitHub: the checks of " + delivery.File + " decide")
				off = true
			}
		}
		next := wait
		switch {
		case v.State == "MERGED":
			return v.MergeCommit.OID, nil
		case v.State == "CLOSED":
			return "", fmt.Errorf("a person closed %s without merging it", v.URL)
		case v.Head != head && quiet < pullGrace && gitOKIn(l.dir, "merge-base", "--is-ancestor", v.Head, head):
			// GitHub has not seen the push yet.
		case v.Head != head:
			return "", fmt.Errorf("somebody else pushed to %s: nobody checked that commit here", v.URL)
		case v.Review == "CHANGES_REQUESTED":
			return "", fmt.Errorf("a reviewer asked for changes on %s", v.URL)
		case v.Mergeable == "CONFLICTING" || v.MergeState == "BEHIND":
			if err := again(); err != nil {
				return "", err
			}
		case ci.pending:
		case len(ci.failed) > 0:
			return "", fmt.Errorf("checks did not pass on %s: %s", v.URL, strings.Join(names(ci.failed), ", "))
		case ci.passed == 0 && !off && quiet < pullGrace:
		case v.Mergeable != "MERGEABLE":
		case v.Review == "REVIEW_REQUIRED":
			return "", fmt.Errorf("%s needs a person's approving review", v.URL)
		case v.MergeState == "BLOCKED": // a required check has not reported
		default:
			if ci.passed == 0 && len(l.use.Check) == 0 {
				fmt.Println("there is no check on GitHub and none in " + delivery.File + ": nothing but this session vouches for it")
			}
			next = nil
		}
		if next != nil {
			if err := next(); err != nil {
				return "", err
			}
			continue
		}
		merged, err := l.mergeNow(pr, head, v, ci.passed == 0, again)
		if err != nil {
			if tries++; tries >= 3 {
				return "", err
			}
		}
		if err != nil || !merged {
			if err := wait(); err != nil {
				return "", err
			}
		}
	}
}

// mergeNow merges one pull request at a time per repository on this machine.
// Where nothing but the local checks vouches for it, they must have run on what
// base has now.
func (l *pullLanding) mergeNow(pr, head string, v pullView, unvouched bool, again func() error) (bool, error) {
	lock := filepath.Join(gitOutIn(l.dir, "rev-parse", "--path-format=absolute", "--git-common-dir"), "bbs-delivery-merge.lock")
	if lockAcquire(lock, 300) {
		defer lockRelease(lock)
	}
	if unvouched {
		if err := fetchBase(l.dir, l.use.Base); err != nil {
			return false, err
		}
		if !gitOKIn(l.dir, "merge-base", "--is-ancestor", l.baseRef(), head) {
			return false, again()
		}
	}
	_, err := gh(l.dir, "pr", "merge", pr, "--squash", "--match-head-commit", head, "--subject", fmt.Sprintf("%s (#%d)", l.title, v.Number), "--body", l.body)
	return err == nil, err
}

type ciState struct {
	pending bool
	passed  int
	failed  []pullCheck
}

// rollup sums up the newest run of each check.
func rollup(checks []pullCheck) ciState {
	newest := map[string]pullCheck{}
	var order []string
	for _, c := range checks {
		key := c.Workflow + "\x00" + c.Name + "\x00" + c.Context
		old, seen := newest[key]
		if !seen {
			order = append(order, key)
		}
		if !seen || c.StartedAt >= old.StartedAt {
			newest[key] = c
		}
	}
	var s ciState
	for _, key := range order {
		c := newest[key]
		switch word := c.Conclusion + c.State; {
		case c.Context == "" && c.Status != "COMPLETED", word == "PENDING", word == "EXPECTED":
			s.pending = true
		case word == "SUCCESS", word == "NEUTRAL", word == "SKIPPED":
			s.passed++
		default:
			s.failed = append(s.failed, c)
		}
	}
	return s
}

func names(checks []pullCheck) []string {
	var out []string
	for _, c := range checks {
		out = append(out, strings.TrimSpace(fmt.Sprintf("%s%s %s%s (%s%s)", c.Name, c.Context, c.Conclusion, c.State, c.URL, c.Target)))
	}
	return out
}

var (
	jobID           = regexp.MustCompile(`github\.com/([^/]+/[^/]+)/actions/runs/[0-9]+/job/([0-9]+)`)
	notStartedWords = regexp.MustCompile(`(?i)job was not started|spending limit|account payments|billing|payments? (have |has )?failed|exceeded .{0,40}(minutes|quota)`)
)

// notStarted is why GitHub never started the failed jobs, in its words, or ""
// when one of them ran: that one failed.
func notStarted(dir string, failed []pullCheck) string {
	why := ""
	for _, c := range failed {
		m := jobID.FindStringSubmatch(c.URL)
		if m == nil {
			return ""
		}
		ran, err := gh(dir, "api", "repos/"+m[1]+"/actions/jobs/"+m[2], "--jq", "(.steps|length)+(.runner_id//0)")
		if err != nil || ran != "0" {
			return ""
		}
		note, err := gh(dir, "api", "repos/"+m[1]+"/check-runs/"+m[2]+"/annotations", "--jq", ".[].message")
		if err != nil || !notStartedWords.MatchString(note) {
			return ""
		}
		why = firstLineOf(note)
	}
	return why
}

// deliveryLand lands the branch checked out in top.
func deliveryLand(top, title, bodyFile string, wait time.Duration) (int, error) {
	if os.Getenv("SOOT_FACTORY_JOB") != "" {
		return 1, fmt.Errorf("this is a job of a Soot factory, which lands the work itself: finish and report")
	}
	d := deliveryIn(top)
	if d.Settings != nil && d.Pull {
		if err := fetchBase(top, d.Base); err != nil {
			return 1, err
		}
		d = deliveryIn(top)
	}
	branch := gitOutIn(top, "branch", "--show-current")
	switch {
	case d.Err != nil:
		return 1, d.Err
	case d.Settings == nil:
		return 1, fmt.Errorf("%s has no delivery block: commit on %s, or open a pull request, as this repository always did", delivery.File, d.Base)
	case !d.Pull:
		return 1, fmt.Errorf("work lands on the local %s here, with no pull request: run its checks (%s), then merge your branch there", d.Base, orDefault(strings.Join(d.Use.Check, "; "), "none set"))
	case branch == "":
		return 1, fmt.Errorf("no branch is checked out: git switch -c <name> first")
	case branch == d.Base || branch == d.Use.Production:
		return 1, fmt.Errorf("%s only receives pull requests: move the work to a branch of its own (git switch -c <name>) and land that", branch)
	}
	if files := localChanges(top); len(files) > 0 {
		return 1, fmt.Errorf("commit or drop these first: %s", capList(files, 10))
	}
	l := &pullLanding{dir: top, use: d.Use, branch: branch, title: title, until: time.Now().Add(wait)}
	if l.title == "" {
		l.title = gitOutIn(top, "log", "-1", "--no-merges", "--format=%s", l.baseRef()+"..HEAD")
	}
	l.body = pullBody(top, l.baseRef())
	if bodyFile != "" {
		b, err := os.ReadFile(bodyFile)
		if err != nil {
			return 2, err
		}
		l.body = string(b)
	}
	if gitOutIn(top, "rev-list", "--count", l.baseRef()+"..HEAD") == "0" {
		return 1, fmt.Errorf("nothing to land: %s has every commit of %s", d.Base, branch)
	}
	v, err := l.land()
	switch {
	case errors.Is(err, errStillWaiting):
		fmt.Println("WAITING=" + orDefault(v.URL, "checks"))
		return 3, err
	case err != nil:
		return 1, err
	case v.State != "MERGED":
		fmt.Println("PR=" + v.URL)
		fmt.Println("NEXT=a person merges it: tell them, with what you checked")
		return 0, nil
	}
	fmt.Println("LANDED=" + v.URL)
	head := orDefault(l.known, gitOutIn(top, "rev-parse", "-q", "--verify", "refs/remotes/origin/"+branch))
	if l.known != "" {
		l.dropPushed(l.known)
	}
	dropLanded(top, branch, head)
	return 0, nil
}

// dropPushed deletes the merged branch on GitHub at head, the commit that was
// merged. One that moved on since stays, and so does one that another open pull
// request comes from or goes into.
func (l *pullLanding) dropPushed(head string) {
	kept := func(why string) { fmt.Println("KEPT=" + l.branch + " on GitHub: " + why) }
	for _, side := range []string{"--head", "--base"} {
		out, err := gh(l.dir, "pr", "list", "--state", "open", side, l.branch, "--json", "number")
		if err != nil {
			kept(firstLineOf(err.Error()))
			return
		}
		if strings.TrimSpace(out) != "[]" {
			kept("another open pull request uses it")
			return
		}
	}
	ref := "refs/heads/" + l.branch
	if gitOutIn(l.dir, "ls-remote", "origin", ref) == "" {
		return // GitHub deletes merged branches itself here
	}
	if _, err := gitPlumb(l.dir, nil, "push", "--quiet", "--force-with-lease="+ref+":"+head, "origin", ":"+ref); err != nil {
		kept(firstLineOf(err.Error()))
	}
}

// dropLanded removes the worktree whose branch was merged at pushed, and that branch here.
// The main checkout stays, and so does a worktree with a commit that was not
// pushed or a file in no commit; files git ignores go with it.
func dropLanded(top, branch, pushed string) {
	common := gitOutIn(top, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if common == "" || common == gitOutIn(top, "rev-parse", "--path-format=absolute", "--git-dir") {
		return
	}
	if head := gitOutIn(top, "rev-parse", "HEAD"); head != pushed {
		fmt.Println("KEPT=" + top + ": it has commits that were not merged")
		return
	}
	if _, err := gitPlumb(common, nil, "worktree", "remove", top); err != nil {
		fmt.Println("KEPT=" + top + ": " + firstLineOf(err.Error()))
		return
	}
	_, _ = gitPlumb(common, nil, "branch", "-D", branch)
	fmt.Println("REMOVED=" + top + " and its branch here: go on from another checkout")
}

// land is the whole way for a branch of commits.
func (l *pullLanding) land() (pullView, error) {
	if err := l.takeBase(); err != nil {
		return pullView{}, err
	}
	if treeOf(l.dir, "HEAD") == treeOf(l.dir, l.baseRef()) {
		return pullView{State: "MERGED", URL: l.use.Base + " has all of it already"}, nil
	}
	v, err := l.open()
	if err != nil || v.State == "MERGED" {
		return v, err
	}
	if l.use.Land == delivery.LandAsk {
		return v, nil
	}
	fmt.Println("PR=" + v.URL)
	if _, err := l.merge(v); err != nil {
		return v, err
	}
	v.State = "MERGED"
	if err := fetchBase(l.dir, l.use.Base); err == nil {
		followBase(l.dir, l.use.Base)
	}
	return v, nil
}

// pullBody is the one commit's own text, or the list of commits, with their
// co-authors kept either way.
func pullBody(dir, base string) string {
	subjects := strings.Split(gitOutIn(dir, "log", "--no-merges", "--reverse", "--format=%s", base+"..HEAD"), "\n")
	if len(subjects) == 1 {
		return gitOutIn(dir, "log", "-1", "--no-merges", "--format=%b", base+"..HEAD")
	}
	body := "- " + strings.Join(subjects, "\n- ")
	seen := map[string]bool{"": true}
	gap := "\n\n"
	for _, t := range strings.Split(gitOutIn(dir, "log", "--no-merges", "--format=%(trailers:key=Co-Authored-By)", base+"..HEAD"), "\n") {
		if !seen[t] {
			seen[t] = true
			body += gap + t
			gap = "\n"
		}
	}
	return body
}
