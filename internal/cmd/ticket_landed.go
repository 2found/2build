package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/2found/2build/internal/git"
	"github.com/2found/2build/internal/identity"
	"github.com/2found/2build/internal/ticket"
)

// Status reconcile and landing: how a ticket's status follows what happened to
// its work.

// The ladder, in order. Membership means two things: a rung reconcile can
// derive *into*, and a rung it will move a ticket *out of*.
//
// `in_progress` is never derived — nothing on disk distinguishes it — but it
// has to be listed, or a ticket somebody set to in_progress is read as
// terminal and freezes there, unreachable by the landing it later gets.
// `done` is here for the same reason in reverse: it is a target a landed
// ticket must be able to reach, and as a current status it simply never
// advances. Genuinely terminal states (`cancelled`, `duplicate`, `blocked`)
// stay out — those are a human's word about the ticket, not a rung.
var reconcileRank = map[string]int{
	"triage": 0, "backlog": 1, "planned": 2, "decomposed": 3,
	"in_progress": 4, "in_review": 5, "done": 6,
}

// runReconcile ports `reconcile` (tests/fixtures/bbs-ticket.reference:3144-3267): advance
// index.json.status forward along the filesystem-derived ladder, never
// downgrading and never touching terminal/explicit states.
func runReconcile(args []string) {
	all, dry, quiet, one, before := false, false, false, "", ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--all":
			all = true
		case "--dry-run":
			dry = true
		case "--quiet":
			quiet = true
		case "--ticket":
			one, i = valueAt(args, i), i+1
		case "--close-reviewed-before":
			before, i = valueAt(args, i), i+1
		default:
			fmt.Fprintf(os.Stderr, "reconcile: unknown arg '%s'\n", args[i])
			os.Exit(2)
		}
	}
	if all && one != "" {
		fmt.Fprintln(os.Stderr, "reconcile: --all and --ticket are mutually exclusive")
		os.Exit(2)
	}

	if before != "" {
		if _, err := time.Parse(time.DateOnly, before); err != nil || all || one != "" {
			fmt.Fprintln(os.Stderr, "reconcile: --close-reviewed-before takes a YYYY-MM-DD date and no --all or --ticket")
			os.Exit(2)
		}
		if err := closeReviewedBefore(os.Stdout, resolveProject(), before, dry); err != nil {
			fmt.Fprintln(os.Stderr, "reconcile:", err)
			os.Exit(1)
		}
		os.Exit(0)
	}

	var env identity.Env
	if all || one != "" {
		env = resolveProject() // explicit target(s) — cwd ambiguity must not block
	} else {
		env = resolveEnv()
	}
	if all {
		ids, err := ticket.TicketIDs(env.ProjectHome)
		if err != nil {
			fmt.Fprintf(os.Stderr, "reconcile: no tickets dir at %s\n", filepath.Join(env.ProjectHome, "tickets"))
			os.Exit(0)
		}
		rc := 0
		for _, tid := range ids {
			if err := reconcileOne(os.Stdout, env, tid, dry, quiet); err != nil {
				rc = 1
			}
		}
		os.Exit(rc)
	}
	if one != "" {
		if err := reconcileOne(os.Stdout, env, one, dry, quiet); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	needTicket(env)
	if err := reconcileOne(os.Stdout, env, env.Ticket, dry, quiet); err != nil {
		os.Exit(1)
	}
	os.Exit(0)
}

