package cmd

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/2found/2build/internal/git"
	"github.com/2found/2build/internal/identity"
	"github.com/2found/2build/internal/orca"
	"github.com/2found/2build/internal/ticket"
)

// This file ports the `ensure` subcommand of the retired bbs-ticket.bash: the
// idempotent ticket-creation entry point. On a branch that already encodes a
// ticket it is a no-op that optionally seeds requirement.md; otherwise it
// derives a new ticket id + slug and cuts the branch per git-flow mode (trunk /
// branch / worktree), guarded by the safe-cut gate. It is the only bbs-ticket
// subcommand that mutates git, so the differential harness exercises it inside a
// throwaway repo.

var ensureTypeOK = map[string]bool{"feat": true, "fix": true, "chore": true, "bug": true, "refactor": true}

func runEnsure(args []string) {
	fromInput, slugHint, typ, promptReason := "", "", "feat", ""
	forceNoBranch := false
	modeFlag, fromRef, adopt := "", "", ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--from-input":
			v := valueAt(args, i)
			// Foot-gun guard: a short single-line value that is an existing file
			// almost always means "use this file's contents" — refuse with a hint.
			if fi, err := os.Stat(v); err == nil && !fi.IsDir() && !strings.Contains(v, "\n") && len(v) < 256 {
				fmt.Fprintf(os.Stderr, "ensure: --from-input got '%s' which is an existing file path.\n", v)
				fmt.Fprintf(os.Stderr, "  Did you mean: --from-input-file '%s'\n", v)
				fmt.Fprintln(os.Stderr, "  (--from-input takes literal text; use --from-input-file for paths)")
				os.Exit(2)
			}
			fromInput, i = v, i+1
		case "--from-input-file":
			if b, err := os.ReadFile(valueAt(args, i)); err == nil {
				fromInput = strings.TrimRight(string(b), "\n")
			}
			i++
		case "--slug-hint":
			slugHint, i = valueAt(args, i), i+1
		case "--type":
			typ, i = valueAt(args, i), i+1
		case "--reason":
			promptReason, i = valueAt(args, i), i+1
		case "--no-branch":
			forceNoBranch = true
		case "--mode":
			modeFlag, i = valueAt(args, i), i+1
		case "--from-ref":
			fromRef, i = valueAt(args, i), i+1
		case "--ticket":
			adopt, i = valueAt(args, i), i+1
		default:
			if strings.HasPrefix(args[i], "--mode=") {
				modeFlag = strings.TrimPrefix(args[i], "--mode=")
			}
		}
	}

	if !ensureTypeOK[typ] {
		fmt.Fprintf(os.Stderr, "ensure: invalid --type '%s' (feat|fix|chore|bug|refactor)\n", typ)
		os.Exit(2)
	}
	switch modeFlag {
	case "", "trunk", "worktree":
	default:
		fmt.Fprintf(os.Stderr, "ensure: invalid --mode '%s' (trunk|worktree)\n", modeFlag)
		os.Exit(2)
	}

	env := resolveEnv()
	if adopt != "" {
		if modeFlag != "worktree" || forceNoBranch {
			fmt.Fprintln(os.Stderr, "ensure: --ticket cuts an existing ticket's worktree; use it with --mode=worktree")
			os.Exit(2)
		}
		title, worktree, err := ticketToCheckOut(&env, adopt)
		if err != nil {
			fmt.Fprintln(os.Stderr, "ensure:", err)
			os.Exit(2)
		}
		if worktree.Worktree != "" {
			fmt.Printf("TICKET=%s\nBRANCH=%s\nTICKET_HOME=%s\nCREATED=0\nWORKTREE=%s\n", adopt, worktree.Branch, ticket.New(env).Home(), worktree.Worktree)
			os.Exit(0)
		}
		if slugHint == "" {
			slugHint = title
		}
		env.Ticket = "" // take the slow path below, under this id
	}

	// Fast-path: branch already encodes a ticket.
	if env.Ticket != "" {
		recordProjectDir("")
		st := ticket.New(env)
		reqPath := filepath.Join(st.Home(), "requirement.md")
		if fromInput != "" && !fileExists(reqPath) {
			st.EnsureDirs()
			_ = os.WriteFile(reqPath, []byte(fromInput+"\n"), 0o644)
			acquireOrDie(st)
			doc := st.LoadForMutate()
			doc.Set("pointers.requirement", "requirement.md")
			werr := ticket.WriteDoc(st.IndexPath(), doc)
			st.ReleaseLock()
			if werr != nil {
				fmt.Fprintln(os.Stderr, werr)
				os.Exit(1)
			}
			st.HistoryAppendExtra("requirement_seeded", actorRole(), "")
			if err := seedCheckpoint(env, gitOut("rev-parse", "HEAD")); err != nil {
				fmt.Fprintf(os.Stderr, "ensure: warning — checkpoint.json seed failed (continuing): %v\n", err)
			}
			fmt.Printf("TICKET=%s\n", env.Ticket)
			fmt.Printf("BRANCH=%s\n", env.Branch)
			fmt.Printf("TICKET_HOME=%s\n", st.Home())
			fmt.Println("CREATED=0")
			fmt.Printf("REQUIREMENT=%s\n", reqPath)
		} else {
			fmt.Printf("TICKET=%s\n", env.Ticket)
			fmt.Printf("BRANCH=%s\n", env.Branch)
			fmt.Printf("TICKET_HOME=%s\n", st.Home())
			fmt.Println("CREATED=0")
			if fileExists(reqPath) {
				fmt.Printf("REQUIREMENT=%s\n", reqPath)
			}
		}
		os.Exit(0)
	}

	// Slow-path: create a ticket branch.
	if !haveGit() {
		fmt.Fprintln(os.Stderr, "ensure: git not found — cannot create ticket branch")
		os.Exit(2)
	}
	if !insideWorkTree() {
		fmt.Fprintln(os.Stderr, "ensure: not in a git work tree — cannot create ticket branch")
		os.Exit(2)
	}

	// trunk (default): the ticket rides the current checkout. worktree: a
	// dedicated linked worktree on a scratch branch cut from local base (or
	// --from-ref). Workers never commit, so the branch never moves; the
	// ticket's work is its worktree's uncommitted tree.
	gfMode := modeFlag
	if gfMode == "" || forceNoBranch {
		gfMode = "trunk"
	}

	newTicket := orDefault(adopt, newTicketID())
	ticketID := ""
	branch := ""
	baseBranch := ""
	ensureWorktree, ensureCanonical := "", "."
	reused := ""

	if gfMode == "trunk" {
		ticketID = newTicket
		branch = env.Branch
		if branch == "unknown" || branch == "" {
			if b := gitOut("branch", "--show-current"); b != "" {
				branch = b
			} else {
				branch = "unknown"
			}
		}
		baseBranch = baseBranchIn("")
		if adopt == "" && fromInput == "" {
			if reused = blankTicket(env, branch); reused != "" {
				ticketID = reused
			}
		}
		fmt.Fprintf(os.Stderr, "ensure: mode=trunk — %s stays on branch '%s' (no branch cut)\n", ticketID, branch)
		fmt.Fprintf(os.Stderr, "ensure: identity is env-carried; run: export BABYSIT_TICKET=%s\n", ticketID)
	} else {
		newSlug := ""
		if slugHint != "" {
			newSlug = deriveSlug(slugHint)
		}
		if newSlug == "" && fromInput != "" {
			newSlug = deriveSlug(fromInput)
		}
		if newSlug == "" {
			fmt.Fprintln(os.Stderr, "ensure: refusing to cut a worktree with no slug — pass --from-input or --slug-hint")
			os.Exit(2)
		}
		newBranch := fmt.Sprintf("%s/%s_%s", typ, newTicket, newSlug)
		d := deliveryIn("")
		if d.Err != nil {
			fmt.Fprintln(os.Stderr, "ensure: "+d.Err.Error())
			os.Exit(2)
		}
		baseBranch = d.Base
		// Local base: a phase's tickets start from what the previous phase
		// landed, which origin lacks until a release pushes it. Where work lands
		// through pull requests, origin is the one that has it.
		srcRef := fromRef
		if srcRef == "" && d.Pull {
			if err := fetchBase("", baseBranch); err != nil {
				fmt.Fprintf(os.Stderr, "ensure: %v; cutting from what was fetched last\n", err)
			}
			followBase("", baseBranch)
			if ref := "refs/remotes/origin/" + baseBranch; gitOK("rev-parse", "--verify", "--quiet", ref+"^{commit}") {
				srcRef = ref
			}
		}
		if srcRef == "" {
			for _, ref := range []string{"refs/heads/" + baseBranch, "refs/remotes/origin/" + baseBranch} {
				if gitOK("rev-parse", "--verify", "--quiet", ref+"^{commit}") {
					srcRef = ref
					break
				}
			}
		}
		if srcRef == "" || !gitOK("rev-parse", "--verify", "--quiet", srcRef+"^{commit}") {
			fmt.Fprintf(os.Stderr, "ensure: cannot cut from '%s' — not a commit (base branch '%s')\n", orDefault(srcRef, baseBranch), baseBranch)
			os.Exit(2)
		}
		ensTop := gitOut("rev-parse", "--show-toplevel")
		if ensTop == "" {
			ensTop, _ = os.Getwd()
		}
		ensureCanonical = ensTop
		// `git worktree add` is not safe to run concurrently in one repo:
		// two of them race on .git/worktrees/<name>/commondir and one dies
		// reading the other's half-built directory. A foreman dispatching a
		// batch is exactly that shape, so serialize the add on its own lock.
		// Fail open on timeout: a leaked lock dir would otherwise block every
		// new ticket in the repo for good.
		wtLock := filepath.Join(gitCommonDir(), "bbs-worktree-add.lock")
		locked := lockAcquire(wtLock, 300)
		addOK := false
		if wt, ok := orcaWorktreeAdd(ensTop, newTicket+"_"+newSlug, newBranch, srcRef); ok {
			ensureWorktree, newBranch, addOK = wt.Path, wt.Branch, true
		} else {
			ensureWorktree = filepath.Join(ensTop, ".babysit", "worktrees", newTicket+"_"+newSlug)
			if _, err := os.Lstat(ensureWorktree); err == nil {
				if locked {
					lockRelease(wtLock)
				}
				fmt.Fprintf(os.Stderr, "ensure: worktree path %s already exists — remove it or resume the ticket there.\n", ensureWorktree)
				os.Exit(2)
			}
			excludeWorktreesIn(ensTop)
			_ = os.MkdirAll(filepath.Dir(ensureWorktree), 0o755)
			addOK = gitOK("worktree", "add", "--no-track", "-b", newBranch, "--", ensureWorktree, srcRef)
		}
		if locked {
			lockRelease(wtLock) // os.Exit skips defers — release by hand
		}
		if !addOK {
			fmt.Fprintf(os.Stderr, "ensure: git worktree add failed (%s → %s)\n", srcRef, ensureWorktree)
			os.Exit(2)
		}
		ticketID = newTicket
		branch = newBranch
		fmt.Fprintf(os.Stderr, "ensure: worktree ready at %s (scratch branch %s at %s)\n", ensureWorktree, newBranch, srcRef)
		fmt.Fprintln(os.Stderr, "ensure: current checkout untouched — cd into the worktree before doing any work")
	}

	// Init the ticket under one lock.
	stEnv := env
	stEnv.Ticket = ticketID
	stEnv.Branch = branch
	st := ticket.New(stEnv)
	st.EnsureDirs()
	acquireOrDie(st)
	doc := st.LoadForMutate()
	doc.EnsureDefaults(ticketID)
	doc.Set("id", ticketID)
	doc.Set("pointers.branch", branch)
	reqPath := ""
	if fromInput != "" {
		reqPath = filepath.Join(st.Home(), "requirement.md")
		_ = os.WriteFile(reqPath, []byte(fromInput+"\n"), 0o644)
		doc.Set("pointers.requirement", "requirement.md")
	}
	werr := ticket.WriteDoc(st.IndexPath(), doc)

	// Seed manifest.yaml if absent (non-fatal on failure).
	mPath := st.ManifestPath()
	var mErr error
	if werr == nil && (adopt != "" || !fileExists(mPath)) {
		repos := []ticket.Repo{{
			Name:      orDefault(stEnv.Slug, "repo"),
			Branch:    branch,
			Canonical: ensureCanonical, // absolute for a worktree: seal and integrate resolve the repo from it
			Worktree:  orDefault(ensureWorktree, "."),
			Base:      orDefault(baseBranch, "main"),
			Pushed:    "false",
		}}
		mErr = ticket.WriteManifest(mPath, ticketID, "", repos)
	}
	st.ReleaseLock()
	if werr != nil {
		fmt.Fprintln(os.Stderr, werr)
		os.Exit(1)
	}

	// History after the index write (bash appends inside the locked section, but
	// history.jsonl is a separate append-only file — order relative to the lock
	// doesn't affect its contents).
	initExtra := ""
	if promptReason != "" {
		b, _ := json.Marshal(map[string]string{"reason": promptReason})
		initExtra = string(b)
	}
	event := "ticket_initialized"
	if reused != "" {
		event = "ticket_reused"
	}
	if adopt != "" {
		event = "worktree_cut"
	}
	st.HistoryAppendExtra(event, actorRole(), initExtra)
	if fromInput != "" {
		st.HistoryAppendExtra("requirement_seeded", actorRole(), "")
	}
	if mErr != nil {
		fmt.Fprintln(os.Stderr, "ensure: warning — manifest.yaml seed failed (continuing)")
	}
	if err := seedCheckpoint(stEnv, gitOut("rev-parse", "HEAD")); err != nil {
		fmt.Fprintf(os.Stderr, "ensure: warning — checkpoint.json seed failed (continuing): %v\n", err)
	}

	recordProjectDir("")

	fmt.Printf("TICKET=%s\n", ticketID)
	fmt.Printf("BRANCH=%s\n", branch)
	fmt.Printf("TICKET_HOME=%s\n", st.Home())
	if adopt != "" || reused != "" {
		fmt.Println("CREATED=0")
	} else {
		fmt.Println("CREATED=1")
	}
	if ensureWorktree != "" {
		fmt.Printf("WORKTREE=%s\n", ensureWorktree)
	}
	if reqPath != "" {
		fmt.Printf("REQUIREMENT=%s\n", reqPath)
	}
	if gfMode == "trunk" {
		fmt.Printf("export BABYSIT_TICKET=%s\n", ticketID)
	}
	os.Exit(0)
}

