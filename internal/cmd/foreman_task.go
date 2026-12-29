package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/2found/2build/internal/agent"
	"github.com/2found/2build/internal/foreman"
	"github.com/2found/2build/internal/identity"
	"github.com/2found/2build/internal/orca"
	"github.com/2found/2build/internal/ticket"
)

const foremanTaskUsage = `Usage:
  bbs team task create <foreman-id> --ticket <ticket> --kind <kind> --spec-file <path>
  bbs team task launch <task> --agent <id> --worktree <path> --profile <profile>
                          [--complexity <simple|normal|hard>] [--phase-class <normal|critical|design>]
                          [--hard-reason <money|auth|security|live-data|concurrency>]
                          [--model <id>] [--effort <level>] [--host <host-id>] [--skill <name>]
                          [--terminal <handle> [--created-terminal]]
  bbs team task show <task> [--json] [--spec]
  bbs team task list [<foreman-id>] [--open]
  bbs team task done <task> --outcome succeeded|failed --summary <text>
                        [--dispatch <id>] [--report-path <path>] [--files-modified <a,b>]
                        [--no-gate <why>] [--artifacts <paths.json>]
  bbs team task built <task> [--dispatch <id>] [--no-gate <why>] [--artifacts <paths.json>]
  bbs team task ask <task> (--body <question> | --resume <question-id>) [--timeout <sec>]
  bbs team task answer <task> --id <question-id> (--body <text> | --body-file <path>)
  bbs team task abandon <task> --reason <text>

A Task is one Foreman assignment; each launch of a worker for it is a
Dispatch. bbs keeps both on disk: Orca only hosts the worker's terminal.
launch is the whole start of a worker. --complexity/--phase-class pick the
model and record the route (a repair or redirect without them takes its
ticket's route); --profile (plan, standard, android-simulator, ios-simulator,
local-ml) reserves machine capacity. With no room it prints ADMISSION=queued
and keeps the request: hand the Task to bbs team batch, whose watcher launches
it when there is room. It starts the agent with ` + "`orca agent launch`" + ` (or types the assignment into
--terminal, a live session or one you created with ` + "`orca terminal create`" + `) and
records the launch evidence on the ticket. The worker reports with done, asks
with ask (it blocks until answered or --timeout, default 540s, capped below
the prompt-cache TTL), and sends nothing else.

--kind is required so the gate is a choice, never an omission: a succeeded
done for a ticket-session kind (ticket, repair, refresh, redirect) is refused until the ticket passes readiness (review, or light when
heavy checks are deferred), so a missing gate is fixed by the warm session
that owns it, not by a cold follow-up. --no-gate <why> reports anyway.
A succeeded done for a ticket of a team project records its work for the
phase: the worktree's uncommitted tree as the snapshot the phase composes
(integrate takes later edits), or --artifacts {"paths":[...]} for an
artifact-only ticket.

A phase session (--kind phase) builds a one-ticket phase and verifies it in
the same session: built records the ticket's work once its focused checks
pass (the same gate and snapshot a ticket session's done records), so the
session can integrate and land the phase itself; its succeeded done is
refused until the phase is landed and verified.
`

// taskWorkerExitGrace keeps a just-launched worker whose agent Orca has not
// detected yet from reading as exited.
const taskWorkerExitGrace = 2 * time.Minute

func foremanTask(args []string) error {
	if len(args) == 0 {
		fmt.Print(foremanTaskUsage)
		return nil
	}
	sub, rest := args[0], args[1:]
	switch sub {
	case "create":
		return foremanTaskCreate(rest)
	case "launch":
		return foremanTaskLaunch(rest)
	case "show":
		return foremanTaskShow(rest)
	case "list":
		return foremanTaskList(rest)
	case "done":
		return foremanTaskDone(rest)
	case "built":
		return foremanTaskBuilt(rest)
	case "ask":
		return foremanTaskAsk(rest)
	case "answer":
		return foremanTaskAnswer(rest)
	case "abandon":
		return foremanTaskAbandon(rest)
	case "help", "--help", "-h":
		fmt.Print(foremanTaskUsage)
		return nil
	}
	return fmt.Errorf("foreman task: unknown subcommand %q\n%s", sub, foremanTaskUsage)
}