// reconcileOne advances one ticket's status. out receives the per-ticket log —
// `bbs ticket reconcile` sends it to stdout; the dashboard, whose stdout is its
// own report, sends it to stderr.
func reconcileOne(out io.Writer, env identity.Env, tid string, dry, quiet bool) error {
	stEnv := env
	stEnv.Ticket = tid
	st := ticket.New(stEnv)
	th := st.Home()
	idx := filepath.Join(th, "index.json")
	doc, err := ticket.ReadDocStrict(idx)
	if err != nil {
		var re *ticket.ReadError
		if errors.As(err, &re) && re.Kind == ticket.KindMissing {
			if !quiet {
				fmt.Fprintf(out, "%s: skip (no index.json)\n", tid)
			}
			return nil
		}
		// A malformed or unreadable index is not an empty record: reconciling
		// it would rewrite the file with only a status field, destroying the
		// bytes the dashboard's strict read reports as corrupt. Skip, and
		// fail loud — stderr so the dashboard path (out=io.Discard) sees it.
		fmt.Fprintf(os.Stderr, "%s: skip — unreadable index.json: %s\n", tid, err)
		return err
	}
	cur := doc.Get("status")
	if cur == "" {
		cur = "triage"
	}
	// A paused or cancelled ticket is frozen where the human left it. Advancing
	// its status here would make the resume land on a rung the human never saw.
	if ctl := doc.Get("control.state"); ctl != "" {
		if !quiet {
			fmt.Fprintf(out, "%s: %s (skip — %s)\n", tid, cur, ctl)
		}
		return nil
	}
	target := reconcileTarget(th)

	curR, curKnown := reconcileRank[cur]
	if !curKnown {
		if !quiet {
			fmt.Fprintf(out, "%s: %s (skip — terminal/explicit)\n", tid, cur)
		}
		return nil
	}
	tgtR := reconcileRank[target]
	if tgtR <= curR {
		if !quiet {
			fmt.Fprintf(out, "%s: %s (no advancement; derived=%s)\n", tid, cur, target)
		}
		return nil
	}
	if dry {
		fmt.Fprintf(out, "%s: %s -> %s (dry-run)\n", tid, cur, target)
		return nil
	}
	if err := applyStatus(st, target, ""); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %s -> %s FAILED\n", tid, cur, target)
		return err
	}
	fmt.Fprintf(out, "%s: %s -> %s\n", tid, cur, target)
	return nil
}

// reconcileTarget derives the ladder rung from filesystem signals: the work
// landed (see landed) → done, pushed manifest or a PR pointer → in_review, else
// manifest.md → decomposed, plan.md → planned, requirement.md → backlog, else
// triage.
//
// Every rung stays a *fact* — a file on disk, a pushed flag, a merge in git.
// The qa and review-pr verdicts are deliberately not read here (ticket-layout.md
// § Status enum): a verified ticket nobody closed out is not finished, and
// deriving from verdicts would hide exactly that gap.
func reconcileTarget(th string) string {
	has := func(name string) bool {
		info, err := os.Stat(filepath.Join(th, name))
		return err == nil && info.Size() > 0
	}
	if landed(th) {
		return "done"
	}
	if ticket.ManifestAnyPushed(filepath.Join(th, "manifest.yaml")) {
		return "in_review"
	}
	// A PR pointer is the same rung as pushed: the change is out for review.
	// Whether that PR merged is a network question, and reconcile runs over
	// every ticket on every inbox tick — the merge shows up locally as
	// `landed` above, once the human pulls it.
	if idx := ticket.ReadIndex(filepath.Join(th, "index.json")); idx.Pointers.PR != "" {
		return "in_review"
	}
	switch {
	case has("manifest.md"):
		return "decomposed"
	case has("plan.md"):
		return "planned"
	case has("requirement.md"):
		return "backlog"
	default:
		return "triage"
	}
}

// applyStatus performs set-status's locked mutate + history append without
// exiting — used by reconcile in place of bash's `"$0" set-status` re-exec.
func applyStatus(st *ticket.Store, target, note string) error {
	if err := st.AcquireLock(); err != nil {
		return err
	}
	defer st.ReleaseLock()
	doc := st.LoadForMutate()
	old := doc.Get("status")
	doc.Set("status", target)
	stampDone(doc, old, target)
	if err := ticket.WriteDoc(st.IndexPath(), doc); err != nil {
		return err
	}
	extra := map[string]string{"from": old, "to": target}
	if note != "" {
		extra["note"] = note
	}
	b, _ := json.Marshal(extra)
	st.HistoryAppendExtra("status_changed", actorRole(), string(b))
	return nil
}

