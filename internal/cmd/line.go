package cmd

// The line: how a ticket gets an agent. Starting a ticket opens a session on it
// in Orca. Work happens in the project's one checkout, so a ticket whose
// checkout is taken waits in the queue and starts by itself when it is free.
// Taking the finished work (commit, or release) goes to the same session.

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/2found/2build/internal/agent"
	"github.com/2found/2build/internal/dashboard"
	"github.com/2found/2build/internal/foreman"
	"github.com/2found/2build/internal/git"
	"github.com/2found/2build/internal/orca"
	"github.com/2found/2build/internal/ticket"
)

const (
	lineQueued  = dashboard.LineQueued
	lineStarted = dashboard.LineStarted
	lineTaken   = dashboard.LineTaken
)

// sessionStarting is how long a new session may take to appear in Orca's list;
// until then its checkout would read as free.
const sessionStarting = time.Minute

var (
	// lineMu keeps two starts from both finding the checkout free.
	lineMu sync.Mutex
	// lineOpened is when a session was last opened in a checkout.
	lineOpened = map[string]time.Time{}
)

// lineEntry is index.json's `line`. Why on disk is why the last start of a
// queued ticket failed.
type lineEntry = dashboard.Line

func readLine(doc ticket.Doc) lineEntry { return dashboard.LineOf(doc) }

// startable: work that has not begun. Anything else has, or had, its agent.
func startable(status string) bool {
	return slices.Contains([]string{"", "triage", "backlog", "planned"}, status)
}

func justNow(at string) bool {
	t, err := time.Parse(time.RFC3339, at)
	return err == nil && time.Since(t) < sessionStarting
}

func writeLine(st *ticket.Store, e lineEntry) error {
	b, _ := json.Marshal(e)
	return withLock(st, func() error {
		doc := st.LoadForMutate()
		if e.State == "" {
			delete(doc, "line")
			return ticket.WriteDoc(st.IndexPath(), doc)
		}
		if err := doc.SetObj("line", string(b)); err != nil {
			return err
		}
		if err := ticket.WriteDoc(st.IndexPath(), doc); err != nil {
			return err
		}
		st.HistoryAppendExtra("line_"+e.State, actorRole(), "")
		return nil
	})
}

// checkoutTaken says why the ticket cannot start in dir now, or "". What other
// tickets say comes from disk, so a second dashboard's sessions count too.
func checkoutTaken(st *ticket.Store, dir string, agents []orca.Agent, open map[string]bool) string {
	const starting = "a session is just starting"
	if time.Since(lineOpened[dir]) < sessionStarting {
		return starting
	}
	working := func(title string) string { return fmt.Sprintf("%q is working there", title) }
	for _, a := range agents {
		if a.Dir == dir && a.State != "done" {
			return working(a.Title)
		}
	}
	ids, _ := ticket.TicketIDs(st.Env.ProjectHome)
	for _, id := range ids {
		if id == st.Env.Ticket {
			continue
		}
		env := st.Env
		env.Ticket = id
		sibling := ticket.New(env)
		doc := ticket.ReadDoc(sibling.IndexPath())
		e := readLine(doc)
		if e.State != lineStarted && e.State != lineTaken {
			continue
		}
		if justNow(e.At) {
			return starting
		}
		// Its agent may not have reported yet: it can be asking to trust the
		// folder. Finished and stopped work leaves its terminal open.
		status := doc.Get("status")
		if open[e.Terminal] && (startable(status) || status == "in_progress" || e.State == lineTaken && status == "in_review") {
			return working(ticketTitle(sibling))
		}
	}
	n, err := uncommitted(dir)
	if err != nil {
		return "the folder is not a git repository"
	}
	if n > 0 {
		return fmt.Sprintf("%d changed file(s) are not committed yet", n)
	}
	return ""
}

