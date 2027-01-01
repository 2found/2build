package cmd

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/2found/2build/internal/agent"
	"github.com/2found/2build/internal/config"
	"github.com/2found/2build/internal/foreman"
	"github.com/2found/2build/internal/identity"
	"github.com/2found/2build/internal/orca"
	"github.com/2found/2build/internal/qaconfig"
	"github.com/2found/2build/internal/ticket"
	"github.com/spf13/cobra"
)

const foremanUsage = `Usage:
  bbs team list [--all]               (teams seen in the last week; --all for every one)
  bbs team inbox <id>
  bbs team report <parent-ticket>     read the last durable project report
  bbs team contract <parent> --file project.json
  bbs team bind <parent> --seed <key> --child <ticket>
  bbs team bind <parent> --phase <id> --child <phase-ticket>
  bbs team next <parent> [--json]     suggested next steps (advice; every verb keeps its own gate)
  bbs team snapshot <parent> --json
  bbs team readiness <parent> --action dispatch|finish --json
  bbs team readiness <parent> --action dispatch|integrate|land|release --phase <id> --json
  bbs team integrate <parent> --phase <id> [--message <text>]
                                         (compose the phase's finished tickets into one commit on base,
                                          taking edits made since their task done;
                                          conflicts are laid out in the phase worktree — resolve, run again)
  bbs team land <parent> --phase <id> [--commit-local <message>] [--approved <words>]
                                         (fast-forward base to the phase commit, composing again if base
                                          moved; --commit-local commits overlapping local changes first.
                                          Where RELEASE.md sends work through pull requests: opens the
                                          phase's, and merges it when run again after phase QA)
  bbs team release <parent> --phase <id> --request [--note <text>] [--wait <duration>]
                                         (publish the phase's human release approval; on an auto phase
                                          it is a confirmation that skips when unanswered by --wait, 30m)
  bbs team release <parent> --phase <id> --skip [--reason <text>]
                                         (skip an auto phase's release; it ships with a later one)
  bbs team release <parent> --phase <id> --file receipt.json
                                         (record a release verdict for the phase)
  bbs team evidence <parent> --phase <id> --begin --file spec.json
  bbs team evidence <parent> --phase <id> --carry --from <attempt-id>[,<attempt-id>] --reason <text> [--except <AC-id,...>]
                                         (carry earlier passed checks of this phase onto the current subject;
                                         re-test the excepted criteria with a normal --begin attempt)
  bbs team evidence <parent> --attempt <id> --file results.json
  bbs team progress <ticket> --file progress.json
  bbs team complete <parent> --foreman <id>
                                         (also writes the HTML recap; the Foreman terminal stays open)
  bbs team recap <parent>             (re)write <parent>/recap.html from project state + report.md
  bbs team log <parent> --phase <id|design|handover|start> --decision <text> --why <text>
                    --evidence <sha|path[:line]|url|rubric row> --result <verified|failed|open|inconclusive|...>
                    [--ticket <id>] [--actor <id>] [--supersedes <row-id>]
                                         (append a judgment to <parent>/decisions.jsonl; the recap lists it
                                         and flags evidence that does not resolve)
  bbs team register <id> [--dir <path>] [--workspace-title <title>] [--session <uuid>]
  bbs team adopt [<id>] [--agent <name>] [--auto]
                    [--plan-worker <name>] [--implement-worker <name>] [--qa-worker <name>]
  bbs team heartbeat <id> [--status <status>] [--session <uuid>]
  bbs team spawn [<id>] [--dir <path>] [--command <text>] [--agent <name>]
                    [--model <id>] [--effort <level>] [--auto]
                    [--plan-worker <name>] [--implement-worker <name>] [--qa-worker <name>]
                    (workers default to this Foreman's --agent; names: claude|codex|omp|grok|cursor)
  bbs team ensure <id>
  bbs team model [--agent <id>] [--complexity <simple|normal|hard>] [--phase-class <normal|critical|design>]
                    [--dir <repo-or-worktree>] [--json]
                    (with --agent, omitted complexity/phase-class default to normal)
  bbs team worker-command (--prompt <text> [--skill <name>] | --startup-only) [--agent <id>] [--pinned-agent <id>]
                            [--pinned-model <id>] [--pinned-effort <level>] [--host <host-id>] [--exact-session] [--dir <path>]
                            [--model <id>] [--effort <level>]
                            (--startup-only starts idle; it cannot be combined with --prompt or --skill)
  bbs team route --ticket <ticket> --task <task> [--agent <id>]
                    [--pinned-agent <id>] [--model <id>] [--effort <level>]
                    [--pinned-model <id>] [--pinned-effort <level>]
                    [--host <host-id>] [--exact-session]
                    [--complexity <value>] [--phase-class <value>]
                    [--hard-reason <money|auth|security|live-data|concurrency>] (required with --complexity hard)
                    [--selected-tier <lite|flash|pro|max>] [--override-provenance <source>]
                    [--pinned-model-provenance <source>] [--pinned-effort-provenance <source>]
  bbs team task create|launch|show|list|done|ask|answer|abandon ...
                    (bbs-owned assignments: Tasks, their Dispatches and worker questions)
  bbs team resource <status|reserve|release> ...
  bbs team batch <id> --tasks <task,task,...>
  bbs team batch show <id>
  bbs team watch [<id>] [--interval <sec>] [--idle <sec>] [--lines <n>]
                    [--status-interval <sec>] [--nudge <text>] [--max-nudges <n>] [--once]
                    [--worker-idle <sec>] [--worker-nudges <n>] [--attention-window <sec>]
                    [--supervised]
                    (--status-interval defaults to config foreman_status_interval, 3300;
                     --attention-window, default 120: early wakes arriving within it share one;
                     --supervised: the launchd/systemd form — stands by behind a running
                     watcher and exits 0 once no batch is open)
  bbs team supervisor status|install|uninstall
  bbs team retire <id> [--keep-workspace]
  bbs team hold <id>
  bbs team hold show <id>
  bbs team hold release <id>
  bbs team grant <id> [--hours <n>] [--max <n>] [--tickets <a,b>] [--unbounded]
  bbs team grant show <id>
  bbs team grant revoke <id>
`