// landed reports whether the ticket's work is in its base in every repo the
// manifest names — the top rung of the ladder. A ticket branch landed when base
// merged it (a merge commit the human pulled); a ticket worked on the trunk
// (branch == base) has no merge to find and lands by its landing record.
// Foreman tickets never gain a commit of their own; Foreman sets them done when
// their phase lands.
//
// Every unknown answers false. No manifest, a repo whose checkout is gone, a
// git that failed: reconcile only advances, so a missed landing costs one tick
// and is picked up by the next, while a wrong one strands a live ticket at a
// terminal rung that reconcile will never move again. That asymmetry is why the
// branch test is "base merged this exact commit" and not "base can reach it" —
// see git.MergedTips for the vacuous cases the loose form reports as finished.
func landed(th string) bool {
	m, err := ticket.ReadManifest(filepath.Join(th, "manifest.yaml"))
	if err != nil || m.Version != "1" || len(m.Repos) == 0 {
		return false
	}
	if len(m.Repos) == 1 && m.Repos[0].Branch != "" && m.Repos[0].Branch == m.Repos[0].Base {
		return landedOnTrunk(th, m.Repos[0].Base)
	}
	for _, r := range m.Repos {
		if r.Branch == "" || r.Base == "" || r.Branch == r.Base {
			return false
		}
		// The worktree is the only absolute path a manifest row carries
		// (`canonical` is the marker "."), and every worktree of a repo shares
		// its refs. Once it is cleaned up, fall back to the process cwd — which
		// is the repo whenever this runs from a board or inbox tick, and simply
		// fails to resolve the branch when it isn't.
		dir := r.Worktree
		if dir != "" {
			if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
				dir = ""
			}
		}
		tip := git.RevParseIn(dir, r.Branch)
		if tip == "" || !mergedTips(dir, r.Base)[tip] {
			return false
		}
	}
	return true
}

// mergedTips memoizes one `git rev-list --merges` per (dir, base). reconcile
// runs over every ticket in a project, so without this a 135-ticket board would
// fork git 135 times for the same answer. A nil result is cached too: a repo
// that failed once fails the same way for the rest of the sweep.
//
// Expiring: the dashboard reconciles in the background for as long as it runs,
// and the TTL is what keeps that server honest — a CLI process is gone long before it
// matters, but a dashboard left running for a day would otherwise answer every
// snapshot from the git it read at boot, and never notice a branch landing.
const mergedTTL = 5 * time.Second

var (
	mergedMu    sync.Mutex
	mergedCache = map[string]mergedEntry{}
)

type mergedEntry struct {
	tips map[string]bool
	at   time.Time
}

func mergedTips(dir, base string) map[string]bool {
	key := dir + "\x00" + base
	mergedMu.Lock()
	defer mergedMu.Unlock()
	if e, ok := mergedCache[key]; ok && time.Since(e.at) < mergedTTL {
		return e.tips
	}
	tips := git.MergedTips(dir, base)
	mergedCache[key] = mergedEntry{tips: tips, at: time.Now()}
	return tips
}

// landingRecord is <ticket home>/landing.json: what a gate verified, so a
// ticket worked on the trunk can tell when that reached a commit.
type landingRecord struct {
	Repo  string            `json:"repo"`
	Head  string            `json:"head"`
	Files map[string]string `json:"files"` // path → verified blob id, "" = deleted
}

// writeLanding records the changed files of the checkout being verified: the
// working tree against HEAD, untracked included. Work committed before the gate
// leaves that empty; it is then what the commits since the ticket's start_sha
// changed, with the start as the head, so it reads as landed. With nothing to
// list, an earlier gate's record stands.
func writeLanding(ticketHome string) error {
	repo := gitOut("rev-parse", "--show-toplevel")
	head := gitOut("rev-parse", "HEAD")
	tree, err := worktreeTree(repo)
	if err != nil {
		return err
	}
	files, err := changedBlobs(repo, head, tree)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		start := readJSONField(filepath.Join(ticketHome, "checkpoint.json"), "start_sha")
		if !fullSHARe.MatchString(start) || !gitOKIn(repo, "merge-base", "--is-ancestor", start, head) {
			return nil
		}
		if files, err = changedBlobs(repo, start, head); err != nil || len(files) == 0 {
			return err
		}
		head = start
	}
	return writeJSONAtomic(filepath.Join(ticketHome, "landing.json"), landingRecord{Repo: repo, Head: head, Files: withoutStrays(ticketHome, repo, files)})
}

// withoutStrays leaves out untracked files from before the ticket: the commit
// of its work will not hold them. With nothing else, they are the work.
func withoutStrays(ticketHome, repo string, files map[string]string) map[string]string {
	created, err := time.Parse(time.RFC3339, readJSONField(filepath.Join(ticketHome, "index.json"), "created_at"))
	if err != nil {
		return files
	}
	untracked, _ := gitOutputBytes(repo, "ls-files", "-o", "-z", "--exclude-standard")
	own := maps.Clone(files)
	for _, path := range strings.Split(string(untracked), "\x00") {
		if fi, err := os.Lstat(filepath.Join(repo, path)); err == nil && fi.ModTime().Before(created) {
			delete(own, path)
		}
	}
	if len(own) == 0 {
		return files
	}
	return own
}