func taskArgs(verb string, args []string, required ...string) (string, map[string]string, error) {
	id, kv, err := foremanFlags(args)
	if err != nil {
		return "", nil, err
	}
	if id == "" {
		return "", nil, fmt.Errorf("foreman task %s: needs an id\n%s", verb, foremanTaskUsage)
	}
	for _, key := range required {
		if strings.TrimSpace(kv[key]) == "" {
			return "", nil, fmt.Errorf("foreman task %s: --%s is required\n%s", verb, key, foremanTaskUsage)
		}
	}
	return id, kv, nil
}

func foremanTaskCreate(args []string) error {
	id, kv, err := taskArgs("create", args, "ticket", "kind", "spec-file")
	if err != nil {
		return err
	}
	if _, err := foreman.Load(id); err != nil {
		return fmt.Errorf("foreman task create: %w", err)
	}
	if kv["kind"] == phaseTaskKind {
		if err := phaseSessionFits(kv["ticket"]); err != nil {
			return fmt.Errorf("foreman task create: %w", err)
		}
	}
	spec, err := os.ReadFile(kv["spec-file"])
	if err != nil {
		return fmt.Errorf("foreman task create: %w", err)
	}
	t, err := foreman.CreateTask(id, kv["ticket"], kv["kind"], spec)
	if err != nil {
		return fmt.Errorf("foreman task create: %w", err)
	}
	if home := resolveEnv().ProjectHome; home != "" {
		if t, err = foreman.UpdateTask(t.ID, func(t *foreman.Task) error { t.ProjectHome = home; return nil }); err != nil {
			return fmt.Errorf("foreman task create: %w", err)
		}
	}
	fmt.Println("TASK=" + t.ID)
	fmt.Println("SPEC=" + foreman.SpecPath(t.ID))
	return nil
}

// taskWorkerPrompt is the whole worker protocol. The assignment itself stays
// on disk, so the prompt is short enough to type into any agent TUI.
func taskWorkerPrompt(skillRef, task, dispatch string) string {
	prompt := fmt.Sprintf("You are a bbs Team worker for Task %s, Dispatch %s. "+
		"Read your assignment with `bbs team task show %s --spec` and run all of it in this session. "+
		"Send no status or heartbeat messages; record milestones with `bbs team progress` only when the assignment asks. "+
		"Decide what the brief leaves open yourself and record it. Ask the lead only about money, access, data loss, a published interface or a dropped criterion, and keep building your default meanwhile: `bbs team task ask %s --timeout 1 --body \"<question>; I am building <default>\"`. "+
		"When every acceptance id passes, stop: persist the handoff, then run exactly once: "+
		"`bbs team task done %s --dispatch %s --outcome succeeded|failed --summary \"<did; found; left>\"`.",
		task, dispatch, task, task, task, dispatch)
	if skillRef != "" {
		prompt = skillRef + " " + prompt
	}
	return prompt
}

// renderTaskSpec wraps the lead's assignment in the transport every worker
// needs, so a spec carries only the assignment itself.
func renderTaskSpec(t foreman.Task, spec string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "SPAWNED=true · AGENT_ROLE=orca · task %s (kind %s) · ticket %s · lead %s\n", t.ID, orDefault(t.Kind, "-"), t.Ticket, t.Foreman)
	exports := "BABYSIT_TICKET=" + t.Ticket
	if t.ProjectHome != "" {
		exports = "BABYSIT_PROJECT_HOME=" + t.ProjectHome + " " + exports
	}
	// Who began the work and what the owner agreed to hold for the worker too.
	for _, name := range []string{consentEnv, startedByEnv} {
		if v := os.Getenv(name); v != "" {
			exports += " " + name + "=" + shellQuote(v)
		}
	}
	fmt.Fprintf(&b, "Before any bbs command: `export %s`.\n\n", exports)
	b.WriteString(strings.TrimRight(spec, "\n"))
	b.WriteString(prototypeSection(t))
	// A relaunched Task (its worker exited, was lost or abandoned) resumes:
	// the earlier Dispatches are named so the lead never retypes what was done.
	earlier := t.Dispatches
	if n := len(earlier); n > 0 && earlier[n-1].Status == foreman.DispatchOpen {
		earlier = earlier[:n-1]
	}
	if len(earlier) > 0 {
		b.WriteString("\n\n## Resume (added by bbs)\nEarlier Dispatches of this Task ran before you:\n")
		for _, d := range earlier {
			line := fmt.Sprintf("- %s %s", d.ID, d.Status)
			if d.Reason != "" {
				line += " (" + d.Reason + ")"
			}
			if d.Summary != "" {
				line += ": " + d.Summary
			}
			if d.ReportPath != "" {
				line += " — report " + d.ReportPath
			}
			b.WriteString(line + "\n")
		}
		b.WriteString("Rebuild where they stopped from durable state (handoffs, verdicts, the release record) and continue from the first unfinished step. " +
			"Never redo an irreversible step that already happened (push, tag, publish, deploy): verify it instead. A release resumes with `release --resume <tag>`.\n")
	}
	fmt.Fprintf(&b, "\n\n## Lifecycle (added by bbs)\n"+
		"Ask the lead only with `bbs team task ask %s --timeout 1 --body \"<question>; I am building <default>\"`, keep working, and read the answer with `--resume <id>` before you report; never AskUserQuestion. "+
		"Send no status or heartbeat messages. Report once, after persisting the handoff: "+
		"`bbs team task done %s --dispatch <Dispatch id from your launch prompt> --outcome succeeded|failed --summary \"<did; found; left>\"`, then end the turn.\n",
		t.ID, t.ID)
	return b.String()
}