// foremanSkillName names the skill in the opening prompt every spawned foreman gets, and the
// prefix on every poke sent into a running one. A workspace that comes up on a
// bare `claude` is just a Claude session sitting in a repo — it does not know
// it is a foreman until something tells it, and a long-lived one loses the
// skill to context compaction. Re-invoking is cheap and idempotent by the
// skill's own design, so the prompt doubles as the refresh. Every generated
// prompt also names --team-id; identity must survive compaction too.
//
// Unquoted: the agent profile shell-quotes it when rendering the command line.
// The `bbs:` prefix comes from the profile rather than being spelled here —
// an agent that discovers skills through a flat directory list exposes them
// bare, and a prompt naming the wrong prefix resolves to nothing at all.
const foremanSkillName = "team"

// foremanSkillPrompt always carries the durable coordinator identity. The
// skill invocation reloads the protocol after compaction; the id prevents a
// recovered session from guessing which foreman's inbox and claims it owns.
func foremanSkillPrompt(prof agent.Profile, rec foreman.Record, instruction string) string {
	prompt := prof.SkillRef(foremanSkillName) + " --team-id " + rec.ID
	if rec.Auto {
		prompt += " --auto"
	}
	prompt += foremanWorkerPromptFlags(rec)
	if instruction = strings.TrimSpace(instruction); instruction != "" {
		prompt += " " + instruction
	}
	return prompt
}

func newForemanCmd() *cobra.Command {
	return &cobra.Command{
		Use:                "team",
		Aliases:            []string{"foreman"},
		Short:              "run Team projects: lead sessions, workers, phases and handover",
		DisableFlagParsing: true,
		RunE: func(_ *cobra.Command, args []string) error {
			return runForeman(args)
		},
	}
}

// runForeman reports its own errors. The root command sets SilenceErrors and
// main only maps a returned error to exit 1, so anything returned from here
// would fail silently — the preflight messages exist precisely to be read.
func runForeman(args []string) error {
	if err := dispatchForeman(args); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		os.Exit(1)
	}
	return nil
}

func dispatchForeman(args []string) error {
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, foremanUsage)
		os.Exit(2)
	}
	sub, rest := args[0], args[1:]
	// A verb's flags are hand-parsed, so `--help` reached the flag loop and
	// answered "--help needs a value". Asking a command how it works must never
	// look like an error — and must never run the verb either.
	if wantsHelp(rest) {
		switch {
		case sub == "task" && rest[0] != "--help" && rest[0] != "-h":
			fmt.Print(usageFor(foremanTaskUsage, "bbs team task ", rest[0]))
		case sub == "resource" && rest[0] != "--help" && rest[0] != "-h":
			fmt.Print(usageFor(foremanResourceUsage, "bbs team resource ", rest[0]))
		case sub == "task":
			fmt.Print(foremanTaskUsage)
		case sub == "resource":
			fmt.Print(foremanResourceUsage)
		default:
			fmt.Print(usageFor(foremanUsage, "bbs team ", sub))
		}
		return nil
	}
	switch sub {
	case "list":
		return foremanList(rest)
	case "inbox":
		return foremanInbox(rest)
	case "report":
		return foremanReport(rest)
	case "contract", "bind", "snapshot", "readiness", "next", "evidence", "progress", "complete", "recap", "log", "release", "integrate", "land":
		return foremanProjectCommand(sub, rest)
	case "register":
		return foremanRegister(rest)
	case "adopt":
		return foremanAdopt(rest)
	case "heartbeat":
		return foremanHeartbeat(rest)
	case "spawn":
		_, err := foremanSpawn(rest)
		return err
	case "ensure":
		return foremanEnsure(rest)
	case "worker-command":
		return foremanWorkerCommand(rest)
	case "resource":
		return foremanResource(rest)
	case "batch":
		return foremanBatchCommand(rest)
	case "route":
		return foremanRoute(rest)
	case "task":
		return foremanTask(rest)
	case "model":
		return foremanModel(rest)
	case "watch":
		return foremanWatch(rest)
	case "supervisor":
		return foremanSupervisor(rest)
	case "retire":
		return foremanRetire(rest)
	case "hold":
		return foremanHold(rest)
	case "grant":
		return foremanGrant(rest)
	case "help", "--help", "-h":
		fmt.Print(foremanUsage)
		return nil
	}
	fmt.Fprintf(os.Stderr, "foreman: unknown subcommand '%s'\n%s", sub, foremanUsage)
	os.Exit(2)
	return nil
}

// flags is the shared arg parser for the foreman verbs: a leading positional
// id followed by --key value pairs. Flag parsing is disabled on the cobra
// command so `--command "…"` reaches us with its text intact.
func foremanFlags(args []string) (id string, kv map[string]string, err error) {
	kv = map[string]string{}
	i := 0
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		id, i = args[0], 1
	}
	for ; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "--") {
			return "", nil, fmt.Errorf("foreman: unexpected argument '%s'", a)
		}
		key := strings.TrimPrefix(a, "--")
		if key == "team" { // the Team spelling of --foreman <id>
			key = "foreman"
		}
		if key == "keep-workspace" || key == "unbounded" || key == "once" || key == "ack" || key == "auto" || key == "json" || key == "begin" || key == "carry" || key == "exact-session" || key == "startup-only" || key == "open" || key == "spec" || key == "created-terminal" || key == "supervised" || key == "request" || key == "skip" || key == "quota" || key == "all" { // the boolean flags
			kv[key] = "1"
			continue
		}
		if i+1 >= len(args) {
			return "", nil, fmt.Errorf("foreman: %s needs a value", a)
		}
		i++
		kv[key] = args[i]
	}
	return id, kv, nil
}

// foremanListWindow is how long a team that stopped reporting stays in the
// default list: records are never deleted, and a store of 70 finished teams
// hid the two that were running.
const foremanListWindow = 7 * 24 * time.Hour