func changedBlobs(repo, from, to string) (map[string]string, error) {
	out, err := gitOutputBytes(repo, "diff-tree", "-r", "-z", "--no-renames", from, to)
	if err != nil {
		return nil, err
	}
	// ":<mode> <mode> <old> <new> <status>\0<path>\0" per file.
	fields := strings.Split(string(out), "\x00")
	files := map[string]string{}
	for i := 0; i+1 < len(fields); i += 2 {
		meta := strings.Fields(fields[i])
		if len(meta) != 5 {
			return nil, fmt.Errorf("git diff-tree: unexpected %q", fields[i])
		}
		blob := meta[3]
		if meta[4] == "D" {
			blob = ""
		}
		files[fields[i+1]] = blob
	}
	return files, nil
}

// landedOnTrunk: the ticket is in_review, every recorded file is clean in the
// checkout, and base gained a commit since the recorded head that touches one
// of them. Edits between the gate and the commit still count.
func landedOnTrunk(th, base string) bool {
	// Status first: only a ticket in review may close this way, and the rest
	// cost no git.
	if ticket.ReadIndex(filepath.Join(th, "index.json")).Status != "in_review" {
		return false
	}
	var rec landingRecord
	b, err := os.ReadFile(filepath.Join(th, "landing.json"))
	if err != nil || json.Unmarshal(b, &rec) != nil || rec.Repo == "" || !fullSHARe.MatchString(rec.Head) || len(rec.Files) == 0 {
		return false
	}
	status, ok := sweepGit(rec.Repo, "--no-optional-locks", "status", "--porcelain", "-z", "--no-renames", "--untracked-files=all")
	if !ok {
		return false
	}
	for _, entry := range strings.Split(status, "\x00") {
		if len(entry) > 3 {
			if _, dirty := rec.Files[entry[3:]]; dirty {
				return false
			}
		}
	}
	// Read base, not HEAD: a checkout switched to another branch proves nothing.
	log, ok := sweepGit(rec.Repo, "log", "--format=", "--name-only", "-z", "--no-renames", rec.Head+".."+base, "--")
	if !ok {
		return false
	}
	for _, path := range strings.Split(log, "\x00") {
		if _, touched := rec.Files[strings.TrimPrefix(path, "\n")]; touched {
			return true
		}
	}
	return false
}

// sweepGit memoizes a git answer for the length of one reconcile sweep, like
// mergedTips: tickets on one trunk ask the same questions of one checkout.
var (
	sweepMu    sync.Mutex
	sweepCache = map[string]sweepEntry{}
)

type sweepEntry struct {
	out string
	ok  bool
	at  time.Time
}

func sweepGit(dir string, args ...string) (string, bool) {
	key := dir + "\x00" + strings.Join(args, "\x00")
	sweepMu.Lock()
	defer sweepMu.Unlock()
	if e, hit := sweepCache[key]; hit && time.Since(e.at) < mergedTTL {
		return e.out, e.ok
	}
	out, err := git.Run(dir, args...)
	for k, old := range sweepCache {
		if time.Since(old.at) >= mergedTTL {
			delete(sweepCache, k)
		}
	}
	e := sweepEntry{out: string(out), ok: err == nil, at: time.Now()}
	sweepCache[key] = e
	return e.out, e.ok
}

// closeReviewedBefore is the one-off way out for tickets reviewed before gates
// wrote a landing record: it closes every in_review ticket last updated before
// day. A ticket with a record closes by itself, a paused one is the human's,
// and a managed project completes through `bbs team complete`.
func closeReviewedBefore(out io.Writer, env identity.Env, day string, dry bool) error {
	ids, err := ticket.TicketIDs(env.ProjectHome)
	if err != nil {
		return err
	}
	for _, id := range ids {
		env.Ticket = id
		st := ticket.New(env)
		doc, err := ticket.ReadDocStrict(st.IndexPath())
		if err != nil {
			continue
		}
		updated := doc.Get("updated_at")
		if doc.Get("status") != "in_review" || doc.Get("control.state") != "" || updated == "" || updated >= day ||
			fileExists(filepath.Join(st.Home(), "landing.json")) || fileExists(projectContractPath(st)) {
			continue
		}
		const note = "closed in bulk: no landing record"
		suffix := ""
		if dry {
			suffix = " (dry-run)"
		} else if err := applyStatus(st, "done", note); err != nil {
			return fmt.Errorf("%s: %w", id, err)
		}
		fmt.Fprintf(out, "%s: in_review -> done (%s)%s %s\n", id, note, suffix, ticket.Title(st.Home(), doc))
	}
	return nil
}