func foremanTaskLaunch(args []string) error {
	id, kv, err := taskArgs("launch", args)
	if err != nil {
		return err
	}
	t, err := foreman.LoadTask(id)
	if err != nil {
		return fmt.Errorf("foreman task launch: %w", err)
	}
	if t.Queued != nil && len(kv) == 0 {
		kv = t.Queued.Flags
	}
	followTicketRoute(t, kv)
	for _, key := range []string{"agent", "worktree"} {
		if strings.TrimSpace(kv[key]) == "" {
			return fmt.Errorf("foreman task launch: --%s is required\n%s", key, foremanTaskUsage)
		}
	}
	if d := t.Current(); d != nil && !foreman.DispatchSettled(d.Status) {
		return fmt.Errorf("foreman task launch: task %s: dispatch %s is still open", t.ID, d.ID)
	}
	skillRef := ""
	if kv["skill"] != "" {
		prof, err := agent.ByName(agent.Normalize(kv["agent"]))
		if err != nil {
			return fmt.Errorf("foreman task launch: %w", err)
		}
		skillRef = prof.SkillRef(kv["skill"])
	}
	client, err := orca.Preflight()
	if err != nil {
		return fmt.Errorf("foreman task launch: %w", err)
	}
	if err := routeLaunch(t, kv); err != nil {
		return fmt.Errorf("foreman task launch: %w", err)
	}
	if kv["profile"] != "" {
		if admitted, err := admitLaunch(t, kv); err != nil {
			return fmt.Errorf("foreman task launch: %w", err)
		} else if !admitted {
			return nil
		}
	}
	reuse := kv["terminal"]
	owns := reuse == "" || kv["created-terminal"] != ""
	for _, d := range t.Dispatches {
		if reuse != "" && d.Terminal == reuse && d.OwnsTerminal {
			owns = true
		}
	}
	t, err = foreman.UpdateTask(id, func(t *foreman.Task) error {
		_, err := t.OpenDispatch(foreman.Dispatch{
			Agent: kv["agent"], Model: kv["model"], Effort: kv["effort"],
			Worktree: kv["worktree"], Terminal: reuse, OwnsTerminal: owns,
		})
		return err
	})
	if err != nil {
		return fmt.Errorf("foreman task launch: %w", err)
	}
	d := t.Current()
	receipt := orca.LaunchReceipt{DispatchID: d.ID, TerminalHandle: reuse, Reused: reuse != ""}
	prompt := taskWorkerPrompt(skillRef, t.ID, d.ID)
	var launchErr error
	// sendFailed: the assignment never reached the reused terminal, so no
	// worker runs this Dispatch even though the handle is known.
	sendFailed := false
	if reuse != "" {
		launchErr = client.SendEnterHandle(reuse, prompt)
		sendFailed = launchErr != nil
		receipt.PromptOutcome = "sent"
	} else {
		raw, err := client.LaunchAgent(orca.AgentLaunch{
			Agent: kv["agent"], Worktree: kv["worktree"], Model: kv["model"], Effort: kv["effort"], Prompt: prompt,
		})
		if err == nil {
			receipt.TerminalHandle, receipt.PromptOutcome, err = orca.ParseAgentLaunch(raw)
		}
		launchErr = err
	}
	if launchErr == nil {
		info, err := client.ShowTerminal(receipt.TerminalHandle)
		if err == nil {
			err = orca.VerifyLaunch(&receipt, info, orca.LaunchRequest{
				AgentID: kv["agent"], HostID: kv["host"], TerminalHandle: reuse,
			})
		}
		launchErr = err
	}
	evidence := launchHandoff{Ticket: t.Ticket, Task: t.ID, Receipt: &receipt, Verification: "matched"}
	if reuse != "" {
		evidence.Verification = "transport-matched"
	}
	if launchErr != nil {
		evidence.Verification, evidence.Reason = "mismatch", launchErr.Error()
	}
	if receipt.TerminalHandle != "" && receipt.TerminalHandle != reuse {
		if _, err := foreman.UpdateTask(id, func(t *foreman.Task) error {
			t.DispatchByID(d.ID).Terminal = receipt.TerminalHandle
			return nil
		}); err != nil {
			return fmt.Errorf("foreman task launch: record terminal: %w", err)
		}
	}
	if receipt.TerminalHandle == "" || sendFailed {
		// Nothing started: settle the Dispatch so the Task can be relaunched.
		_, _ = foreman.UpdateTask(id, func(t *foreman.Task) error {
			return t.DispatchByID(d.ID).Settle(foreman.DispatchFailed, "launch failed: "+launchErr.Error())
		})
		releaseLaunchLease(t)
	}
	if t.Ticket != "" {
		path, err := appendForemanHandoff(t.Ticket, t.ID, "launch", evidence)
		if err != nil {
			return fmt.Errorf("foreman task launch: cannot persist launch evidence: %w", err)
		}
		fmt.Println("LAUNCH_HANDOFF=" + path)
	}
	fmt.Println("TASK=" + t.ID)
	fmt.Println("DISPATCH=" + d.ID)
	if receipt.TerminalHandle != "" {
		fmt.Println("TERMINAL=" + receipt.TerminalHandle)
	}
	fmt.Println("VERIFICATION=" + evidence.Verification)
	if launchErr != nil {
		return fmt.Errorf("foreman task launch: %w", launchErr)
	}
	return nil
}