// blankTicket is the newest ticket of the checkout on branch that nothing was
// ever written to: no title, requirement or plan, and not started. `ensure`
// without input takes it again instead of leaving one more empty record. Its
// start_sha moves to the current HEAD, where this work begins.
func blankTicket(env identity.Env, branch string) string {
	ids, _ := ticket.TicketIDs(env.ProjectHome)
	best, newest := "", ""
	for _, id := range ids {
		env.Ticket = id
		st := ticket.New(env)
		doc, err := ticket.ReadDocStrict(st.IndexPath())
		if err != nil || doc.Get("created_at") < newest || doc.Get("control.state") != "" ||
			(doc.Get("status") != "" && doc.Get("status") != "triage") {
			continue
		}
		m, err := ticket.ReadManifest(st.ManifestPath())
		if err != nil || len(m.Repos) != 1 || m.Repos[0].Branch != branch || m.Repos[0].Worktree != "." {
			continue
		}
		if ticket.Title(st.Home(), doc) != "" || fileExists(filepath.Join(st.Home(), "requirement.md")) || fileExists(filepath.Join(st.Home(), "plan.md")) {
			continue
		}
		best, newest = id, doc.Get("created_at")
	}
	if best == "" {
		return ""
	}
	env.Ticket = best
	path := filepath.Join(ticket.New(env).Home(), "checkpoint.json")
	if cp, err := readStrictObject(path, true); err == nil {
		cp["start_sha"] = gitOut("rev-parse", "HEAD")
		_ = writeJSONAtomic(path, cp)
	}
	return best
}