// uncommitted counts the changed files of a checkout. An untracked file from
// before the last commit was left out of it on purpose: a folder may hold
// strays for ever.
func uncommitted(dir string) (n int, err error) {
	out, err := exec.Command("git", "-C", dir, "--no-optional-locks", "status", "--porcelain", "-z", "--no-renames", "-uall", "--ignore-submodules=all").Output()
	if err != nil {
		return 0, err
	}
	seconds, _ := strconv.ParseInt(gitOutIn(dir, "log", "-1", "--format=%ct"), 10, 64)
	for _, entry := range strings.Split(string(out), "\x00") {
		if len(entry) < 4 {
			continue
		}
		if entry[:2] == "??" {
			if fi, err := os.Lstat(filepath.Join(dir, entry[3:])); err != nil || fi.ModTime().Unix() < seconds {
				continue
			}
		}
		n++
	}
	return n, nil
}

var errLineRunning = errors.New("an agent already has this ticket")

// lineTakenError is why the checkout is not free. The dashboard translates
// these (whyText in web/src/lib/factory.ts).
type lineTakenError string

func (e lineTakenError) Error() string { return string(e) }

func isTaken(err error) bool {
	var taken lineTakenError
	return errors.As(err, &taken)
}

// openTerminals are the handles Orca still shows, whatever runs in them.
func openTerminals(c *orca.Client) (map[string]bool, error) {
	terminals, err := c.Terminals()
	open := map[string]bool{}
	for _, t := range terminals {
		open[t.Handle] = true
	}
	return open, err
}

func ticketTitle(st *ticket.Store) string {
	if t := ticket.ReadDoc(st.IndexPath()).Get("title"); t != "" {
		return t
	}
	return st.Env.Ticket
}

// lineStart opens a session on the ticket. Without force it answers a
// lineTakenError when the checkout is not free.
func lineStart(c *orca.Client, st *ticket.Store, dir string, auto, force bool) (lineEntry, error) {
	agents, err := c.Agents()
	if err != nil {
		return lineEntry{}, err
	}
	open, err := openTerminals(c)
	if err != nil {
		return lineEntry{}, err
	}
	if e := readLine(ticket.ReadDoc(st.IndexPath())); open[e.Terminal] {
		return e, fmt.Errorf("%w: it is open in Orca", errLineRunning)
	}
	if !force {
		if why := checkoutTaken(st, dir, agents, open); why != "" {
			return lineEntry{}, lineTakenError(why)
		}
	}
	call := lineAgent().SkillRef("autopilot") + " "
	if auto {
		call += "--auto "
	}
	was, err := claimLine(st, auto)
	if err != nil {
		return was, err
	}
	if err := beginWork(st, dir); err != nil {
		return was, errors.Join(err, writeLine(st, was))
	}
	e, err := openSession(c, st, dir, ticketTitle(st), call+st.Env.Ticket)
	if err != nil {
		return e, errors.Join(err, writeLine(st, was))
	}
	e.State, e.Auto = lineStarted, auto
	return e, writeLine(st, e)
}

// claimLine marks the ticket started before its session is opened: a second
// dashboard on this machine runs the same queue. It returns what stood there.
func claimLine(st *ticket.Store, auto bool) (was lineEntry, err error) {
	err = withLock(st, func() error {
		doc := st.LoadForMutate()
		was = readLine(doc)
		if was.State == lineStarted && justNow(was.At) {
			return fmt.Errorf("%w: it is just starting", errLineRunning)
		}
		b, _ := json.Marshal(lineEntry{State: lineStarted, At: time.Now().UTC().Format(time.RFC3339), Auto: auto})
		if err := doc.SetObj("line", string(b)); err != nil {
			return err
		}
		return ticket.WriteDoc(st.IndexPath(), doc)
	})
	return was, err
}

// beginWork records where the work happens and what it starts from, which tells
// later whether it was committed. `ticket ensure` does it for a ticket made in
// a checkout; one made on the dashboard learns its checkout here.
func beginWork(st *ticket.Store, dir string) error {
	branch := gitOutIn(dir, "branch", "--show-current")
	if branch == "" || fileExists(st.ManifestPath()) {
		return nil
	}
	base := baseBranchIn(dir)
	if !gitOKIn(dir, "rev-parse", "--verify", "-q", "refs/heads/"+base) {
		base = branch
	}
	return withLock(st, func() error {
		err := ticket.WriteManifest(st.ManifestPath(), st.Env.Ticket, "", []ticket.Repo{{
			Name: orDefault(st.Env.Slug, "repo"), Branch: branch, Canonical: ".", Worktree: ".", Base: base, Pushed: "false",
		}})
		if err != nil {
			return err
		}
		return setStartSHA(st, gitOutIn(dir, "rev-parse", "HEAD"))
	})
}

