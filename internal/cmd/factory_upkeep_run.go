package cmd

// One round of upkeep: a ticket and a worktree of its own, one unattended
// agent in it, and a ticket that says what became of it.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/2found/2build/internal/agent"
	"github.com/2found/2build/internal/dashboard"
	"github.com/2found/2build/internal/git"
	"github.com/2found/2build/internal/identity"
	"github.com/2found/2build/internal/ticket"
)

var (
	upkeepTimeLimit = 3 * time.Hour
	// upkeepGrace is between asking the agent's process group to stop and
	// killing it.
	upkeepGrace = 10 * time.Second
)

const upkeepRequirement = `# Weekly upkeep

Find one costly thing in this repository (a flaky or slow test, dead code, an
instruction that no longer holds), measure it, fix it, and prove the difference
with the same command. Finding nothing worth it is a valid end. Follow the
autopilot ` + "`upkeep`" + ` workflow.`

// upkeepBbs runs one bbs command in dir; tests replace it, because selfBin is
// the test binary there.
var upkeepBbs = func(dir string, env []string, args ...string) (string, error) {
	c := exec.Command(selfBin(), args...)
	c.Dir, c.Env = dir, env
	out, err := c.CombinedOutput()
	return string(out), err
}

func upkeepRun(repo, agentName string, log io.Writer) error {
	if upkeepUnitAt(repo).kind == "" {
		return fmt.Errorf("%s", upkeepUnsupported)
	}
	project, err := upkeepProject(repo)
	if err != nil {
		return err
	}
	release, err := upkeepLock(project)
	if err != nil {
		return err
	}
	defer release()
	if err := upkeepWaiting(identity.BabysitHome(), project); err != nil {
		return err
	}
	p, err := upkeepAgent(agentName)
	if err != nil {
		return err
	}

	// launchd and systemd stop a job with SIGTERM: take the agent down too.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	st, worktree, err := upkeepWorktree(repo, project)
	if err != nil {
		return err
	}
	base, err := upkeepGit(worktree, "rev-parse", "HEAD")
	if err != nil {
		_ = statusSet(st, "cancelled", actorRole())
		return fmt.Errorf("could not read the worktree %s: %w", worktree, err)
	}
	fmt.Fprintf(log, "%s upkeep: %s starts with %s in %s\n", isoNow(), st.Env.Ticket, p.Name, worktree)
	runErr := ctx.Err()
	if runErr == nil {
		runErr = upkeepAgentRun(ctx, p, worktree, upkeepEnv(worktree, st.Env.Ticket, p.Name))
	}
	upkeepSettle(st, worktree, base, runErr)
	status := ticket.ReadDoc(st.IndexPath()).Get("status")
	if runErr != nil {
		return fmt.Errorf("%s: %s: %w (ticket %s)", st.Env.Ticket, p.Name, runErr, status)
	}
	fmt.Fprintf(log, "%s upkeep: %s ended, ticket %s\n", isoNow(), st.Env.Ticket, status)
	return nil
}

// upkeepWaiting refuses a new round while an earlier one is open.
func upkeepWaiting(stateDir, project string) error {
	_, fixes := dashboard.ProjectUpkeep(upkeepOptions(stateDir), project)
	return upkeepOpenFix(fixes)
}

func upkeepOpenFix(fixes []dashboard.UpkeepFix) error {
	for _, f := range fixes {
		if f.Open {
			return fmt.Errorf("the last fix is waiting for you: %s (%s)", f.Ticket, f.Status)
		}
	}
	return nil
}