func foremanList(args []string) error {
	_, kv, err := foremanFlags(args)
	if err != nil {
		return err
	}
	records := foreman.List()
	if len(records) == 0 {
		fmt.Println("no foremen registered")
		return nil
	}
	fmt.Printf("%-16s %-12s %-8s %-14s %-28s %-38s %s\n", "ID", "OWNER", "LIVE", "STATUS", "WORKSPACE", "SESSION", "DIR")
	hidden := 0
	for _, r := range records {
		seen, err := time.Parse(time.RFC3339, r.Heartbeat)
		if kv["all"] == "" && err == nil && time.Since(seen) > foremanListWindow {
			hidden++
			continue
		}
		live := "stale"
		if r.Live() {
			live = "live"
		}
		fmt.Printf("%-16s %-12s %-8s %-14s %-28s %-38s %s\n",
			r.ID, r.Owner, live, orDefault(r.Status, "-"), orDefault(r.WorkspaceTitle, "-"),
			orDefault(r.Session, "-"), r.WorkspaceDir)
	}
	if hidden > 0 {
		fmt.Printf("%d more not seen for 7 days: bbs team list --all\n", hidden)
	}
	return nil
}

// foremanInbox is a foreman's read of its own assignment set. It reconciles
// every ticket before reading it, because the failure this command exists to
// prevent is a foreman dispatching off a status the filesystem already moved
// past. Assignment is a field on the ticket, so this scan *is* the queue —
// there is no second list that can drift away from it.
func foremanInbox(args []string) error {
	id, _, err := foremanFlags(args)
	if err != nil {
		return err
	}
	if id == "" {
		return fmt.Errorf("foreman inbox: needs an id\n%s", foremanUsage)
	}

	env := identity.Resolve()
	tdir := filepath.Join(env.ProjectHome, "tickets")
	entries, err := os.ReadDir(tdir)
	if err != nil {
		return fmt.Errorf("foreman inbox: no tickets at %s", tdir)
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)

	// Loaded once, outside the loop: posture (hold / grant bounds) is a
	// property of the foreman reading its inbox, not of the tickets in it.
	// A missing record is not an error here — inbox is a read, and a
	// foreman with no record is treated as default autonomy.
	rec, _ := foreman.Load(id)
	now := time.Now()

	rows := 0
	for _, tid := range names {
		// Reconcile writes; a paused or cancelled ticket is skipped inside.
		_ = reconcileOne(io.Discard, env, tid, false, true)
		doc := ticket.ReadDoc(filepath.Join(tdir, tid, "index.json"))
		if doc.Get("assignee") != id {
			continue
		}
		if rows == 0 {
			fmt.Printf("%-16s %-14s %-12s %s\n", "TICKET", "STATUS", "CONTROL", "APPROVAL")
		}
		rows++
		childEnv := env
		childEnv.Ticket = tid
		approval, _, _ := approvalRead(ticket.New(childEnv))
		approval = orDefault(approval, "-")
		// A pending row under human hold means "wait for the human". Under
		// default autonomy (or a covering grant bound) it means the opposite
		// — the foreman is the one being waited on — and a foreman that read
		// plain `pending` and waited would stall the batch.
		if approval == "pending" {
			kind := doc.Get("approval.kind")
			if ok, _ := rec.Allows(tid, now); ok && kind != "release" && (kind != "project-plan" || rec.Auto) {
				approval = "pending(auto)"
			}
		}
		fmt.Printf("%-16s %-14s %-12s %s\n", tid,
			orDefault(doc.Get("status"), "triage"),
			orDefault(doc.Get("control.state"), "-"),
			approval)
	}
	if rows == 0 {
		fmt.Printf("%s: no tickets assigned\n", id)
	}
	return nil
}

func foremanRegister(args []string) error {
	id, kv, err := foremanFlags(args)
	if err != nil {
		return err
	}
	if id == "" {
		return fmt.Errorf("foreman register: needs an id\n%s", foremanUsage)
	}

	dir := kv["dir"]
	if dir == "" {
		if dir, err = os.Getwd(); err != nil {
			return err
		}
	}
	if dir, err = filepath.Abs(dir); err != nil {
		return err
	}

	// Re-registering keeps whatever the record already knows: a foreman that
	// restarts in the same workspace should not lose its workspace binding
	// just because this call did not repeat it.
	r, err := foreman.Load(id)
	if err != nil {
		r = foreman.Record{ID: id, Status: "idle"}
	}
	r.Owner = currentUser()
	r.ProjectDir = dir
	r.WorkspaceDir = dir
	if t := kv["workspace-title"]; t != "" {
		r.WorkspaceTitle = t
	}
	if s := kv["session"]; s != "" {
		r.Session = s
	}
	r.Heartbeat = foreman.Now()
	if err := foreman.Save(r); err != nil {
		return err
	}
	fmt.Printf("registered %s at %s\n", id, dir)
	return nil
}