func foremanTaskShow(args []string) error {
	id, kv, err := taskArgs("show", args)
	if err != nil {
		return err
	}
	t, err := foreman.LoadTask(id)
	if err != nil {
		return err
	}
	if kv["spec"] != "" {
		data, err := os.ReadFile(foreman.SpecPath(id))
		if err != nil {
			return err
		}
		_, err = os.Stdout.WriteString(renderTaskSpec(t, string(data)))
		return err
	}
	if kv["json"] != "" {
		return json.NewEncoder(os.Stdout).Encode(t)
	}
	printTask(t)
	for _, q := range foreman.PendingQuestions([]string{t.ID}) {
		fmt.Printf("QUESTION=%s DISPATCH=%s ASKED=%s BODY=%s\n", q.ID, q.Dispatch, q.AskedAt, strconv.Quote(q.Body))
	}
	return nil
}

func printTask(t foreman.Task) {
	line := fmt.Sprintf("TASK=%s TICKET=%s", t.ID, orDefault(t.Ticket, "-"))
	if t.Kind != "" {
		line += " KIND=" + t.Kind
	}
	if d := t.Current(); d != nil {
		line += fmt.Sprintf(" DISPATCH=%s STATUS=%s", d.ID, d.Status)
		if d.Terminal != "" {
			line += " TERMINAL=" + d.Terminal
		}
		if d.ReportPath != "" {
			line += " REPORT=" + d.ReportPath
		}
		if d.Summary != "" {
			line += " SUMMARY=" + strconv.Quote(d.Summary)
		}
		if d.Reason != "" {
			line += " REASON=" + strconv.Quote(d.Reason)
		}
		if d.Gate != "" {
			line += " GATE=" + strconv.Quote(d.Gate)
		}
	} else {
		line += " STATUS=pending"
	}
	if t.Queued != nil {
		line += fmt.Sprintf(" QUEUED_SINCE=%s QUEUED_FOR=%s", t.Queued.Since, strconv.Quote(t.Queued.Reason))
	}
	fmt.Println(line)
}

func foremanTaskList(args []string) error {
	id, kv, err := foremanFlags(args)
	if err != nil {
		return err
	}
	for _, t := range foreman.ListTasks(id) {
		if d := t.Current(); kv["open"] != "" && (d == nil || foreman.DispatchSettled(d.Status)) {
			continue
		}
		printTask(t)
	}
	return nil
}

