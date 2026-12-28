package cmd

import (
	"fmt"
	"os"

	"github.com/2found/2build/internal/identity"
	"github.com/2found/2build/internal/ticket"
)

// This file ports init of the retired bbs-ticket.bash (index.json seed + first
// manifest.yaml). The parser and writer live in internal/ticket/manifest.go. `ensure` stays delegated — it cuts
// git branches (safe-cut gate) and belongs with the base-ops slice.

// runInit ports init: seed index.json (ensure_defaults + id + pointers.branch +
// optional origin/parent/pointer fields), append a ticket_initialized history
// row on a fresh ticket, and seed manifest.yaml when one doesn't exist. No git:
// branch-cutting is `ensure`'s job.
func runInit(args []string) {
	env := resolveEnv()
	needTicket(env)

	var parent, otype, seed, pplan, ddoc, pos, repo, worktree string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--parent":
			parent, i = valueOf(args, i, "--parent"), i+1
		case "--origin-type":
			otype, i = valueOf(args, i, "--origin-type"), i+1
		case "--seed":
			seed, i = valueOf(args, i, "--seed"), i+1
		case "--plan":
			pplan, i = valueOf(args, i, "--plan"), i+1
		case "--design-doc":
			ddoc, i = valueOf(args, i, "--design-doc"), i+1
		case "--position":
			pos, i = valueOf(args, i, "--position"), i+1
		case "--repo":
			repo, i = valueOf(args, i, "--repo"), i+1
		case "--worktree":
			worktree, i = valueOf(args, i, "--worktree"), i+1
		}
	}

	st := ticket.New(env)
	st.EnsureDirs()
	acquireOrDie(st)

	f := st.IndexPath()
	fresh := !fileExists(f)
	doc := ticket.ReadDoc(f)
	doc.EnsureDefaults(env.Ticket) // unconditional in bash, idempotent here
	doc.Set("id", env.Ticket)
	doc.Set("pointers.branch", env.Branch)
	oldParent := doc.Get("parent")
	if parent != "" {
		doc.Set("parent", parent)
		doc.Set("origin.parent", parent)
	}
	if otype != "" {
		doc.Set("origin.type", otype)
	}
	if seed != "" {
		doc.Set("origin.seed", seed)
	}
	if pplan != "" {
		doc.Set("origin.plan", pplan)
	}
	if ddoc != "" {
		doc.Set("origin.design_doc", ddoc)
	}
	if pos != "" {
		doc.Set("origin.position", pos)
	}
	if repo != "" {
		doc.Set("pointers.repo", repo)
	}
	if worktree != "" {
		doc.Set("pointers.worktree", worktree)
	}
	if err := ticket.WriteDoc(f, doc); err != nil {
		st.ReleaseLock()
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if fresh {
		st.HistoryAppendExtra("ticket_initialized", actorRole(), "")
		m := st.ManifestPath()
		if !fileExists(m) {
			repos := []ticket.Repo{initRepo(repo, worktree, env)}
			if err := ticket.WriteManifest(m, env.Ticket, "", repos); err != nil {
				fmt.Fprintln(os.Stderr, "init: warning — manifest.yaml seed failed (continuing)")
			}
		}
	}

	st.ReleaseLock()
	if parent != "" && parent != env.Ticket {
		// Symmetric parent link: the parent lists this child (bs-w5p3c6mq).
		if ps := peerStore(st, parent); peerExists(ps) {
			if err := withLock(ps, func() error {
				return peerEdit(ps, "child_added", map[string]string{"child": env.Ticket}, func(d ticket.Doc) (bool, error) {
					return listAdd(d, "children", env.Ticket)
				})
			}); err != nil {
				fmt.Fprintln(os.Stderr, "init: warning — parent children link failed:", err)
			}
		}
		// Re-parented: the old parent stops listing it, as set-parent does.
		if oldParent != "" && oldParent != parent && oldParent != env.Ticket {
			if ops := peerStore(st, oldParent); peerExists(ops) {
				if err := withLock(ops, func() error {
					return peerEdit(ops, "child_removed", map[string]string{"child": env.Ticket}, func(d ticket.Doc) (bool, error) {
						return listRemove(d, "children", env.Ticket)
					})
				}); err != nil {
					fmt.Fprintln(os.Stderr, "init: warning — old parent children unlink failed:", err)
				}
			}
		}
	}
	if fresh {
		if err := seedCheckpoint(env, gitOut("rev-parse", "HEAD")); err != nil {
			fmt.Fprintf(os.Stderr, "init: warning — checkpoint.json seed failed (continuing): %v\n", err)
		}
	}
	fmt.Println(f)
	os.Exit(0)
}

// initRepo builds the single manifest repo entry init seeds: the --repo path
// (with --worktree) when given, else single_repo_json with the resolved slug.
func initRepo(repo, worktree string, env identity.Env) ticket.Repo {
	if repo != "" {
		wt := worktree
		if wt == "" {
			wt = "."
		}
		return ticket.Repo{Name: repo, Branch: env.Branch, Canonical: ".", Worktree: wt, Base: "main", Pushed: "false"}
	}
	slug := env.Slug // bash `${SLUG:-repo}`; identity already defaults empty→unknown
	if slug == "" {
		slug = "repo"
	}
	return ticket.Repo{Name: slug, Branch: env.Branch, Canonical: ".", Worktree: ".", Base: "main", Pushed: "false"}
}