// ticketToCheckOut resolves a ticket that already exists (a backlog ticket from
// `bbs ticket import`) for `ensure --ticket <id> --mode=worktree`: its title
// names the worktree. A ticket whose worktree is still there returns it. One whose
// worktree is gone is refused, since a fresh cut would leave its work behind on
// the old branch; so is a closed ticket.
func ticketToCheckOut(env *identity.Env, id string) (string, ticket.Repo, error) {
	if !idRe.MatchString(id) {
		return "", ticket.Repo{}, fmt.Errorf("%q is not a ticket id", id)
	}
	env.Ticket = id
	st := ticket.New(*env)
	if !fileExists(st.IndexPath()) {
		return "", ticket.Repo{}, fmt.Errorf("no ticket %s in this project", id)
	}
	doc := st.LoadForMutate()
	if status := doc.Get("status"); status == "done" || status == "cancelled" || status == "duplicate" {
		return "", ticket.Repo{}, fmt.Errorf("ticket %s is %s", id, status)
	}
	if m, err := ticket.ReadManifest(st.ManifestPath()); err == nil {
		for _, repo := range m.Repos {
			// A relative row is a ticket that worked in the primary checkout.
			if !filepath.IsAbs(repo.Worktree) {
				continue
			}
			if fileExists(filepath.Join(repo.Worktree, ".git")) {
				return "", repo, nil
			}
			return "", ticket.Repo{}, fmt.Errorf("ticket %s already had a worktree, and it is gone: %s\nits branch and recorded work stand; bring it back with: git worktree add %s %s", id, repo.Worktree, repo.Worktree, repo.Branch)
		}
	}
	return orDefault(ticket.Title(st.Home(), doc), id), ticket.Repo{}, nil
}