func foremanTaskDone(args []string) error {
	id, kv, err := taskArgs("done", args, "outcome", "summary")
	if err != nil {
		return err
	}
	status := ""
	switch kv["outcome"] {
	case "succeeded":
		status = foreman.DispatchCompleted
	case "failed":
		status = foreman.DispatchFailed
	default:
		return fmt.Errorf("foreman task done: --outcome must be succeeded or failed")
	}
	if p := kv["report-path"]; p != "" {
		if _, err := os.Stat(p); err != nil {
			return fmt.Errorf("foreman task done: --report-path: %w", err)
		}
	}
	gate, err := taskDoneGateFor(id, kv)
	if err != nil {
		return err
	}
	if err := taskDoneRecordWork(id, kv); err != nil {
		return fmt.Errorf("foreman task done: %w", err)
	}
	t, err := foreman.UpdateTask(id, func(t *foreman.Task) error {
		d := t.Current()
		if kv["dispatch"] != "" {
			d = t.DispatchByID(kv["dispatch"])
		}
		if d == nil {
			return fmt.Errorf("task %s has no dispatch %q", t.ID, kv["dispatch"])
		}
		if cur := t.Current(); cur.ID != d.ID {
			return fmt.Errorf("dispatch %s was superseded by %s; do not report for it", d.ID, cur.ID)
		}
		if foreman.DispatchSettled(d.Status) {
			// A retried report: Settle refuses a conflicting status, and the
			// first report's summary, paths and gate stay the record.
			return d.Settle(status, "")
		}
		if err := d.Settle(status, ""); err != nil {
			return err
		}
		d.Summary, d.ReportPath = kv["summary"], kv["report-path"]
		if gate != "" {
			d.Gate = gate
		}
		if files := kv["files-modified"]; files != "" {
			d.FilesModified = strings.Split(files, ",")
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("foreman task done: %w", err)
	}
	printTask(t)
	cleanupPhaseOf(t.Ticket)
	fmt.Println("NEXT=end this turn and stay idle; bbs team watch reports this to the lead")
	return nil
}

// taskDoneRecordWork records a succeeded ticket session's work for its
// phase: the worktree's uncommitted tree as the snapshot the phase composes,
// or with --artifacts the evidence files an artifact-only ticket delivers.
func taskDoneRecordWork(id string, kv map[string]string) error {
	if kv["outcome"] != "succeeded" {
		return nil
	}
	t, err := foreman.LoadTask(id)
	if err != nil || !gatedTaskKinds[t.Kind] || t.Ticket == "" {
		return err
	}
	if d := t.Current(); d != nil && foreman.DispatchSettled(d.Status) {
		return nil
	}
	_, err = taskRecordProjectWork(t.Ticket, kv["artifacts"])
	return err
}

// taskRecordProjectWork records a project ticket's work for its phase and
// reports whether the ticket belongs to a team project at all.
func taskRecordProjectWork(ticketID, artifacts string) (bool, error) {
	env, err := ticket.ResolveProject()
	if err != nil {
		return false, err
	}
	st := storeForTicket(env, ticketID)
	if ticket.ReadDoc(st.IndexPath()).Get("origin.project_seed") == "" {
		return false, nil
	}
	if artifacts != "" {
		return true, projectSealArtifacts(st, artifacts)
	}
	return true, projectRecordChild(st)
}

// gatedTaskKinds are the Task kinds that end a ticket session: their worker
// owns the ticket's gates, so it reports success only once they pass.
var gatedTaskKinds = map[string]bool{"ticket": true, "repair": true, "refresh": true, "redirect": true}

// taskDoneGate judges a ticket's readiness for task done: "ready",
// "light-ready", or "" with reasons. Tests replace it.
var taskDoneGate = func(t string) (string, []string, error) {
	primary := baseOpsPrimary("foreman task done")
	if primary == "" {
		return "", nil, fmt.Errorf("no primary checkout")
	}
	env, err := ticket.ResolveProject()
	if err != nil {
		return "", nil, err
	}
	ready, reasons, _, err := ticketV2Readiness(primary, env, t, "review")
	if err != nil {
		return "", nil, err
	}
	state, reasons := ticketReportState(primary, env, t, ready, reasons)
	// A carried or deferred gate is recorded as its reason.
	if state == "ready" && len(reasons) == 1 {
		return reasons[0], nil, nil
	}
	return state, reasons, nil
}

// taskDoneGateFor returns the gate verdict to record on a succeeded report,
// or refuses it while the ticket is not ready. A retried report for an
// already-settled Dispatch is not judged again, and a readiness read that
// fails is recorded as unverified rather than blocking the report.
func taskDoneGateFor(id string, kv map[string]string) (string, error) {
	if kv["outcome"] != "succeeded" {
		return "", nil
	}
	t, err := foreman.LoadTask(id)
	if err != nil {
		return "", fmt.Errorf("foreman task done: %w", err)
	}
	if t.Kind == phaseTaskKind && t.Ticket != "" {
		gate, err := taskDonePhaseGateFor(t, kv)
		if err != nil {
			return "", fmt.Errorf("foreman task done: %w", err)
		}
		return gate, nil
	}
	if !gatedTaskKinds[t.Kind] || t.Ticket == "" {
		return "", nil
	}
	if d := t.Current(); d != nil && foreman.DispatchSettled(d.Status) {
		return "", nil
	}
	gate, err := ticketGateVerdict(t, kv, "this ticket's context")
	if err != nil {
		return "", fmt.Errorf("foreman task done: %w", err)
	}
	return gate, nil
}

// ticketGateVerdict judges a ticket's readiness for the report that records
// its work, or refuses it naming the gates the warm session still owes.
func ticketGateVerdict(t foreman.Task, kv map[string]string, holder string) (string, error) {
	if why := strings.TrimSpace(kv["no-gate"]); why != "" {
		return "skipped: " + why, nil
	}
	// Advisory only: a conflict with a sibling is resolved where the phase
	// composes (bbs team integrate lays it out in the phase worktree), so it
	// never costs this report a round trip.
	if conflicts, err := taskDoneCompose(t); err == nil && len(conflicts) > 0 {
		sibs := make([]string, 0, len(conflicts))
		for sib := range conflicts {
			sibs = append(sibs, sib)
		}
		sort.Strings(sibs)
		for _, sib := range sibs {
			fmt.Println("COMPOSE_WARNING=" + sib + ": " + strings.Join(conflicts[sib], ", "))
		}
	}
	state, reasons, err := taskDoneGate(t.Ticket)
	switch {
	case err != nil:
		return "unverified: " + firstLineOf(err.Error()), nil
	case state != "":
		return state, nil
	}
	fmt.Println("GATE=not-ready")
	fmt.Println("REASONS=" + strings.Join(reasons, ","))
	fmt.Println("NEXT=you still hold " + holder + ": record the missing gates (review-pr, qa) on the final tree and report again; --no-gate \"<why>\" only when a gate cannot apply, --outcome failed when the work did not land")
	return "", fmt.Errorf("ticket %s is not ready: %s", t.Ticket, strings.Join(reasons, ","))
}

func foremanTaskAsk(args []string) error {
	id, kv, err := taskArgs("ask", args)
	if err != nil {
		return err
	}
	timeout, err := awaitSeconds(kv, "timeout", blockingWaitSeconds())
	if err != nil {
		return err
	}
	var q foreman.Question
	switch {
	case kv["resume"] != "":
		q, err = foreman.LoadQuestion(id, kv["resume"])
	case strings.TrimSpace(kv["body"]) != "":
		q, err = foreman.Ask(id, kv["body"])
		// The watcher wakes Foreman for it; make sure one is running.
		ensureWatcher()
	default:
		return fmt.Errorf("foreman task ask: needs --body <question> or --resume <question-id>")
	}
	if err != nil {
		return fmt.Errorf("foreman task ask: %w", err)
	}
	deadline := time.Now().Add(timeout)
	for {
		if q.AnsweredAt != "" {
			fmt.Println("QUESTION=" + q.ID)
			fmt.Println("ANSWER=" + strconv.Quote(q.Answer))
			return nil
		}
		if !time.Now().Before(deadline) {
			fmt.Println("QUESTION_PENDING=" + q.ID)
			fmt.Printf("NEXT=run `bbs team task ask %s --resume %s` to keep waiting; never ask again\n", id, q.ID)
			os.Exit(4)
		}
		time.Sleep(5 * time.Second)
		if q, err = foreman.LoadQuestion(id, q.ID); err != nil {
			return fmt.Errorf("foreman task ask: %w", err)
		}
	}
}

func foremanTaskAnswer(args []string) error {
	id, kv, err := taskArgs("answer", args, "id")
	if err != nil {
		return err
	}
	body := kv["body"]
	if path := kv["body-file"]; path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("foreman task answer: %w", err)
		}
		body = string(data)
	}
	if strings.TrimSpace(body) == "" {
		return fmt.Errorf("foreman task answer: needs --body or --body-file")
	}
	q, err := foreman.AnswerQuestion(id, kv["id"], body)
	if err != nil {
		return fmt.Errorf("foreman task answer: %w", err)
	}
	fmt.Println("ANSWERED=" + q.ID)
	return nil
}