// upkeepWorktree opens the round's ticket, labelled before anything else can
// read it, and cuts its worktree the way a backlog ticket gets one. The
// owner's checkout stays as it is, whatever branch it is on.
func upkeepWorktree(repo, project string) (*ticket.Store, string, error) {
	env := identity.Env{Slug: project, Ticket: newTicketID(),
		ProjectHome: filepath.Join(identity.BabysitHome(), "projects", project)}
	st := ticket.New(env)
	st.EnsureDirs()
	err := withLock(st, func() error {
		doc := st.LoadForMutate()
		doc.EnsureDefaults(env.Ticket)
		doc.Set("id", env.Ticket)
		doc.Set("title", "Weekly upkeep")
		if err := doc.SetObj("labels", `["`+dashboard.UpkeepLabel+`"]`); err != nil {
			return err
		}
		return ticket.WriteDoc(st.IndexPath(), doc)
	})
	if err != nil {
		return nil, "", err
	}
	st.HistoryAppendExtra("ticket_initialized", actorRole(), "")
	out, err := upkeepBbs(repo, upkeepEnv(repo, env.Ticket, ""), "ticket", "ensure", "--ticket", env.Ticket,
		"--mode=worktree", "--type", "chore", "--slug-hint", "weekly-upkeep", "--from-input", upkeepRequirement)
	worktree := ""
	for _, line := range strings.Split(out, "\n") {
		if v, ok := strings.CutPrefix(line, "WORKTREE="); ok {
			worktree = v
		}
	}
	if err == nil && worktree != "" {
		return st, worktree, nil
	}
	_ = statusSet(st, "cancelled", actorRole())
	return nil, "", fmt.Errorf("could not cut a worktree: %v %s", err, strings.TrimSpace(out))
}

// upkeepEnv is this environment without the markers of the session that
// started the round, so the child is not taken for that session.
func upkeepEnv(dir, ticketID, agentName string) []string {
	drop := []string{"PWD", "BABYSIT_TICKET", "BBS_TICKET", "BABYSIT_SESSION", "BABYSIT_CURRENT_AGENT",
		"CLAUDE_CODE_SESSION_ID", "CLAUDECODE", "CODEX_SESSION_ID", "CODEX_THREAD_ID", "GROK_SESSION_ID", "GROK_AGENT",
		"PI_SESSION_ID", "CURSOR_AGENT", "ORCA_TERMINAL_HANDLE", "AGENT_ROLE", "GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE"}
	env := slices.DeleteFunc(os.Environ(), func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		return slices.Contains(drop, name)
	})
	env = append(env, "PWD="+dir, "BABYSIT_TICKET="+ticketID)
	if agentName != "" {
		// Nobody watches: a question goes out as NEEDS_CONTEXT.
		env = append(env, "AGENT_ROLE=general", "BABYSIT_CURRENT_AGENT="+agentName)
	}
	return env
}

func upkeepPrompt(p agent.Profile) string { return p.SkillRef("autopilot") + " upkeep --auto" }

func upkeepGit(dir string, args ...string) (string, error) {
	out, err := git.Run(dir, args...)
	return strings.TrimSpace(string(out)), err
}

// upkeepSettle closes the ticket of a round that changed nothing, which would
// otherwise hold back every later one: done when it ended well and wrote its
// handoff, cancelled when not, since an agent that never found the workflow
// also exits 0 with a clean tree. A round with a change, or one the agent marked
// blocked, waits for the owner.
func upkeepSettle(st *ticket.Store, worktree, base string, runErr error) {
	dirty, statusErr := upkeepGit(worktree, "status", "--porcelain")
	head, headErr := upkeepGit(worktree, "rev-parse", "HEAD")
	if statusErr != nil || headErr != nil || dirty != "" || head != base {
		return
	}
	switch ticket.ReadDoc(st.IndexPath()).Get("status") {
	case "done", "cancelled", "duplicate", "blocked":
		return
	}
	// autopilot records a block in its checkpoint.
	var run struct{ Status string }
	if b, err := os.ReadFile(filepath.Join(st.Home(), "checkpoint.json")); err == nil {
		if json.Unmarshal(b, &run) == nil && run.Status == "blocked" {
			return
		}
	}
	end := "cancelled"
	if handoffs, _ := filepath.Glob(filepath.Join(st.Home(), "handoffs", "*.md")); runErr == nil && len(handoffs) > 0 {
		end = "done"
	}
	if err := statusSet(st, end, actorRole()); err != nil {
		dashErr("upkeep: " + st.Env.Ticket + ": " + err.Error())
	}
}