// foremanAdopt makes direct skill invocation a first-class Foreman session.
// It binds the current Orca terminal to a stable id and records the actual
// agent, so later wakes use that agent's skill syntax. The operation is
// idempotent for the same terminal and refuses to steal a live identity.
func foremanAdopt(args []string) error {
	id, kv, err := foremanFlags(args)
	if err != nil {
		return err
	}
	client, err := orca.Preflight()
	if err != nil {
		return err
	}
	term, err := client.CurrentTerminal()
	if err != nil {
		return fmt.Errorf("foreman adopt must run inside the invoking Orca terminal: %w", err)
	}

	agentName := kv["agent"]
	if agentName == "" {
		agentName = term.AgentIdentity
	}
	if agentName == "" {
		agentName = agent.Detect().Agent
	}
	agentName = agent.Normalize(agentName)
	if agentName == "unknown" {
		return fmt.Errorf("foreman adopt: current agent is unknown; pass --agent %s", strings.Join(agent.Names(), "|"))
	}
	if term.AgentIdentity != "" && agent.Normalize(term.AgentIdentity) != agentName {
		return fmt.Errorf("foreman adopt: --agent %s conflicts with Orca terminal agent %s", agentName, term.AgentIdentity)
	}
	if _, err := agent.ByName(agentName); err != nil {
		return err
	}

	if id == "" {
		matches := map[string]bool{}
		for _, r := range foreman.List() {
			if r.WorkspaceTitle == term.Title {
				matches[r.ID] = true
			}
		}
		const prefix = "bbs team "
		if strings.HasPrefix(term.Title, prefix) {
			candidate := strings.TrimPrefix(term.Title, prefix)
			if foreman.ValidID(candidate) == nil {
				matches[candidate] = true
			}
		}
		if len(matches) != 1 {
			return errors.New("foreman adopt: first direct invocation needs a project-scoped id")
		}
		for match := range matches {
			id = match
		}
	}
	if err := foreman.ValidID(id); err != nil {
		return err
	}

	dir := term.WorktreePath
	if dir == "" {
		if dir, err = os.Getwd(); err != nil {
			return err
		}
	}
	if dir, err = filepath.Abs(dir); err != nil {
		return err
	}

	r, loadErr := foreman.Load(id)
	if loadErr != nil {
		if !errors.Is(loadErr, os.ErrNotExist) {
			return loadErr
		}
		r = foreman.Record{ID: id}
	} else {
		if r.Agent == "" && r.Session != "" && agentName != agent.Default {
			return fmt.Errorf("foreman %s has a legacy %s session — cannot adopt it as %s; retire it first", id, agent.Default, agentName)
		}
		if pinned := agent.Normalize(r.Agent); pinned != "" && pinned != agentName {
			return fmt.Errorf("foreman %s is pinned to %s — cannot adopt it as %s; retire it first", id, pinned, agentName)
		}
		if r.ProjectDir != "" {
			bound, absErr := filepath.Abs(r.ProjectDir)
			if absErr != nil {
				return absErr
			}
			if filepath.Clean(bound) != filepath.Clean(dir) {
				return fmt.Errorf("foreman %s is bound to %s — cannot adopt it from %s", id, bound, dir)
			}
		}
		if r.WorkspaceTitle != "" {
			ref, refErr := client.Ref(foremanTerm(client, r))
			if refErr == nil && ref != term.Handle {
				return fmt.Errorf("foreman %s is already running in another Orca terminal", id)
			}
			if refErr != nil && !errors.Is(refErr, orca.ErrNoTerminal) {
				return fmt.Errorf("cannot resolve foreman %s terminal: %w", id, refErr)
			}
		}
	}

	for _, other := range foreman.List() {
		if other.ID != id && other.WorkspaceTitle == term.Title {
			return fmt.Errorf("current Orca terminal is already adopted by foreman %s", other.ID)
		}
	}
	title := "bbs team " + id
	if ref, refErr := client.Ref(title); refErr == nil && ref != term.Handle {
		return fmt.Errorf("foreman %s is already running in another Orca terminal", id)
	} else if refErr != nil && !errors.Is(refErr, orca.ErrNoTerminal) {
		return fmt.Errorf("cannot resolve foreman %s terminal: %w", id, refErr)
	}
	if err := applyForemanWorkers(&r, kv); err != nil {
		return err
	}
	r.Auto = r.Auto || kv["auto"] == "1"
	if err := bindForemanTerminal(client, &r, term, dir, agentName); err != nil {
		return err
	}
	// Check-in: the watcher is the out-of-session fallback for this foreman's
	// own check --wait loop, so adopting a terminal guarantees one exists.
	spawnWatcher()
	fmt.Printf("adopted %s in %s as %s\n", id, title, agentName)
	fmt.Println(formatForemanWorkers(r))
	return nil
}

// bindForemanTerminal points r at term: it names the terminal "bbs team <id>"
// and saves the record. Adopt and the batch auto-rebind share it, so both
// leave the same binding behind.
func bindForemanTerminal(client *orca.Client, r *foreman.Record, term orca.Terminal, dir, agentName string) error {
	title := "bbs team " + r.ID
	if term.Title != title {
		if err := client.Rename(term.Handle, title); err != nil {
			return err
		}
	}
	r.Owner = currentUser()
	r.ProjectDir = dir
	r.WorkspaceDir = dir
	r.WorkspaceRef = term.Handle
	r.WorkspaceTitle = title
	r.Agent = agentName
	r.Status = "working"
	r.Heartbeat = foreman.Now()
	r.Unreachable = ""
	return foreman.Save(*r)
}

// rebindForemanToCurrent runs from the Foreman's own terminal (`foreman batch`).
// After an Orca restart the record still names a dead terminal and the watcher
// skips it; the live terminal re-binds it here. A recorded terminal that is
// still open and is a different one is never stolen.
func rebindForemanToCurrent(client *orca.Client, r foreman.Record) foreman.Record {
	h := os.Getenv("ORCA_TERMINAL_HANDLE")
	if h == "" || h == r.WorkspaceRef || r.ManualCommand {
		return r
	}
	terms, err := client.Terminals()
	if err != nil {
		return r
	}
	for _, t := range terms {
		if (r.WorkspaceRef != "" && t.Handle == r.WorkspaceRef) || (r.WorkspaceTitle != "" && t.Title == r.WorkspaceTitle) {
			if t.Handle != h {
				fmt.Printf("warning: foreman %s is bound to another open Orca terminal (%s); not rebinding — run `bbs team adopt %s` there or retire it\n", r.ID, t.Handle, r.ID)
			}
			return r
		}
	}
	term, err := client.CurrentTerminal()
	if err != nil {
		return r
	}
	agentName := agent.Normalize(r.Agent)
	if agentName == "" || agentName == "unknown" {
		agentName = agent.Normalize(term.AgentIdentity)
	}
	if agentName == "" || agentName == "unknown" {
		agentName = agent.Normalize(agent.Detect().Agent)
	}
	dir := r.ProjectDir
	if dir == "" {
		dir = term.WorktreePath
	}
	nr := r
	if err := bindForemanTerminal(client, &nr, term, dir, agentName); err != nil {
		fmt.Printf("warning: foreman %s could not rebind to this terminal: %v\n", r.ID, err)
		return r
	}
	fmt.Printf("rebound foreman %s to this Orca terminal (%s); the old one was closed\n", r.ID, term.Handle)
	return nr
}