func foremanTaskAbandon(args []string) error {
	id, kv, err := taskArgs("abandon", args, "reason")
	if err != nil {
		return err
	}
	t, err := foreman.UpdateTask(id, func(t *foreman.Task) error {
		if t.Queued != nil {
			// Nothing runs yet: dropping the request is the whole abandon.
			t.Queued = nil
			return nil
		}
		d := t.Current()
		if d == nil {
			return fmt.Errorf("task %s has no dispatch", t.ID)
		}
		return d.Settle(foreman.DispatchFailed, "abandoned: "+kv["reason"])
	})
	if err != nil {
		return fmt.Errorf("foreman task abandon: %w", err)
	}
	printTask(t)
	cleanupPhaseOf(t.Ticket)
	return nil
}

// taskDispatchState is a Task's current Dispatch as the watcher, await and
// resource reconciliation read it: no Dispatch yet (or no Task record yet,
// as when capacity is reserved before create) is ID "".
func taskDispatchState(task string) (string, string, error) {
	t, err := foreman.LoadTask(task)
	if errors.Is(err, foreman.ErrTaskNotFound) {
		return "", "", nil
	}
	if err != nil {
		return "", "", err
	}
	if d := t.Current(); d != nil {
		return d.ID, d.Status, nil
	}
	return "", "", nil
}