// orcaWorktreeAdd creates a ticket or phase worktree through Orca when the
// caller runs in an Orca terminal and Orca tracks the repo, so the checkout
// follows Orca's workspace location rule and shows in its sidebar. ok=false
// (no Orca terminal, repo not registered, any CLI failure) means the caller
// cuts it with git under .babysit/worktrees/ as before.
func orcaWorktreeAdd(canonical, name, branch, baseRef string) (orca.Worktree, bool) {
	if os.Getenv("ORCA_TERMINAL_HANDLE") == "" {
		return orca.Worktree{}, false
	}
	c, err := orca.Preflight()
	if err != nil {
		return orca.Worktree{}, false
	}
	wt, err := c.WithCallTimeout(10*time.Minute).CreateWorktree(canonical, name, branch, baseRef)
	if err != nil {
		fmt.Fprintf(os.Stderr, "bbs: orca worktree create failed (%v) — using git worktree add\n", err)
		return orca.Worktree{}, false
	}
	return wt, true
}

// gitCommonDir returns the repository's shared git dir — the one holding
// worktrees/, so every checkout of the repo agrees on the path — resolved for
// the process cwd via internal/git. When git cannot answer (not a repo) the
// historical ".git" fallback stands: the worktree-add lock then lands in
// cwd/.git, only as wrong as it always was.
func gitCommonDir() string {
	if d := git.CommonDirIn(""); d != "" {
		return d
	}
	if abs, err := filepath.Abs(".git"); err == nil {
		return abs
	}
	return ".git"
}