func foremanHeartbeat(args []string) error {
	id, kv, err := foremanFlags(args)
	if err != nil {
		return err
	}
	if id == "" {
		return fmt.Errorf("foreman heartbeat: needs an id\n%s", foremanUsage)
	}
	r, err := foreman.Load(id)
	if err != nil {
		return err
	}
	if s := kv["status"]; s != "" {
		if strings.EqualFold(s, "done") {
			if err := foremanCompletionCurrent(r); err != nil {
				return fmt.Errorf("use foreman complete: %w", err)
			}
		}
		r.Status = s
	}
	if s := kv["session"]; s != "" {
		r.Session = s
	}
	r.Heartbeat = foreman.Now()
	return foreman.Save(r)
}

func foremanSpawn(args []string) (string, error) {
	id, kv, err := foremanFlags(args)
	if err != nil {
		return "", err
	}
	if kv["provider"] != "" {
		return "", fmt.Errorf("foreman spawn no longer accepts --provider; configure providers in the agent's native settings")
	}
	return spawnForemanWithOptions(id, kv["dir"], kv["command"], foremanSpawnOptions{
		Agent: kv["agent"], Model: kv["model"], Effort: kv["effort"],
		PlanWorker: kv[planWorkerFlag], ImplementWorker: kv[implementWorkerFlag], QAWorker: kv[qaWorkerFlag],
	}, kv["auto"] == "1")
}

// foremanEnsure is the idempotent watchdog entrypoint: an open terminal is a
// no-op; a closed one is recreated through spawnForeman, which either resumes
// an exact conversation or cold-starts on the durable Foreman skill contract.
func foremanEnsure(args []string) error {
	id, _, err := foremanFlags(args)
	if err != nil {
		return err
	}
	if id == "" {
		return fmt.Errorf("foreman ensure: needs an id\n%s", foremanUsage)
	}
	rec, err := foreman.Load(id)
	if err != nil {
		return err
	}
	client, err := orca.Preflight()
	if err != nil {
		return err
	}
	if strings.EqualFold(rec.Status, "done") {
		// A finished foreman is never recreated: its terminal stays open for
		// the human reading the recap, and if they closed it, respawning
		// would resurrect a completed batch as a fresh "idle" session.
		fmt.Printf("done %s — not recreating %s\n", id, rec.WorkspaceTitle)
		return nil
	}
	if _, err := client.Ref(foremanTerm(client, rec)); err == nil {
		// Check-in again on every ensure, including an already-open terminal:
		// the watcher may have exited while Orca kept the terminal alive.
		if !rec.ManualCommand {
			spawnWatcher()
		}
		fmt.Printf("running %s in %s\n", id, rec.WorkspaceTitle)
		return nil
	} else if !errors.Is(err, orca.ErrNoTerminal) {
		return fmt.Errorf("cannot tell whether %s is still running: %w", id, err)
	}
	_, err = spawnForeman(id, "", "", "")
	return err
}

// foremanWorkerCommand prints the command line that runs one worker on a
// prompt, so the foreman skill does not have to know which CLI it is dispatching
// or how that CLI spells "stop asking for approval". Resolution lives here for
// the same reason ticket identity has exactly one codepath: a bash conditional
// in SKILL.md would be a second place agent selection could drift.
//
// It preflights, so a missing binary — or a directory the agent would stop and
// ask about — is reported before Orca opens a terminal on a command that cannot
// run. --dir is the worker's cwd, defaulting to the repo the foreman is in,
// matching the `--worktree path:$REPO` the skill passes to `orca terminal create`.
func foremanWorkerCommand(args []string) error {
	_, kv, err := foremanFlags(args)
	if err != nil {
		return err
	}
	if kv["provider"] != "" {
		return fmt.Errorf("foreman worker-command no longer accepts --provider; configure providers in the agent's native settings")
	}
	startupOnly := kv["startup-only"] != ""
	if startupOnly {
		for _, key := range []string{"prompt", "skill"} {
			if _, supplied := kv[key]; supplied {
				return fmt.Errorf("foreman worker-command: --startup-only cannot be combined with --%s", key)
			}
		}
	}
	prompt := kv["prompt"]
	if prompt == "" && !startupOnly {
		return fmt.Errorf("foreman worker-command: needs --prompt <text> or --startup-only\n%s", foremanUsage)
	}
	if kv["exact-session"] == "" {
		config.WarnRetiredAgentSettings(os.Stderr)
	}
	discovery, discoveryErr := foremanAgentDiscovery()
	route, err := resolveForemanRouteWithDiscovery(kv, discovery, discoveryErr)
	if err != nil {
		return err
	}
	prof, err := agent.ByName(route.Agent)
	if err != nil {
		return err
	}
	prof.Model, prof.Effort = route.Model, route.Effort
	if err := prof.ValidateSettings(); err != nil {
		return err
	}
	if skill := kv["skill"]; skill != "" {
		prompt = prof.SkillRef(skill) + " " + prompt
	}
	if err := prof.Preflight(); err != nil {
		return err
	}
	dir := kv["dir"]
	if dir == "" {
		dir = qaconfig.RepoToplevel()
	} else if abs, absErr := filepath.Abs(dir); absErr == nil {
		dir = abs
	}
	if err := prof.PreflightDir(dir); err != nil {
		return err
	}
	if startupOnly {
		fmt.Println(prof.StartupCommand())
	} else {
		fmt.Println(prof.WorkerCommand(prompt))
	}
	return nil
}