// taskWorker is a Dispatch's worker terminal as Orca shows it.
type taskWorker struct {
	Handle string
	Live   bool
	Exited bool
}

// taskWorkerFor finds the Dispatch's terminal among the live ones. Missing
// means closed or lost to an Orca restart; present with no agent means the
// agent CLI exited and left its shell.
func taskWorkerFor(d *foreman.Dispatch, terms []orca.Terminal, now time.Time) (taskWorker, bool) {
	if d == nil || d.Terminal == "" {
		return taskWorker{}, false
	}
	for _, term := range terms {
		if term.Handle != d.Terminal {
			continue
		}
		if term.AgentIdentity == "" {
			launched, err := time.Parse(time.RFC3339, d.LaunchedAt)
			if err == nil && now.Sub(launched) < taskWorkerExitGrace {
				return taskWorker{Handle: term.Handle, Live: true}, true
			}
			return taskWorker{Handle: term.Handle, Exited: true}, true
		}
		return taskWorker{Handle: term.Handle, Live: true}, true
	}
	return taskWorker{}, false
}

// awaitSeconds reads a positive --<key> seconds flag, defaulting to def.
func awaitSeconds(kv map[string]string, key string, def int) (time.Duration, error) {
	v, ok := kv[key]
	if !ok {
		return time.Duration(def) * time.Second, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 {
		return 0, fmt.Errorf("--%s must be a positive number of seconds", key)
	}
	return time.Duration(n) * time.Second, nil
}

// ticketReportState judges a ticket session's report: full review readiness
// ("ready"), light readiness when its heavy checks are deferred to a
// consolidated run ("light-ready"), or review readiness whose only gaps are
// gates left to phase review ("ready", with the why as its reason). "" means
// not ready, with reasons.
func ticketReportState(primary string, env identity.Env, t string, reviewReady bool, reasons []string) (string, []string) {
	if reviewReady {
		return "ready", nil
	}
	st := storeForTicket(env, t)
	if deferred := ticket.ReadDoc(st.IndexPath()).Get("pointers.deferred_heavy"); deferred != "" {
		if ok, _, _, err := ticketV2Readiness(primary, env, t, "light"); err == nil && ok {
			return "light-ready", []string{"deferred heavy: " + deferred}
		}
	}
	if dir, _, err := ticketWorktree(primary, env, t); err == nil {
		if _, why, ok := deferralCovers(dir, ticket.ReadDoc(st.IndexPath()), reasons); ok {
			return "ready", []string{why}
		}
	}
	return "", reasons
}