// lineAgent is the CLI a new session runs: the default one, else the first
// that is installed.
func lineAgent() agent.Profile {
	first, _ := agent.ByName(agent.Default)
	for _, name := range append([]string{agent.Default}, agent.Names()...) {
		if p, err := agent.ByName(name); err == nil && p.Preflight() == nil {
			return p
		}
	}
	return first
}

// openSession starts an agent on one prompt in the project's folder. Its
// questions go to the dashboard, where the person who pressed the button is. A
// folder the agent has not been told to trust is no obstacle here: it asks once,
// in a terminal that person can open.
func openSession(c *orca.Client, st *ticket.Store, dir, title, prompt string) (lineEntry, error) {
	p := lineAgent()
	if err := p.Preflight(); err != nil {
		return lineEntry{}, err
	}
	e := lineEntry{At: time.Now().UTC().Format(time.RFC3339)}
	var err error
	if p.MintsSessionID() {
		if e.Session, err = newSessionID(); err != nil {
			return e, err
		}
	}
	env := "AGENT_ROLE=dashboard "
	if st != nil {
		env += "BABYSIT_TICKET=" + st.Env.Ticket + " "
	}
	e.Terminal, err = c.Create(orca.CreateOpts{Title: title, Cwd: dir, Command: env + p.NewSessionCommand(e.Session, prompt)})
	if err == nil {
		lineOpened[dir] = time.Now()
	}
	return e, err
}

// lineTake has the finished work committed and pushed, or released too, by the
// session that did it when it is still open, else by a new one.
func lineTake(c *orca.Client, st *ticket.Store, dir string, release bool) error {
	id := st.Env.Ticket
	done := fmt.Sprintf("then run `BABYSIT_TICKET=%s bbs ticket set-status done`.", id)
	ask := fmt.Sprintf("The owner accepted %s on the dashboard. Commit only this ticket's changes on the current branch, push when there is a remote, %s Do not release.", id, done)
	if deliveryIn(dir).Pull {
		take := fmt.Sprintf("The owner accepted %s on the dashboard. Commit only this ticket's changes on a branch of their own and run `BABYSIT_TICKET=%s bbs delivery land`, ", id, id)
		ask = take + done + " Do not release."
		if release {
			ask = take + fmt.Sprintf("then make the production release they asked for with the %s skill, %s", lineAgent().SkillRef("release"), done)
		}
	} else if release {
		ask = fmt.Sprintf("The owner accepted %s on the dashboard and asks for a production release. Commit this ticket's changes, push, release them with the %s skill, %s", id, lineAgent().SkillRef("release"), done)
	}
	doc := ticket.ReadDoc(st.IndexPath())
	if s := doc.Get("status"); s != "in_review" {
		return fmt.Errorf("%s is %s: only finished work can be accepted", id, s)
	}
	e := readLine(doc)
	terminals, err := openTerminals(c)
	if err != nil {
		return err
	}
	open := terminals[e.Terminal]
	switch {
	case open && e.State == lineTaken:
		return fmt.Errorf("%w: it is handing the work over", errLineRunning)
	case open:
		err = c.SendEnterHandle(e.Terminal, ask)
		e.At = time.Now().UTC().Format(time.RFC3339)
	default:
		auto := e.Auto
		e, err = openSession(c, st, dir, ticketTitle(st), ask)
		e.Auto = auto
	}
	if err != nil {
		return err
	}
	e.State = lineTaken
	return writeLine(st, e)
}

// lineLead reports a ticket a live team lead owns: the lead starts it.
func lineLead(doc ticket.Doc) string {
	if id := doc.Get("assignee"); id != "" {
		if r, err := foreman.Load(id); err == nil && r.Live() {
			return id
		}
	}
	return ""
}

// checkoutOf is the project folder a path belongs to: the repository's primary
// worktree.
func checkoutOf(dir string) (string, error) {
	root, ok := git.PrimaryWorktreeIn(dir)
	if !ok || root == "" {
		return "", fmt.Errorf("%s is not a git repository", dir)
	}
	return root, nil
}