// spawnForeman creates the Orca terminal a foreman runs in and registers the
// record in the same call, so a spawned foreman is never half-present: either
// both exist or the terminal is left for the operator to see. It returns the
// id it settled on — the dashboard sends no id when it wants the default, and
// still has to name the foreman it just created back to the human.
//
// It takes its inputs typed rather than as an argv: the dashboard's fields
// arrive as JSON, and round-tripping them through the flag parser would let an
// id beginning with "-" be re-read as a flag.
//
// Spawn is also the resume path. A registered id whose terminal has since been
// closed used to be a hard error ("retire it first"), which is the one thing a
// human must not do here: retiring drops the record, and with it the only
// pointer back to the conversation the foreman was having. So a registered id
// with a dead terminal re-opens the pinned agent instead. It resumes an exact
// recorded conversation when one exists and otherwise starts from durable
// Foreman state. A registered id whose terminal is still OPEN stays an error —
// that is a real collision, not a restart.
func spawnForeman(id, dir, command, agentFlag string, auto ...bool) (string, error) {
	return spawnForemanWithOptions(id, dir, command, foremanSpawnOptions{Agent: agentFlag}, auto...)
}

type foremanSpawnOptions struct {
	Agent, Model, Effort                  string
	PlanWorker, ImplementWorker, QAWorker string
}

func spawnForemanWithOptions(id, dir, command string, opts foremanSpawnOptions, auto ...bool) (string, error) {
	client, err := orca.Preflight()
	if err != nil {
		return "", err
	}

	dirGiven := dir != ""
	if dir == "" {
		if dir, err = os.Getwd(); err != nil {
			return "", err
		}
	}
	if dir, err = filepath.Abs(dir); err != nil {
		return "", err
	}
	if id == "" {
		id = "fm-" + filepath.Base(dir)
	}
	// Check before Create, not just in Save: a rejected id after the workspace
	// exists would leave an orphan workspace with no record naming it.
	if err := foreman.ValidID(id); err != nil {
		return "", err
	}

	r, loadErr := foreman.Load(id)
	resuming := loadErr == nil
	if resuming {
		if ref, err := client.Ref(foremanTerm(client, r)); err == nil {
			return "", fmt.Errorf("foreman %s already registered and running in %s — retire it first", id, ref)
		} else if !errors.Is(err, orca.ErrNoTerminal) {
			// Orca could not answer. Spawning anyway would create a second
			// terminal next to a live one we simply failed to see.
			return "", fmt.Errorf("cannot tell whether %s is still running: %w", id, err)
		}
		// A foreman is bound to ONE project. Resuming from wherever the human
		// happened to be standing must not re-point it: only an explicit --dir
		// moves a foreman.
		if !dirGiven && r.WorkspaceDir != "" {
			dir = r.WorkspaceDir
		}
	} else {
		r = foreman.Record{ID: id}
	}

	if len(auto) > 0 && auto[0] {
		r.Auto = true
	}
	if err := applyForemanWorkers(&r, map[string]string{
		planWorkerFlag: opts.PlanWorker, implementWorkerFlag: opts.ImplementWorker, qaWorkerFlag: opts.QAWorker,
	}); err != nil {
		return "", err
	}

	// The session id is minted here rather than read back afterwards. When the
	// agent supports an exact conversation handle, the uuid is the only safe
	// way to resume it: correlating after the fact through
	// ~/.babysit/sessions by cwd cannot tell two sessions in the same repo
	// apart, which is exactly the case a foreman lives in.
	//
	// A resume of a foreman that was registered rather than spawned starts
	// fresh — there is nothing to resume, and guessing a handle would fail at
	// launch.
	//
	session := r.Session

	// Which CLI runs this foreman. On a restart the recorded agent wins over
	// ambient preferences: the handle above is only meaningful to the CLI that
	// minted it. Re-resolving from a preference that changed since would hand a
	// different agent something it has never heard of.
	// An explicit --agent that contradicts the recording is a mistake worth naming
	// rather than silently honoring either way.
	var prof agent.Profile
	agentFlag := agent.Normalize(opts.Agent)
	if agentFlag == "auto" {
		agentFlag = "" // a resume always keeps the recorded agent
	}
	pinnedRecovery := resuming && (r.Agent != "" || r.Session != "")
	if resuming && r.Agent != "" {
		pinned := agent.Normalize(r.Agent)
		if agentFlag != "" && agentFlag != pinned {
			return "", fmt.Errorf("foreman %s is pinned to %s — cannot restart it as %s; "+
				"retire it first to start a fresh conversation", id, pinned, agentFlag)
		}
		prof, err = agent.ByName(pinned)
	} else if resuming && r.Session != "" {
		if agentFlag != "" && agentFlag != agent.Default {
			return "", fmt.Errorf("foreman %s has a %s session — cannot resume it as %s; "+
				"retire it first to start a fresh conversation", id, agent.Default, agentFlag)
		}
		prof, err = agent.ByName(agent.Default)
	} else {
		if agentFlag == "" {
			agentFlag = agent.Detect().Agent
			if agentFlag == "" || agentFlag == "unknown" {
				agentFlag = agent.Default
			}
		}
		prof, err = agent.ByName(agentFlag)
		if err == nil {
			prof.Model, prof.Effort = opts.Model, opts.Effort
		}
	}
	if err != nil {
		return "", err
	}
	if pinnedRecovery {
		for _, setting := range []struct{ name, flag, recorded string }{
			{"model", opts.Model, r.Model}, {"effort", opts.Effort, r.Effort},
		} {
			if setting.flag != "" && setting.flag != setting.recorded {
				return "", fmt.Errorf("foreman %s has pinned %s %q — cannot restart with %q; retire it first to change launch settings",
					id, setting.name, setting.recorded, setting.flag)
			}
		}
		prof.Provider, prof.Model, prof.Effort = r.Provider, r.Model, r.Effort
	} else {
		config.WarnRetiredAgentSettings(os.Stderr)
	}
	if command == "" {
		// We build the launch command from these settings; an explicit
		// --command runs whatever the caller wrote instead, so a pinned or
		// configured value the agent cannot honor is not ours to reject.
		if err := prof.ValidateSettings(); err != nil {
			return "", err
		}
	}

	// Mint the durable handle only once the profile is known, because what a
	// handle even IS depends on the agent. This includes the first restart of a
	// directly adopted session: its current conversation cannot be retroactively
	// named, but the replacement can be, making later restarts exact. Only some
	// agents take a uuid; omp gets a private session directory instead. Codex has
	// neither and gets "": it cold-starts rather than risk attaching this
	// foreman to another foreman's most-recent chat in the same repo.
	//
	// Recording a uuid against an agent that cannot be told to use it is the
	// specific bug this ordering prevents: the record would look resumable and
	// the resume would hand the CLI an id it has never heard of.
	hadSession := session != ""
	if session == "" {
		uuid := ""
		if prof.MintsSessionID() {
			if uuid, err = newSessionID(); err != nil {
				return "", err
			}
		}
		session = prof.SessionToken(uuid, filepath.Join(foreman.Dir(), id+".sessions"))
	}
	verb := "spawned"
	if resuming {
		verb = "restarted"
	}
	resumable := resuming && hadSession && prof.CanResume(session)
	if resumable {
		verb = "resumed"
	}
	explicitCommand := command != ""

	title := "bbs team " + id
	if command == "" {
		// Only when we build the command ourselves: an explicit --command is the
		// caller's business, and preflighting an agent it may not even invoke
		// would refuse a legitimate `--command "bash -l"`.
		if err := prof.Preflight(); err != nil {
			return "", err
		}
		if err := prof.PreflightDir(dir); err != nil {
			return "", err
		}
		prompt := foremanSkillPrompt(prof, r, "")
		if resumable {
			command = prof.ResumeCommand(session, prompt)
		} else {
			command = prof.NewSessionCommand(session, prompt)
		}
	}
	ref, err := client.Create(orca.CreateOpts{Title: title, Cwd: dir, Command: command})
	if err != nil {
		return "", err
	}

	r.Owner = currentUser()
	r.ProjectDir, r.WorkspaceDir = dir, dir
	r.WorkspaceRef, r.WorkspaceTitle = ref, title
	r.Session = session
	r.Agent = prof.Name
	r.Provider, r.Model, r.Effort = prof.Provider, prof.Model, prof.Effort
	r.ManualCommand = explicitCommand
	r.Status = "idle"
	r.Heartbeat = foreman.Now()
	r.Unreachable = ""
	if err := foreman.Save(r); err != nil {
		return "", fmt.Errorf("workspace %s created but registering %s failed: %w", ref, id, err)
	}
	if !explicitCommand {
		spawnWatcher()
	}
	fmt.Printf("%s %s in %s (%s, session %s)\n", verb, id, ref, dir, session)
	fmt.Println(formatForemanWorkers(r))
	return id, nil
}