// newTicketID mirrors bash: bs-<8 lowercase-alnum> from crypto rand, epoch
// fallback.
func newTicketID() string {
	const cs = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, 8)
	if _, err := rand.Read(b); err == nil {
		for i := range b {
			b[i] = cs[int(b[i])%len(cs)]
		}
		return "bs-" + string(b)
	}
	s := fmt.Sprintf("%d", time.Now().Unix())
	if len(s) > 8 {
		s = s[len(s)-8:]
	}
	return "bs-" + s
}

// deriveSlug mirrors the bash derive_slug pipeline: lowercase, non-[a-z0-9] →
// space, first ≤5 words joined by '-', truncate to 48 bytes, strip trailing '-'.
func deriveSlug(raw string) string {
	lower := strings.ToLower(raw)
	var sb strings.Builder
	for i := 0; i < len(lower); i++ {
		c := lower[i]
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
			sb.WriteByte(c)
		} else {
			sb.WriteByte(' ')
		}
	}
	words := strings.Fields(sb.String())
	if len(words) > 5 {
		words = words[:5]
	}
	joined := strings.Join(words, "-")
	if len(joined) > 48 {
		joined = joined[:48]
	}
	return strings.TrimRight(joined, "-")
}

// excludeWorktreesIn excludes .babysit/worktrees/ locally in dir's repository
// so worktrees nested there never show as untracked work.
func excludeWorktreesIn(dir string) {
	excl := gitOutIn(dir, "rev-parse", "--path-format=absolute", "--git-path", "info/exclude")
	if excl == "" {
		return
	}
	if b, err := os.ReadFile(excl); err == nil {
		for _, ln := range strings.Split(string(b), "\n") {
			// TrimRight "\r": core.autocrlf=true checkouts carry CRLF.
			if strings.TrimRight(ln, "\r") == ".babysit/worktrees/" {
				return
			}
		}
	}
	_ = os.MkdirAll(filepath.Dir(excl), 0o755)
	if f, err := os.OpenFile(excl, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
		_, _ = f.WriteString(".babysit/worktrees/\n")
		f.Close()
	}
}