// newSessionID mints the uuid v4 `claude --session-id` requires. crypto/rand
// matches newTicketID's source; unlike a ticket id this one has no epoch
// fallback, because a non-uuid would be rejected by the CLI at launch and the
// workspace would come up dead.
func newSessionID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("cannot mint a session id: %w", err)
	}
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant 10
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

// foremanRetire closes the workspace and drops the record. Retiring is not
// destructive to work: the tickets assigned to this foreman keep their
// assignment, so a replacement foreman registered under the same id picks
// them up.
func foremanRetire(args []string) error {
	id, kv, err := foremanFlags(args)
	if err != nil {
		return err
	}
	if id == "" {
		return fmt.Errorf("foreman retire: needs an id\n%s", foremanUsage)
	}
	msg, err := retireForeman(id, kv["keep-workspace"] != "")
	if err != nil {
		return err
	}
	fmt.Println(msg)
	return nil
}

// retireForeman drops a foreman record and, unless asked to keep it, closes the
// Orca terminal it was running in. Shared with the dashboard's retire endpoint:
// the two entry points must not drift, because a record dropped without its
// terminal closed leaves a pane that looks like a working foreman and can never
// be reached again from the list it was just removed from.
//
// Returns the line to report, which is not always "retired": a workspace left
// open is the one outcome the caller must be told about.
func retireForeman(id string, keepWorkspace bool) (string, error) {
	r, err := foreman.Load(id)
	if err != nil {
		return "", err
	}

	if !keepWorkspace && r.WorkspaceTitle != "" {
		client, err := orca.Preflight()
		if err != nil {
			// The record is still worth dropping — but say what was left
			// behind, so nobody hunts for a terminal that is still open.
			if rmErr := foreman.Remove(id); rmErr != nil {
				return "", rmErr
			}
			watchClear(id)
			return fmt.Sprintf("retired %s; workspace %q left open (%v)", id, r.WorkspaceTitle, err), nil
		}
		if err := client.Close(foremanTerm(client, r)); err != nil {
			return "", err
		}
	}
	if err := foreman.Remove(id); err != nil {
		return "", err
	}
	watchClear(id)
	return fmt.Sprintf("retired %s", id), nil
}

// foremanHold opts a foreman into human-held design checkpoints — the only
// path away from the autonomous default. Survives the session that said it.
func foremanHold(args []string) error {
	if len(args) > 0 && (args[0] == "release" || args[0] == "show") {
		verb := args[0]
		id, _, err := foremanFlags(args[1:])
		if err != nil {
			return err
		}
		if id == "" {
			return fmt.Errorf("foreman hold %s: needs an id\n%s", verb, foremanUsage)
		}
		if verb == "show" {
			return foremanHoldShow(id)
		}
		return foremanHoldRelease(id)
	}

	id, _, err := foremanFlags(args)
	if err != nil {
		return err
	}
	if id == "" {
		return fmt.Errorf("foreman hold: needs an id\n%s", foremanUsage)
	}
	r, err := foreman.Load(id)
	if err != nil {
		return err
	}
	r.Hold = &foreman.Hold{HeldBy: currentUser(), At: foreman.Now()}
	if err := foreman.Save(r); err != nil {
		return err
	}
	fmt.Printf("hold set on %s — design checkpoints escalate to a human\n", id)
	fmt.Println("release with: bbs team hold release " + id)
	return nil
}

func foremanHoldRelease(id string) error {
	r, err := foreman.Load(id)
	if err != nil {
		return err
	}
	if r.Hold == nil {
		fmt.Printf("%s has no hold — already on default autonomy\n", id)
		return nil
	}
	r.Hold = nil
	if err := foreman.Save(r); err != nil {
		return err
	}
	// The watcher may have exited while every record it saw was held (an
	// empty watch set is its terminal condition), so release re-arms it the
	// way adopt does — best-effort, idempotent under the watch lock.
	spawnWatcher()
	fmt.Printf("released hold on %s — design checkpoints self-resolve by default again\n", id)
	fmt.Println("work already escalated under the hold stands; in-flight workers keep going.")
	return nil
}

func foremanHoldShow(id string) error {
	r, err := foreman.Load(id)
	if err != nil {
		return err
	}
	if r.Hold == nil {
		fmt.Println("none — default autonomy")
		return nil
	}
	fmt.Printf("human hold — held by %s at %s\n", r.Hold.HeldBy, r.Hold.At)
	return nil
}

// foremanGrant optionally bounds a foreman's design-checkpoint autonomy —
// hours, max approvals, or ticket scope — in a form that survives the
// session that said it. Autonomy itself is the default; grant is not
// required for self-resolve. Use bbs team hold to put checkpoints back
// with a human.
//
// Bounds are opt-out rather than opt-in, and an unbounded grant has to be
// typed: `grant fm-a` with no bounds is refused, because the difference
// between "approve the next three designs while I sleep" and "approve
// anything forever" is exactly the difference this command exists to make
// visible.
func foremanGrant(args []string) error {
	if len(args) > 0 && (args[0] == "revoke" || args[0] == "show") {
		verb := args[0]
		id, _, err := foremanFlags(args[1:])
		if err != nil {
			return err
		}
		if id == "" {
			return fmt.Errorf("foreman grant %s: needs an id\n%s", verb, foremanUsage)
		}
		if verb == "show" {
			return foremanGrantShow(id)
		}
		return foremanGrantRevoke(id)
	}

	id, kv, err := foremanFlags(args)
	if err != nil {
		return err
	}
	if id == "" {
		return fmt.Errorf("foreman grant: needs an id\n%s", foremanUsage)
	}
	r, err := foreman.Load(id)
	if err != nil {
		return err
	}

	g := &foreman.Grant{GrantedBy: currentUser(), At: foreman.Now()}
	if h := kv["hours"]; h != "" {
		n, err := strconv.Atoi(h)
		if err != nil || n <= 0 {
			return fmt.Errorf("foreman grant: --hours needs a positive number, got %q", h)
		}
		g.ExpiresAt = time.Now().UTC().Add(time.Duration(n) * time.Hour).Format(time.RFC3339)
	}
	if m := kv["max"]; m != "" {
		n, err := strconv.Atoi(m)
		if err != nil || n <= 0 {
			return fmt.Errorf("foreman grant: --max needs a positive number, got %q", m)
		}
		g.MaxApprovals = n
	}
	if t := kv["tickets"]; t != "" {
		for _, part := range strings.Split(t, ",") {
			if p := strings.TrimSpace(part); p != "" {
				g.Tickets = append(g.Tickets, p)
			}
		}
	}
	if g.Unbounded() && kv["unbounded"] == "" {
		return fmt.Errorf("foreman grant: an unbounded grant must be typed — pass --hours/--max/--tickets, or --unbounded to mean it")
	}

	r.Grant = g
	// A grant is a bound on autonomy, not a way around a hold. Setting a
	// grant while held would look active and still escalate — clear the
	// hold so the operator's intent (self-resolve under these bounds) wins.
	if r.Hold != nil {
		r.Hold = nil
	}
	if err := foreman.Save(r); err != nil {
		return err
	}
	fmt.Printf("bounded %s design-checkpoint autonomy — %s\n", id, describeGrant(g))
	fmt.Println("autonomy is already the default; this only narrows it. the non-delegable floor still holds: money, auth and irreversible-data changes escalate.")
	return nil
}

func foremanGrantRevoke(id string) error {
	r, err := foreman.Load(id)
	if err != nil {
		return err
	}
	if r.Grant == nil {
		fmt.Printf("%s has no grant bound — already on default autonomy\n", id)
		return nil
	}
	r.Grant = nil
	if err := foreman.Save(r); err != nil {
		return err
	}
	// Revoke removes bounds only. It does not force human-held; that is
	// bbs team hold. Already-approved work is not rolled back.
	fmt.Printf("revoked grant bound on %s — back to unbounded default autonomy\n", id)
	fmt.Println("work already approved under the grant stands; in-flight workers keep going.")
	return nil
}

func foremanGrantShow(id string) error {
	r, err := foreman.Load(id)
	if err != nil {
		return err
	}
	if r.Grant == nil {
		if r.Hold != nil {
			fmt.Println("none — human hold (bbs team hold show " + id + ")")
			return nil
		}
		fmt.Println("none — default autonomy")
		return nil
	}
	fmt.Printf("%s — granted by %s at %s\n", describeGrant(r.Grant), r.Grant.GrantedBy, r.Grant.At)
	// Probe with a ticket the grant is meant to cover, so "inactive" reports a
	// real bound — expiry or budget — rather than the scope check tripping on
	// the empty string we passed it. Hold still wins if set.
	probe := ""
	if len(r.Grant.Tickets) > 0 {
		probe = r.Grant.Tickets[0]
	}
	if ok, reason := r.Allows(probe, time.Now()); !ok {
		fmt.Printf("inactive: %s\n", reason)
	}
	return nil
}

func describeGrant(g *foreman.Grant) string {
	if g.Unbounded() {
		return "unbounded"
	}
	var parts []string
	if g.ExpiresAt != "" {
		parts = append(parts, "until "+g.ExpiresAt)
	}
	if g.MaxApprovals > 0 {
		parts = append(parts, fmt.Sprintf("%d/%d approvals used", g.Used, g.MaxApprovals))
	}
	if len(g.Tickets) > 0 {
		parts = append(parts, "tickets "+strings.Join(g.Tickets, ","))
	}
	return strings.Join(parts, "; ")
}

func currentUser() string {
	if u, err := user.Current(); err == nil && u.Username != "" {
		return u.Username
	}
	return os.Getenv("USER")
}
